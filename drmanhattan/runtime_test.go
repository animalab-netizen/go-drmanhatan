package drmanhattan

import "testing"

type recorder struct {
	events []Event
}

func (r *recorder) OnEvent(event Event) {
	r.events = append(r.events, event)
}

func TestEventFactoryEnrichesMetadata(t *testing.T) {
	factory := NewEventFactory(&CommonMetadata{
		AppVersion:  "1.0.0",
		Platform:    "go",
		Environment: "prod",
	}, nil)

	event := factory.Custom("custom_event", Attributes{"feature": "chat"})

	if event.Name != "custom_event" {
		t.Fatalf("expected custom_event, got %s", event.Name)
	}
	if event.Attributes["feature"] != "chat" {
		t.Fatalf("expected feature chat, got %s", event.Attributes["feature"])
	}
	if event.Attributes["app.version"] != "1.0.0" {
		t.Fatalf("expected app.version 1.0.0, got %s", event.Attributes["app.version"])
	}
}

func TestDefaultEventBusKeepsOrderAndIsolatesPanic(t *testing.T) {
	deliveries := []string{}
	errors := 0
	bus := NewDefaultEventBus(nil, func(_ EventObserver, _ Event, _ any) {
		errors++
	})

	bus.Subscribe(ObserverFunc(func(event Event) {
		deliveries = append(deliveries, "first")
		panic(event.Name)
	}))
	bus.Subscribe(ObserverFunc(func(event Event) {
		deliveries = append(deliveries, "second")
	}))

	bus.Publish(NewEvent("ordered", nil))

	if len(deliveries) != 2 || deliveries[0] != "first" || deliveries[1] != "second" {
		t.Fatalf("unexpected deliveries: %#v", deliveries)
	}
	if errors != 1 {
		t.Fatalf("expected 1 error callback, got %d", errors)
	}
}

func TestDrManhattanPublishesWebSocketEvents(t *testing.T) {
	rec := &recorder{}
	bus := NewDefaultEventBus(nil, nil)
	bus.Subscribe(rec)

	tracker := NewDrManhattan(bus, NewEventFactory(&CommonMetadata{AppVersion: "1.0.0"}, nil))
	endpoint := ProtocolEndpoint{
		Name:    "chat",
		Address: "wss://socket.example.com",
		Channel: "rooms/general",
	}
	retryable := true

	tracker.Publish(tracker.factory.WebSocketConnectionStarted(endpoint, "ws-42", nil))
	tracker.Publish(tracker.factory.WebSocketMessageSent(endpoint, "join_room", "json", "corr-1", nil, "ws-42", nil))
	tracker.Publish(tracker.factory.WebSocketFailure(endpoint, ProtocolFailure{
		Code:      "WS_TIMEOUT",
		Type:      "transport",
		Message:   "heartbeat timeout",
		Retryable: &retryable,
	}, "ws-42"))

	if len(rec.events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(rec.events))
	}
	if rec.events[1].Attributes["message.direction"] != "outbound" {
		t.Fatalf("expected outbound message direction, got %s", rec.events[1].Attributes["message.direction"])
	}
	if rec.events[2].Attributes["error.retryable"] != "true" {
		t.Fatalf("expected retryable true, got %s", rec.events[2].Attributes["error.retryable"])
	}
}

func TestProtocolSessionTrackerEmitsHeartbeatAndReconnect(t *testing.T) {
	rec := &recorder{}
	bus := NewDefaultEventBus(nil, nil)
	bus.Subscribe(rec)

	tracker := NewDrManhattan(bus, NewEventFactory(nil, nil))
	session := tracker.ProtocolSession(ProtocolMqtt, ProtocolEndpoint{Name: "broker"}, "mqtt-9")
	code := 1001
	graceful := false

	session.HeartbeatSent("hb-out-1", nil)
	session.HeartbeatReceived("hb-in-1", nil)
	session.ReconnectScheduled(2, 1500, "network_lost", nil)
	session.Closed(ProtocolClose{
		Code:     &code,
		Reason:   "going away",
		Graceful: &graceful,
	})

	if len(rec.events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(rec.events))
	}
	if rec.events[0].Attributes["message.operation"] != "heartbeat" {
		t.Fatalf("expected heartbeat operation, got %s", rec.events[0].Attributes["message.operation"])
	}
	if rec.events[2].Attributes["reconnect.attempt"] != "2" {
		t.Fatalf("expected reconnect attempt 2, got %s", rec.events[2].Attributes["reconnect.attempt"])
	}
	if rec.events[3].Attributes["close.code"] != "1001" {
		t.Fatalf("expected close code 1001, got %s", rec.events[3].Attributes["close.code"])
	}
}

func TestHTTPErrorMapsAttributes(t *testing.T) {
	event := NewEventFactory(nil, nil).HTTPError("Checkout", HttpError{
		Code:    503,
		Type:    "maintenance",
		Message: "temporarily unavailable",
	})

	if event.Name != "http_error" {
		t.Fatalf("expected http_error, got %s", event.Name)
	}
	if event.Attributes["error.code"] != "503" {
		t.Fatalf("expected error code 503, got %s", event.Attributes["error.code"])
	}
}

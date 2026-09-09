package drmanhattan

import "strconv"

type Attributes map[string]string

func mergeAttributes(parts ...Attributes) Attributes {
	merged := Attributes{}
	for _, part := range parts {
		for key, value := range part {
			merged[key] = value
		}
	}
	return merged
}

type Event struct {
	Name       string
	Attributes Attributes
}

func NewEvent(name string, attributes Attributes) Event {
	if attributes == nil {
		attributes = Attributes{}
	}
	return Event{
		Name:       name,
		Attributes: mergeAttributes(attributes),
	}
}

func (event Event) WithAttribute(key string, value string) Event {
	return Event{
		Name:       event.Name,
		Attributes: mergeAttributes(event.Attributes, Attributes{key: value}),
	}
}

func (event Event) WithAttributes(values Attributes) Event {
	return Event{
		Name:       event.Name,
		Attributes: mergeAttributes(event.Attributes, values),
	}
}

type EventObserver interface {
	OnEvent(event Event)
}

type ObserverFunc func(event Event)

func (fn ObserverFunc) OnEvent(event Event) {
	fn(event)
}

type EventEnricher interface {
	Enrich(event Event) Event
}

type EnricherFunc func(event Event) Event

func (fn EnricherFunc) Enrich(event Event) Event {
	return fn(event)
}

type EventBus interface {
	Subscribe(observer EventObserver)
	Unsubscribe(observer EventObserver)
	Publish(event Event)
}

type ObserverErrorHandler func(observer EventObserver, event Event, err any)

type DefaultEventBus struct {
	observers        []EventObserver
	enrichers        []EventEnricher
	onObserverError  ObserverErrorHandler
}

func NewDefaultEventBus(enrichers []EventEnricher, onObserverError ObserverErrorHandler) *DefaultEventBus {
	if enrichers == nil {
		enrichers = []EventEnricher{}
	}
	return &DefaultEventBus{
		observers:       []EventObserver{},
		enrichers:       enrichers,
		onObserverError: onObserverError,
	}
}

func (bus *DefaultEventBus) Subscribe(observer EventObserver) {
	bus.observers = append(bus.observers, observer)
}

func (bus *DefaultEventBus) Unsubscribe(observer EventObserver) {
	for index, current := range bus.observers {
		if current == observer {
			bus.observers = append(bus.observers[:index], bus.observers[index+1:]...)
			return
		}
	}
}

func (bus *DefaultEventBus) Publish(event Event) {
	enriched := event
	for _, enricher := range bus.enrichers {
		enriched = enricher.Enrich(enriched)
	}

	observers := append([]EventObserver(nil), bus.observers...)
	for _, observer := range observers {
		func() {
			defer func() {
				if recovered := recover(); recovered != nil && bus.onObserverError != nil {
					bus.onObserverError(observer, enriched, recovered)
				}
			}()

			observer.OnEvent(enriched)
		}()
	}
}

type CommonMetadata struct {
	AppVersion  string
	Platform    string
	Environment string
	Extra       Attributes
}

func (metadata CommonMetadata) AsAttributes() Attributes {
	attributes := Attributes{
		"app.version": metadata.AppVersion,
	}
	if metadata.Platform != "" {
		attributes["platform"] = metadata.Platform
	}
	if metadata.Environment != "" {
		attributes["environment"] = metadata.Environment
	}
	for key, value := range metadata.Extra {
		attributes[key] = value
	}
	return attributes
}

type CommonMetadataEnricher struct {
	Metadata CommonMetadata
}

func (enricher CommonMetadataEnricher) Enrich(event Event) Event {
	return event.WithAttributes(enricher.Metadata.AsAttributes())
}

type HttpError struct {
	Code    int
	Type    string
	Message string
}

type Protocol struct {
	Name string
}

var (
	ProtocolHTTP             = Protocol{Name: "http"}
	ProtocolWebSocket        = Protocol{Name: "websocket"}
	ProtocolServerSentEvents = Protocol{Name: "sse"}
	ProtocolGrpc             = Protocol{Name: "grpc"}
	ProtocolMqtt             = Protocol{Name: "mqtt"}
	ProtocolTCP              = Protocol{Name: "tcp"}
	ProtocolUDP              = Protocol{Name: "udp"}
)

type ProtocolEndpoint struct {
	Name    string
	Address string
	Channel string
}

func (endpoint ProtocolEndpoint) AsAttributes() Attributes {
	attributes := Attributes{
		"endpoint.name": endpoint.Name,
	}
	if endpoint.Address != "" {
		attributes["endpoint.address"] = endpoint.Address
	}
	if endpoint.Channel != "" {
		attributes["endpoint.channel"] = endpoint.Channel
	}
	return attributes
}

type ProtocolMessageDirection string

const (
	InboundMessage  ProtocolMessageDirection = "inbound"
	OutboundMessage ProtocolMessageDirection = "outbound"
)

type ProtocolMessage struct {
	Direction     ProtocolMessageDirection
	Operation     string
	Type          string
	CorrelationID string
	SizeBytes     *int
	Attributes    Attributes
}

func (message ProtocolMessage) AsAttributes() Attributes {
	attributes := Attributes{
		"message.direction": string(message.Direction),
	}
	if message.Operation != "" {
		attributes["message.operation"] = message.Operation
	}
	if message.Type != "" {
		attributes["message.type"] = message.Type
	}
	if message.CorrelationID != "" {
		attributes["message.correlation_id"] = message.CorrelationID
	}
	if message.SizeBytes != nil {
		attributes["message.size_bytes"] = strconv.Itoa(*message.SizeBytes)
	}
	for key, value := range message.Attributes {
		attributes[key] = value
	}
	return attributes
}

type ProtocolFailure struct {
	Code       string
	Type       string
	Message    string
	Retryable  *bool
	Attributes Attributes
}

func (failure ProtocolFailure) AsAttributes() Attributes {
	attributes := Attributes{}
	if failure.Code != "" {
		attributes["error.code"] = failure.Code
	}
	if failure.Type != "" {
		attributes["error.type"] = failure.Type
	}
	if failure.Message != "" {
		attributes["error.message"] = failure.Message
	}
	if failure.Retryable != nil {
		attributes["error.retryable"] = strconv.FormatBool(*failure.Retryable)
	}
	for key, value := range failure.Attributes {
		attributes[key] = value
	}
	return attributes
}

type ProtocolClose struct {
	Code       *int
	Reason     string
	Graceful   *bool
	Attributes Attributes
}

func (close ProtocolClose) AsAttributes() Attributes {
	attributes := Attributes{}
	if close.Code != nil {
		attributes["close.code"] = strconv.Itoa(*close.Code)
	}
	if close.Reason != "" {
		attributes["close.reason"] = close.Reason
	}
	if close.Graceful != nil {
		attributes["close.graceful"] = strconv.FormatBool(*close.Graceful)
	}
	for key, value := range close.Attributes {
		attributes[key] = value
	}
	return attributes
}

type EventFactory struct {
	enrichers []EventEnricher
}

func NewEventFactory(metadata *CommonMetadata, customEnrichers []EventEnricher) *EventFactory {
	enrichers := []EventEnricher{}
	if metadata != nil {
		enrichers = append(enrichers, CommonMetadataEnricher{Metadata: *metadata})
	}
	enrichers = append(enrichers, customEnrichers...)
	return &EventFactory{enrichers: enrichers}
}

func (factory *EventFactory) ScreenViewed(screenName string) Event {
	return factory.enrich(NewEvent("screen_viewed", Attributes{"screen.name": screenName}))
}

func (factory *EventFactory) Tap(screenName string, action string) Event {
	return factory.enrich(NewEvent("tap", Attributes{
		"screen.name": screenName,
		"event.action": action,
	}))
}

func (factory *EventFactory) HTTPError(screenName string, error HttpError) Event {
	attributes := Attributes{
		"screen.name": screenName,
		"error.code": strconv.Itoa(error.Code),
	}
	if error.Type != "" {
		attributes["error.type"] = error.Type
	}
	if error.Message != "" {
		attributes["error.message"] = error.Message
	}
	return factory.enrich(NewEvent("http_error", attributes))
}

func (factory *EventFactory) Custom(name string, attributes Attributes) Event {
	return factory.enrich(NewEvent(name, attributes))
}

func (factory *EventFactory) ProtocolConnectionStarted(protocol Protocol, endpoint ProtocolEndpoint, sessionID string, attributes Attributes) Event {
	return factory.enrichProtocolEvent("protocol_connection_started", protocol, endpoint, sessionID, attributes)
}

func (factory *EventFactory) ProtocolConnectionOpened(protocol Protocol, endpoint ProtocolEndpoint, sessionID string, attributes Attributes) Event {
	return factory.enrichProtocolEvent("protocol_connection_opened", protocol, endpoint, sessionID, attributes)
}

func (factory *EventFactory) ProtocolMessage(protocol Protocol, endpoint ProtocolEndpoint, message ProtocolMessage, sessionID string) Event {
	return factory.enrichProtocolEvent("protocol_message", protocol, endpoint, sessionID, message.AsAttributes())
}

func (factory *EventFactory) ProtocolConnectionClosed(protocol Protocol, endpoint ProtocolEndpoint, close ProtocolClose, sessionID string) Event {
	return factory.enrichProtocolEvent("protocol_connection_closed", protocol, endpoint, sessionID, close.AsAttributes())
}

func (factory *EventFactory) ProtocolFailure(protocol Protocol, endpoint ProtocolEndpoint, failure ProtocolFailure, sessionID string) Event {
	return factory.enrichProtocolEvent("protocol_failure", protocol, endpoint, sessionID, failure.AsAttributes())
}

func (factory *EventFactory) ProtocolReconnectScheduled(protocol Protocol, endpoint ProtocolEndpoint, attempt int, delayMillis int, reason string, sessionID string, attributes Attributes) Event {
	mapped := Attributes{
		"reconnect.attempt": strconv.Itoa(attempt),
		"reconnect.delay_ms": strconv.Itoa(delayMillis),
	}
	if reason != "" {
		mapped["reconnect.reason"] = reason
	}
	for key, value := range attributes {
		mapped[key] = value
	}
	return factory.enrichProtocolEvent("protocol_reconnect_scheduled", protocol, endpoint, sessionID, mapped)
}

func (factory *EventFactory) WebSocketConnectionStarted(endpoint ProtocolEndpoint, sessionID string, attributes Attributes) Event {
	return factory.ProtocolConnectionStarted(ProtocolWebSocket, endpoint, sessionID, attributes)
}

func (factory *EventFactory) WebSocketConnectionOpened(endpoint ProtocolEndpoint, sessionID string, attributes Attributes) Event {
	return factory.ProtocolConnectionOpened(ProtocolWebSocket, endpoint, sessionID, attributes)
}

func (factory *EventFactory) WebSocketMessageSent(endpoint ProtocolEndpoint, operation string, messageType string, correlationID string, sizeBytes *int, sessionID string, attributes Attributes) Event {
	return factory.ProtocolMessage(ProtocolWebSocket, endpoint, ProtocolMessage{
		Direction:     OutboundMessage,
		Operation:     operation,
		Type:          messageType,
		CorrelationID: correlationID,
		SizeBytes:     sizeBytes,
		Attributes:    attributes,
	}, sessionID)
}

func (factory *EventFactory) WebSocketMessageReceived(endpoint ProtocolEndpoint, operation string, messageType string, correlationID string, sizeBytes *int, sessionID string, attributes Attributes) Event {
	return factory.ProtocolMessage(ProtocolWebSocket, endpoint, ProtocolMessage{
		Direction:     InboundMessage,
		Operation:     operation,
		Type:          messageType,
		CorrelationID: correlationID,
		SizeBytes:     sizeBytes,
		Attributes:    attributes,
	}, sessionID)
}

func (factory *EventFactory) WebSocketConnectionClosed(endpoint ProtocolEndpoint, close ProtocolClose, sessionID string) Event {
	return factory.ProtocolConnectionClosed(ProtocolWebSocket, endpoint, close, sessionID)
}

func (factory *EventFactory) WebSocketFailure(endpoint ProtocolEndpoint, failure ProtocolFailure, sessionID string) Event {
	return factory.ProtocolFailure(ProtocolWebSocket, endpoint, failure, sessionID)
}

func (factory *EventFactory) WebSocketReconnectScheduled(endpoint ProtocolEndpoint, attempt int, delayMillis int, reason string, sessionID string, attributes Attributes) Event {
	return factory.ProtocolReconnectScheduled(ProtocolWebSocket, endpoint, attempt, delayMillis, reason, sessionID, attributes)
}

func (factory *EventFactory) enrich(event Event) Event {
	enriched := event
	for _, enricher := range factory.enrichers {
		enriched = enricher.Enrich(enriched)
	}
	return enriched
}

func (factory *EventFactory) enrichProtocolEvent(name string, protocol Protocol, endpoint ProtocolEndpoint, sessionID string, attributes Attributes) Event {
	mapped := Attributes{
		"protocol.name": protocol.Name,
	}
	for key, value := range endpoint.AsAttributes() {
		mapped[key] = value
	}
	if sessionID != "" {
		mapped["session.id"] = sessionID
	}
	for key, value := range attributes {
		mapped[key] = value
	}
	return factory.enrich(NewEvent(name, mapped))
}

type DrManhattan struct {
	bus     EventBus
	factory *EventFactory
}

func NewDrManhattan(bus EventBus, factory *EventFactory) *DrManhattan {
	return &DrManhattan{bus: bus, factory: factory}
}

func (dr *DrManhattan) Publish(event Event) {
	dr.bus.Publish(event)
}

func (dr *DrManhattan) ScreenViewed(screenName string) {
	dr.Publish(dr.factory.ScreenViewed(screenName))
}

func (dr *DrManhattan) Tap(screenName string, action string) {
	dr.Publish(dr.factory.Tap(screenName, action))
}

func (dr *DrManhattan) HTTPError(screenName string, error HttpError) {
	dr.Publish(dr.factory.HTTPError(screenName, error))
}

func (dr *DrManhattan) Custom(name string, attributes Attributes) {
	dr.Publish(dr.factory.Custom(name, attributes))
}

func (dr *DrManhattan) ProtocolConnectionStarted(protocol Protocol, endpoint ProtocolEndpoint, sessionID string, attributes Attributes) {
	dr.Publish(dr.factory.ProtocolConnectionStarted(protocol, endpoint, sessionID, attributes))
}

func (dr *DrManhattan) ProtocolConnectionOpened(protocol Protocol, endpoint ProtocolEndpoint, sessionID string, attributes Attributes) {
	dr.Publish(dr.factory.ProtocolConnectionOpened(protocol, endpoint, sessionID, attributes))
}

func (dr *DrManhattan) ProtocolMessage(protocol Protocol, endpoint ProtocolEndpoint, message ProtocolMessage, sessionID string) {
	dr.Publish(dr.factory.ProtocolMessage(protocol, endpoint, message, sessionID))
}

func (dr *DrManhattan) ProtocolConnectionClosed(protocol Protocol, endpoint ProtocolEndpoint, close ProtocolClose, sessionID string) {
	dr.Publish(dr.factory.ProtocolConnectionClosed(protocol, endpoint, close, sessionID))
}

func (dr *DrManhattan) ProtocolFailure(protocol Protocol, endpoint ProtocolEndpoint, failure ProtocolFailure, sessionID string) {
	dr.Publish(dr.factory.ProtocolFailure(protocol, endpoint, failure, sessionID))
}

func (dr *DrManhattan) ProtocolReconnectScheduled(protocol Protocol, endpoint ProtocolEndpoint, attempt int, delayMillis int, reason string, sessionID string, attributes Attributes) {
	dr.Publish(dr.factory.ProtocolReconnectScheduled(protocol, endpoint, attempt, delayMillis, reason, sessionID, attributes))
}

func (dr *DrManhattan) ProtocolSession(protocol Protocol, endpoint ProtocolEndpoint, sessionID string) *ProtocolSessionTracker {
	return &ProtocolSessionTracker{
		drManhattan: dr,
		protocol:   protocol,
		Endpoint:   endpoint,
		SessionID:  sessionID,
	}
}

func (dr *DrManhattan) WebSocketSession(endpoint ProtocolEndpoint, sessionID string) *WebSocketSessionTracker {
	return &WebSocketSessionTracker{
		ProtocolSessionTracker: ProtocolSessionTracker{
			drManhattan: dr,
			protocol:   ProtocolWebSocket,
			Endpoint:   endpoint,
			SessionID:  sessionID,
		},
	}
}

type ProtocolSessionTracker struct {
	drManhattan *DrManhattan
	protocol   Protocol
	Endpoint   ProtocolEndpoint
	SessionID  string
}

func (tracker *ProtocolSessionTracker) ConnectionStarted(attributes Attributes) {
	tracker.drManhattan.ProtocolConnectionStarted(tracker.protocol, tracker.Endpoint, tracker.SessionID, attributes)
}

func (tracker *ProtocolSessionTracker) ConnectionOpened(attributes Attributes) {
	tracker.drManhattan.ProtocolConnectionOpened(tracker.protocol, tracker.Endpoint, tracker.SessionID, attributes)
}

func (tracker *ProtocolSessionTracker) Message(message ProtocolMessage) {
	tracker.drManhattan.ProtocolMessage(tracker.protocol, tracker.Endpoint, message, tracker.SessionID)
}

func (tracker *ProtocolSessionTracker) InboundMessage(operation string, messageType string, correlationID string, sizeBytes *int, attributes Attributes) {
	tracker.Message(ProtocolMessage{
		Direction:     InboundMessage,
		Operation:     operation,
		Type:          messageType,
		CorrelationID: correlationID,
		SizeBytes:     sizeBytes,
		Attributes:    attributes,
	})
}

func (tracker *ProtocolSessionTracker) OutboundMessage(operation string, messageType string, correlationID string, sizeBytes *int, attributes Attributes) {
	tracker.Message(ProtocolMessage{
		Direction:     OutboundMessage,
		Operation:     operation,
		Type:          messageType,
		CorrelationID: correlationID,
		SizeBytes:     sizeBytes,
		Attributes:    attributes,
	})
}

func (tracker *ProtocolSessionTracker) HeartbeatSent(correlationID string, attributes Attributes) {
	tracker.OutboundMessage("heartbeat", "heartbeat", correlationID, nil, attributes)
}

func (tracker *ProtocolSessionTracker) HeartbeatReceived(correlationID string, attributes Attributes) {
	tracker.InboundMessage("heartbeat", "heartbeat", correlationID, nil, attributes)
}

func (tracker *ProtocolSessionTracker) ReconnectScheduled(attempt int, delayMillis int, reason string, attributes Attributes) {
	tracker.drManhattan.ProtocolReconnectScheduled(tracker.protocol, tracker.Endpoint, attempt, delayMillis, reason, tracker.SessionID, attributes)
}

func (tracker *ProtocolSessionTracker) Failure(failure ProtocolFailure) {
	tracker.drManhattan.ProtocolFailure(tracker.protocol, tracker.Endpoint, failure, tracker.SessionID)
}

func (tracker *ProtocolSessionTracker) Closed(close ProtocolClose) {
	tracker.drManhattan.ProtocolConnectionClosed(tracker.protocol, tracker.Endpoint, close, tracker.SessionID)
}

type WebSocketSessionTracker struct {
	ProtocolSessionTracker
}

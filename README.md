# go-drmanhattan

`go-drmanhattan` is the Go member of the DrManhattan observability family.

The package keeps event publication and protocol telemetry explicit without importing JVM assumptions into Go code.

It provides a compact runtime for:

- event modeling
- observer publication
- enrichers
- protocol lifecycle telemetry
- stateful session tracking

The goal is to make event flow easier to standardize, easier to reason about, and less vulnerable to common mistakes around vendor coupling, protocol lifecycle tracking, retry visibility and message-oriented observability.

## Why Use DrManhattan

`go-drmanhattan` is useful when a system needs observability but should not let transport or telemetry concerns leak into business code.

Typical gains include:

- a single event vocabulary across services and protocol layers
- lower coupling to analytics, logging and monitoring vendors
- easier migration between providers because the domain emits neutral events
- more explicit communication timelines for stateful protocols
- better operational visibility during failures, retries and reconnect flows

## Asynchronous Work

The package is especially useful in asynchronous and message-oriented systems.

Asynchrony usually makes systems harder to interpret because cause and effect are separated in time:

- a connection starts in one place
- a message arrives later in another place
- a retry is scheduled elsewhere
- an error is observed after the original action has already left the current call stack

`go-drmanhattan` improves this by giving those steps a shared event model and a shared session context.

## What DrManhattan Does Not Claim

`go-drmanhattan` does not try to replace your network stack, your analytics provider or your monitoring backend.

It does not open WebSocket connections, execute HTTP calls or guarantee that every team will model events with identical naming conventions. The package is intentionally narrower than that: it standardizes event construction, enrichment and publication so the rest of the system can evolve without forcing the domain layer to know too much about the final destination of those events.

## Repository

- source: [github.com/animalab-netizen/go-drmanhattan](https://github.com/animalab-netizen/go-drmanhattan)

## Status

`go-drmanhattan` is in early public release stage and evolving through incremental compatibility-safe improvements.

## Coordinates

- module: `github.com/animalab-netizen/go-drmanhattan`
- package: `drmanhattan`
- version: `0.1.2`

Installation:

```bash
go get github.com/animalab-netizen/go-drmanhattan
```

## Public API

- `Event`
- `EventObserver`, `ObserverFunc`
- `EventEnricher`, `EnricherFunc`
- `EventBus`
- `DefaultEventBus`
- `CommonMetadata`
- `CommonMetadataEnricher`
- `HttpError`
- `Protocol`
- `ProtocolEndpoint`
- `ProtocolMessage`
- `ProtocolMessageDirection`
- `ProtocolFailure`
- `ProtocolClose`
- `EventFactory`
- `DrManhattan`
- `ProtocolSessionTracker`
- `WebSocketSessionTracker`

## Core Concepts

### 1. Event

`Event` is the immutable unit of observation in the package.

### 2. Enricher

`EventEnricher` adds context without requiring the producer to know the final destination of the event.

### 3. EventBus

`EventBus` publishes events to one or more observers.

`DefaultEventBus` delivers observers in subscription order and isolates observer panics so a failing observer does not prevent later observers from receiving the same event.

### 4. EventFactory

`EventFactory` is the main construction layer for common event categories.

### 5. Protocol Sessions

`ProtocolSessionTracker` and `WebSocketSessionTracker` provide a higher-level model for stateful communication timelines.

## Basic Example

```go
package main

import (
    "fmt"

    "github.com/animalab-netizen/go-drmanhattan/drmanhattan"
)

func main() {
    bus := drmanhattan.NewDefaultEventBus(nil, nil)
    bus.Subscribe(drmanhattan.ObserverFunc(func(event drmanhattan.Event) {
        fmt.Println(event.Name, event.Attributes)
    }))

    metadata := &drmanhattan.CommonMetadata{
        AppVersion:  "1.0.0",
        Platform:    "go",
        Environment: "prod",
    }

    tracker := drmanhattan.NewDrManhattan(
        bus,
        drmanhattan.NewEventFactory(metadata, nil),
    )

    tracker.ScreenViewed("Home")
    tracker.HTTPError("Checkout", drmanhattan.HttpError{Code: 500, Type: "server_error"})
}
```

## Session Example

```go
session := tracker.ProtocolSession(
    drmanhattan.ProtocolMqtt,
    drmanhattan.ProtocolEndpoint{Name: "broker"},
    "mqtt-9",
)

session.ConnectionStarted(nil)
session.HeartbeatSent("hb-out-1", nil)
session.ReconnectScheduled(2, 1500, "network_lost", nil)
```

## Validation

```bash
go test ./...
```

## Publishing

See [PUBLICATION.md](/Users/caiosanchezchristino/Desktop/drmanhattan-projects/go-drmanhattan/PUBLICATION.md).

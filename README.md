EDA Sports Betting Demo

Overview

This repository demonstrates a small Event-Driven Architecture (EDA) implemented in Go using a simple sports betting domain. The goal is to show how producers (commands) emit domain events onto an event bus and how multiple asynchronous subscribers handle those events.

Project structure (important files)

- cmd/main.go        - Example run that emits events asynchronously
- cmd/syncmain.go    - Example run using a synchronous (blocking) flow
- internal/events/    - Event bus and event type definitions
- internal/services/  - Subscriber registration (event handlers)
- internal/betting/   - Betting use-cases that publish events
- internal/syncbet/   - Synchronous betting implementation

How it works

1. The betting functions act as command handlers (PlaceBet, SettleBet) and publish events to the EventBus.
2. The EventBus delivers published events to all registered subscribers.
3. Subscribers react to events (e.g., update balances, notify users, record audit logs) independently and asynchronously.

Run the demo

- Asynchronous demo (non-blocking subscribers):
  go run ./cmd/main.go

- Synchronous/demo that uses a blocking flow:
  go run ./cmd/syncmain.go

- Test harness:
  go run ./cmd/testmain.go

Expected output

The async demo prints actions like "Placing bet...", "Settling bet..." and then subscriber output from services (e.g. notifications, ledger entries). The program sleeps briefly to let async handlers finish before exiting.

Extending the demo

- Add new event types to internal/events/types.go
- Register new subscribers in internal/services/subscribers.go
- Publish events from any new domain commands in internal/betting or other packages

Notes

This is a learning/demo project and not production-ready. For production consider using a robust messaging system (Kafka, NATS, RabbitMQ), distributed tracing, idempotency, retry/backoff, and durable persistence.

License

MIT


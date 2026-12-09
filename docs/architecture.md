# Architecture

## Domain boundary

`internal/commandcenter` owns the operational state and invariants:

- **Games** have stable IDs and `live`, `maintenance`, or `offline` states.
- **Capacity** is configured per known game. A capacity change cannot reduce the limit below the current active-player count.
- **Sessions** reserve player slots atomically when started. Sessions are counted as active until ended.
- **Incidents** are recorded against known games, validated by severity, and remain open until resolved.
- **Moderation actions** are validated and retained against a session while it is active.

`Center` protects its maps and moderation log with a mutex. Mutations validate and update state under the same exclusive lock, preventing concurrent starts from oversubscribing a game. `Dashboard` aggregates under a read lock; `Games` returns a sorted copy rather than exposing internal storage.

## Execution

`cmd/demo` composes the domain service with representative records and prints a dashboard. There are no network dependencies. The package is ready to be embedded in an API or worker, with storage and identity boundaries intentionally left to those adapters.

## Validation

Unit tests exercise successful lifecycle transitions, capacity enforcement, game availability, and invalid incident/moderation data. CI runs `gofmt`, `go vet`, `go test`, `go build`, and the demonstration.

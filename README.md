# ECO Gaming Command Center

An in-memory Go operations core for managing a live-game portfolio. It tracks game availability, per-game player capacity, active sessions, operational incidents, and auditable moderation actions.

## Capabilities

- Register games in live, maintenance, or offline states.
- Configure player limits and reject sessions that exceed capacity.
- Start and end sessions while maintaining active-player counts.
- Record and resolve incidents with validated severity.
- Apply validated warnings, mutes, suspensions, and bans to players in active sessions.
- Generate a deterministic dashboard snapshot across games, sessions, capacity, incidents, and moderation.

## Run the demonstration

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Architecture

The `internal/commandcenter` package is a thread-safe in-memory domain service. Each operation validates its inputs and relevant invariants while holding the store lock; dashboard reads use a read lock and return aggregate values. See [the architecture guide](docs/architecture.md) and [the project page](docs/index.html).

This starter deliberately has no external database, game-server integration, or identity provider. Callers provide event IDs and timestamps; persistence and authentication can be added behind the domain boundary.

package commandcenter

import (
	"errors"
	"testing"
	"time"
)

func TestGamingOperationsAndDashboard(t *testing.T) {
	center := New()
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	if err := center.UpsertGame(Game{ID: "racer", Title: "ECO Racer"}); err != nil {
		t.Fatal(err)
	}
	if err := center.SetCapacity("racer", 100); err != nil {
		t.Fatal(err)
	}
	if err := center.StartSession(Session{ID: "session-1", GameID: "racer", Players: 40, StartedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := center.RecordIncident(Incident{
		ID: "incident-1", GameID: "racer", Severity: "high", Summary: "Matchmaking latency",
		CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := center.ApplyModeration(ModerationAction{
		ID: "action-1", SessionID: "session-1", PlayerID: "player-7", Kind: "warn",
		Reason: "Abusive chat", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	want := Dashboard{
		Games: 1, LiveGames: 1, ActiveSessions: 1, ActivePlayers: 40, Capacity: 100,
		OpenIncidents: 1, ModerationActions: 1,
	}
	if got := center.Dashboard(); got != want {
		t.Fatalf("Dashboard() = %+v, want %+v", got, want)
	}
	if err := center.ResolveIncident("incident-1"); err != nil {
		t.Fatal(err)
	}
	if err := center.EndSession("session-1", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := center.Dashboard(); got.OpenIncidents != 0 || got.ActiveSessions != 0 || got.ActivePlayers != 0 {
		t.Fatalf("resolved operations remained active: %+v", got)
	}
}

func TestGamingOperationsEnforceCapacityAndGameState(t *testing.T) {
	center := New()
	now := time.Now().UTC()
	if err := center.UpsertGame(Game{ID: "arena", Title: "Arena", Status: GameLive}); err != nil {
		t.Fatal(err)
	}
	if err := center.SetCapacity("arena", 10); err != nil {
		t.Fatal(err)
	}
	if err := center.StartSession(Session{ID: "full", GameID: "arena", Players: 10, StartedAt: now}); err != nil {
		t.Fatal(err)
	}
	err := center.StartSession(Session{ID: "overflow", GameID: "arena", Players: 1, StartedAt: now})
	if !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("StartSession() error = %v, want capacity exceeded", err)
	}
	if err := center.UpsertGame(Game{ID: "paused", Title: "Paused", Status: GameMaintenance}); err != nil {
		t.Fatal(err)
	}
	if err := center.SetCapacity("paused", 10); err != nil {
		t.Fatal(err)
	}
	err = center.StartSession(Session{ID: "maintenance", GameID: "paused", Players: 1, StartedAt: now})
	if !errors.Is(err, ErrGameUnavailable) {
		t.Fatalf("StartSession() error = %v, want unavailable game", err)
	}
}

func TestGamingOperationsValidateRecords(t *testing.T) {
	center := New()
	now := time.Now().UTC()
	if err := center.UpsertGame(Game{ID: "game", Title: "Game"}); err != nil {
		t.Fatal(err)
	}
	if err := center.SetCapacity("game", 4); err != nil {
		t.Fatal(err)
	}
	if err := center.StartSession(Session{ID: "session", GameID: "game", Players: 2, StartedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := center.SetCapacity("game", 1); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("SetCapacity() error = %v, want capacity exceeded", err)
	}
	if err := center.ApplyModeration(ModerationAction{
		ID: "invalid", SessionID: "session", PlayerID: "player", Kind: "delete",
		Reason: "unsupported action", CreatedAt: now,
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("ApplyModeration() error = %v, want invalid operation", err)
	}
	if err := center.RecordIncident(Incident{
		ID: "bad", GameID: "game", Severity: "urgent", Summary: "unknown severity", CreatedAt: now,
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("RecordIncident() error = %v, want invalid operation", err)
	}
}

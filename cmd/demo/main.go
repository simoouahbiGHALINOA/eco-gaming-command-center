package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-gaming-command-center/internal/commandcenter"
)

func main() {
	center := commandcenter.New()
	now := time.Now().UTC()
	if err := center.UpsertGame(commandcenter.Game{ID: "starfall", Title: "Starfall", Status: commandcenter.GameLive}); err != nil {
		log.Fatal(err)
	}
	if err := center.SetCapacity("starfall", 500); err != nil {
		log.Fatal(err)
	}
	if err := center.StartSession(commandcenter.Session{
		ID: "match-42", GameID: "starfall", Players: 48, StartedAt: now,
	}); err != nil {
		log.Fatal(err)
	}
	if err := center.RecordIncident(commandcenter.Incident{
		ID: "incident-7", GameID: "starfall", Severity: "medium",
		Summary: "Elevated matchmaking latency", CreatedAt: now,
	}); err != nil {
		log.Fatal(err)
	}
	if err := center.ApplyModeration(commandcenter.ModerationAction{
		ID: "moderation-19", SessionID: "match-42", PlayerID: "player-8",
		Kind: "warn", Reason: "Repeated abusive chat", CreatedAt: now,
	}); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Gaming operations dashboard: %+v\n", center.Dashboard())
}

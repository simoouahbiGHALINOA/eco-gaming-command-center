package commandcenter

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var (
	ErrInvalid          = errors.New("invalid gaming operation")
	ErrNotFound         = errors.New("gaming record not found")
	ErrCapacityExceeded = errors.New("game capacity exceeded")
	ErrGameUnavailable  = errors.New("game is not available for new sessions")
)

type GameStatus string

const (
	GameLive        GameStatus = "live"
	GameMaintenance GameStatus = "maintenance"
	GameOffline     GameStatus = "offline"
)

type Game struct {
	ID     string
	Title  string
	Status GameStatus
}

type Session struct {
	ID        string
	GameID    string
	Players   int
	StartedAt time.Time
	EndedAt   time.Time
}

type Incident struct {
	ID        string
	GameID    string
	Severity  string
	Summary   string
	CreatedAt time.Time
	Resolved  bool
}

type ModerationAction struct {
	ID        string
	SessionID string
	PlayerID  string
	Kind      string
	Reason    string
	CreatedAt time.Time
}

type Dashboard struct {
	Games             int
	LiveGames         int
	ActiveSessions    int
	ActivePlayers     int
	Capacity          int
	OpenIncidents     int
	ModerationActions int
}

type Center struct {
	mu         sync.RWMutex
	games      map[string]Game
	capacities map[string]int
	sessions   map[string]Session
	incidents  map[string]Incident
	moderation []ModerationAction
}

func New() *Center {
	return &Center{
		games:      make(map[string]Game),
		capacities: make(map[string]int),
		sessions:   make(map[string]Session),
		incidents:  make(map[string]Incident),
	}
}

func (c *Center) UpsertGame(game Game) error {
	if game.ID == "" || game.Title == "" {
		return fmt.Errorf("%w: game id and title are required", ErrInvalid)
	}
	if game.Status == "" {
		game.Status = GameLive
	}
	if game.Status != GameLive && game.Status != GameMaintenance && game.Status != GameOffline {
		return fmt.Errorf("%w: unsupported game status %q", ErrInvalid, game.Status)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.games[game.ID] = game
	return nil
}

func (c *Center) SetCapacity(gameID string, maxPlayers int) error {
	if gameID == "" || maxPlayers <= 0 {
		return fmt.Errorf("%w: game id and positive capacity are required", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.games[gameID]; !ok {
		return ErrNotFound
	}
	if c.activePlayersLocked(gameID) > maxPlayers {
		return ErrCapacityExceeded
	}
	c.capacities[gameID] = maxPlayers
	return nil
}

func (c *Center) StartSession(session Session) error {
	if session.ID == "" || session.GameID == "" || session.Players <= 0 || session.StartedAt.IsZero() {
		return fmt.Errorf("%w: session id, game id, start time, and positive player count are required", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.sessions[session.ID]; exists {
		return fmt.Errorf("%w: session %q already exists", ErrInvalid, session.ID)
	}
	game, ok := c.games[session.GameID]
	if !ok {
		return ErrNotFound
	}
	if game.Status != GameLive {
		return ErrGameUnavailable
	}
	capacity, ok := c.capacities[session.GameID]
	if !ok {
		return fmt.Errorf("%w: capacity has not been configured", ErrInvalid)
	}
	if c.activePlayersLocked(session.GameID)+session.Players > capacity {
		return ErrCapacityExceeded
	}
	c.sessions[session.ID] = session
	return nil
}

func (c *Center) EndSession(sessionID string, endedAt time.Time) error {
	if sessionID == "" || endedAt.IsZero() {
		return fmt.Errorf("%w: session id and end time are required", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	session, ok := c.sessions[sessionID]
	if !ok {
		return ErrNotFound
	}
	if !session.EndedAt.IsZero() {
		return fmt.Errorf("%w: session %q has already ended", ErrInvalid, sessionID)
	}
	if endedAt.Before(session.StartedAt) {
		return fmt.Errorf("%w: end time precedes start time", ErrInvalid)
	}
	session.EndedAt = endedAt
	c.sessions[sessionID] = session
	return nil
}

func (c *Center) RecordIncident(incident Incident) error {
	if incident.ID == "" || incident.GameID == "" || incident.Summary == "" || incident.CreatedAt.IsZero() {
		return fmt.Errorf("%w: incident id, game id, summary, and creation time are required", ErrInvalid)
	}
	switch incident.Severity {
	case "low", "medium", "high", "critical":
	default:
		return fmt.Errorf("%w: unsupported incident severity %q", ErrInvalid, incident.Severity)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.games[incident.GameID]; !ok {
		return ErrNotFound
	}
	if _, exists := c.incidents[incident.ID]; exists {
		return fmt.Errorf("%w: incident %q already exists", ErrInvalid, incident.ID)
	}
	c.incidents[incident.ID] = incident
	return nil
}

func (c *Center) ResolveIncident(incidentID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	incident, ok := c.incidents[incidentID]
	if !ok {
		return ErrNotFound
	}
	incident.Resolved = true
	c.incidents[incidentID] = incident
	return nil
}

func (c *Center) ApplyModeration(action ModerationAction) error {
	if action.ID == "" || action.SessionID == "" || action.PlayerID == "" || action.Reason == "" || action.CreatedAt.IsZero() {
		return fmt.Errorf("%w: moderation id, session, player, reason, and creation time are required", ErrInvalid)
	}
	switch action.Kind {
	case "warn", "mute", "suspend", "ban":
	default:
		return fmt.Errorf("%w: unsupported moderation action %q", ErrInvalid, action.Kind)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	session, ok := c.sessions[action.SessionID]
	if !ok {
		return ErrNotFound
	}
	if !session.EndedAt.IsZero() {
		return fmt.Errorf("%w: cannot moderate a player in an ended session", ErrInvalid)
	}
	for _, existing := range c.moderation {
		if existing.ID == action.ID {
			return fmt.Errorf("%w: moderation action %q already exists", ErrInvalid, action.ID)
		}
	}
	c.moderation = append(c.moderation, action)
	return nil
}

func (c *Center) Dashboard() Dashboard {
	c.mu.RLock()
	defer c.mu.RUnlock()
	dashboard := Dashboard{
		Games:             len(c.games),
		ModerationActions: len(c.moderation),
	}
	for _, game := range c.games {
		if game.Status == GameLive {
			dashboard.LiveGames++
		}
	}
	for _, capacity := range c.capacities {
		dashboard.Capacity += capacity
	}
	for _, session := range c.sessions {
		if session.EndedAt.IsZero() {
			dashboard.ActiveSessions++
			dashboard.ActivePlayers += session.Players
		}
	}
	for _, incident := range c.incidents {
		if !incident.Resolved {
			dashboard.OpenIncidents++
		}
	}
	return dashboard
}

func (c *Center) Games() []Game {
	c.mu.RLock()
	defer c.mu.RUnlock()
	games := make([]Game, 0, len(c.games))
	for _, game := range c.games {
		games = append(games, game)
	}
	sort.Slice(games, func(i, j int) bool { return games[i].ID < games[j].ID })
	return games
}

func (c *Center) activePlayersLocked(gameID string) int {
	players := 0
	for _, session := range c.sessions {
		if session.GameID == gameID && session.EndedAt.IsZero() {
			players += session.Players
		}
	}
	return players
}

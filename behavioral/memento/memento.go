// Package memento demonstrates the Memento pattern
//
// CHARACTERISTICS:
// - Captures and externalizes object's internal state
// - Allows object to be restored to this state later
// - Preserves encapsulation boundaries
//
// PURPOSE:
// Use Memento when:
// - You need to save and restore snapshots of object's state
// - Direct access to state would violate encapsulation
// - You need undo/checkpoint functionality
//
// BENEFITS:
// - Preserves encapsulation (doesn't expose internal state)
// - Simplifies originator (delegates state saving)
// - Can support multiple undo levels
// - Provides rollback capabilities
//
// Reference: Snapshot/checkpoint systems
// Real-world examples: Undo mechanisms, game save states, configuration backups
package memento

import (
	"encoding/json"
	"time"
)

// === Example 1: Text Editor with History ===

// EditorMemento stores editor state
type EditorMemento struct {
	content   string
	cursorPos int
	timestamp time.Time
}

func (m *EditorMemento) GetContent() string {
	return m.content
}

// Editor is the originator
type Editor struct {
	content   string
	cursorPos int
}

func NewEditor() *Editor {
	return &Editor{
		content:   "",
		cursorPos: 0,
	}
}

func (e *Editor) Write(text string) {
	e.content += text
	e.cursorPos = len(e.content)
}

func (e *Editor) SetContent(content string) {
	e.content = content
	e.cursorPos = len(content)
}

func (e *Editor) GetContent() string {
	return e.content
}

// CreateMemento saves current state
func (e *Editor) CreateMemento() *EditorMemento {
	return &EditorMemento{
		content:   e.content,
		cursorPos: e.cursorPos,
		timestamp: time.Now(),
	}
}

// RestoreMemento restores from saved state
func (e *Editor) RestoreMemento(m *EditorMemento) {
	e.content = m.content
	e.cursorPos = m.cursorPos
}

// Caretaker manages memento history
type Caretaker struct {
	mementos []*EditorMemento
	current  int
}

func NewCaretaker() *Caretaker {
	return &Caretaker{
		mementos: make([]*EditorMemento, 0),
		current:  -1,
	}
}

func (c *Caretaker) Save(memento *EditorMemento) {
	// Remove any mementos after current position
	c.mementos = c.mementos[:c.current+1]
	c.mementos = append(c.mementos, memento)
	c.current++
}

func (c *Caretaker) Undo() *EditorMemento {
	if c.current > 0 {
		c.current--
		return c.mementos[c.current]
	}
	return nil
}

func (c *Caretaker) Redo() *EditorMemento {
	if c.current < len(c.mementos)-1 {
		c.current++
		return c.mementos[c.current]
	}
	return nil
}

// === Example 2: Game Save System ===

// GameMemento stores game state
type GameMemento struct {
	level     int
	health    int
	position  Position
	inventory []string
	saveTime  time.Time
}

type Position struct {
	X, Y int
}

// Game is the originator
type Game struct {
	Level     int
	Health    int
	Position  Position
	Inventory []string
}

func NewGame() *Game {
	return &Game{
		Level:     1,
		Health:    100,
		Position:  Position{X: 0, Y: 0},
		Inventory: make([]string, 0),
	}
}

// Save creates a memento
func (g *Game) Save() *GameMemento {
	// Deep copy inventory
	invCopy := make([]string, len(g.Inventory))
	copy(invCopy, g.Inventory)

	return &GameMemento{
		level:     g.Level,
		health:    g.Health,
		position:  g.Position,
		inventory: invCopy,
		saveTime:  time.Now(),
	}
}

// Load restores from memento
func (g *Game) Load(m *GameMemento) {
	g.Level = m.level
	g.Health = m.health
	g.Position = m.position

	// Deep copy inventory
	g.Inventory = make([]string, len(m.inventory))
	copy(g.Inventory, m.inventory)
}

// SaveManager manages game saves
type SaveManager struct {
	saves map[string]*GameMemento
}

func NewSaveManager() *SaveManager {
	return &SaveManager{
		saves: make(map[string]*GameMemento),
	}
}

func (sm *SaveManager) SaveGame(name string, memento *GameMemento) {
	sm.saves[name] = memento
}

func (sm *SaveManager) LoadGame(name string) *GameMemento {
	return sm.saves[name]
}

func (sm *SaveManager) ListSaves() []string {
	names := make([]string, 0, len(sm.saves))
	for name := range sm.saves {
		names = append(names, name)
	}
	return names
}

// === Example 3: Configuration Snapshot ===

// ConfigMemento stores configuration
type ConfigMemento struct {
	data []byte
}

// AppConfig is the originator
type AppConfig struct {
	Settings map[string]any
}

func NewAppConfig() *AppConfig {
	return &AppConfig{
		Settings: make(map[string]any),
	}
}

func (c *AppConfig) Set(key string, value any) {
	c.Settings[key] = value
}

func (c *AppConfig) Get(key string) any {
	return c.Settings[key]
}

// Snapshot creates a memento
func (c *AppConfig) Snapshot() (*ConfigMemento, error) {
	data, err := json.Marshal(c.Settings)
	if err != nil {
		return nil, err
	}
	return &ConfigMemento{data: data}, nil
}

// Restore from memento
func (c *AppConfig) Restore(m *ConfigMemento) error {
	settings := make(map[string]any)
	if err := json.Unmarshal(m.data, &settings); err != nil {
		return err
	}
	c.Settings = settings
	return nil
}

// ConfigHistory manages configuration versions
type ConfigHistory struct {
	versions []*ConfigMemento
	labels   map[string]int
}

func NewConfigHistory() *ConfigHistory {
	return &ConfigHistory{
		versions: make([]*ConfigMemento, 0),
		labels:   make(map[string]int),
	}
}

func (h *ConfigHistory) SaveVersion(memento *ConfigMemento, label string) {
	h.versions = append(h.versions, memento)
	if label != "" {
		h.labels[label] = len(h.versions) - 1
	}
}

func (h *ConfigHistory) GetVersion(label string) *ConfigMemento {
	if idx, ok := h.labels[label]; ok {
		return h.versions[idx]
	}
	return nil
}

func (h *ConfigHistory) GetLatest() *ConfigMemento {
	if len(h.versions) > 0 {
		return h.versions[len(h.versions)-1]
	}
	return nil
}

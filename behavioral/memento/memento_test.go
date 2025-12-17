package memento

import "testing"

func TestEditorMemento(t *testing.T) {
	editor := NewEditor()
	caretaker := NewCaretaker()

	// Initial state
	caretaker.Save(editor.CreateMemento())

	// Make changes
	editor.Write("Hello")
	caretaker.Save(editor.CreateMemento())

	editor.Write(" World")
	caretaker.Save(editor.CreateMemento())

	// Undo
	if m := caretaker.Undo(); m != nil {
		editor.RestoreMemento(m)
	}

	if editor.GetContent() != "Hello" {
		t.Errorf("Expected 'Hello', got %q", editor.GetContent())
	}

	// Redo
	if m := caretaker.Redo(); m != nil {
		editor.RestoreMemento(m)
	}

	if editor.GetContent() != "Hello World" {
		t.Errorf("Expected 'Hello World', got %q", editor.GetContent())
	}
}

func TestGameSave(t *testing.T) {
	game := NewGame()
	saveManager := NewSaveManager()

	// Play game
	game.Level = 5
	game.Health = 75
	game.Position = Position{X: 100, Y: 200}
	game.Inventory = []string{"sword", "shield"}

	// Save
	saveManager.SaveGame("checkpoint1", game.Save())

	// Continue playing
	game.Level = 10
	game.Health = 50
	game.Inventory = append(game.Inventory, "potion")

	// Load previous save
	if save := saveManager.LoadGame("checkpoint1"); save != nil {
		game.Load(save)
	}

	// Verify restored state
	if game.Level != 5 {
		t.Errorf("Expected level 5, got %d", game.Level)
	}

	if game.Health != 75 {
		t.Errorf("Expected health 75, got %d", game.Health)
	}

	if len(game.Inventory) != 2 {
		t.Errorf("Expected 2 items, got %d", len(game.Inventory))
	}
}

func TestConfigSnapshot(t *testing.T) {
	config := NewAppConfig()
	history := NewConfigHistory()

	// Initial config
	config.Set("theme", "dark")
	config.Set("fontSize", 14)

	snapshot1, _ := config.Snapshot()
	history.SaveVersion(snapshot1, "v1")

	// Update config
	config.Set("theme", "light")
	config.Set("fontSize", 16)

	snapshot2, _ := config.Snapshot()
	history.SaveVersion(snapshot2, "v2")

	// Restore to v1
	if version := history.GetVersion("v1"); version != nil {
		config.Restore(version)
	}

	if config.Get("theme") != "dark" {
		t.Errorf("Expected theme 'dark', got %q", config.Get("theme"))
	}

	if config.Get("fontSize") != float64(14) {
		t.Errorf("Expected fontSize 14, got %v", config.Get("fontSize"))
	}
}

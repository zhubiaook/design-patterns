package command

import "testing"

func TestTextEditorCommands(t *testing.T) {
	editor := NewTextEditor()
	history := NewCommandHistory()

	// Execute commands
	history.Execute(NewWriteCommand(editor, "Hello"))
	history.Execute(NewWriteCommand(editor, " World"))

	if editor.GetContent() != "Hello World" {
		t.Errorf("Expected 'Hello World', got %q", editor.GetContent())
	}

	// Undo
	history.Undo()
	if editor.GetContent() != "Hello" {
		t.Errorf("Expected 'Hello', got %q", editor.GetContent())
	}

	// Redo
	history.Redo()
	if editor.GetContent() != "Hello World" {
		t.Errorf("Expected 'Hello World', got %q", editor.GetContent())
	}

	// Delete and undo
	history.Execute(NewDeleteCommand(editor, 6))
	if editor.GetContent() != "Hello" {
		t.Errorf("Expected 'Hello', got %q", editor.GetContent())
	}

	history.Undo()
	if editor.GetContent() != "Hello World" {
		t.Errorf("Expected 'Hello World', got %q", editor.GetContent())
	}
}

func TestDatabaseTransaction(t *testing.T) {
	db := NewDatabase()

	// Create transaction
	tx := NewTransaction()
	tx.Add(NewInsertCommand(db, "user1", "Alice"))
	tx.Add(NewInsertCommand(db, "user2", "Bob"))
	tx.Add(NewUpdateCommand(db, "user1", "Alice Smith"))

	// Execute transaction
	err := tx.Execute()
	if err != nil {
		t.Fatalf("Transaction failed: %v", err)
	}

	if db.records["user1"] != "Alice Smith" {
		t.Errorf("Expected 'Alice Smith', got %q", db.records["user1"])
	}

	// Rollback
	tx.Rollback()
	if _, exists := db.records["user1"]; exists {
		t.Error("Expected user1 to be removed after rollback")
	}
}

func TestRemoteControl(t *testing.T) {
	light := &Light{}
	remote := &RemoteControl{}

	// Turn on
	remote.SetCommand(NewTurnOnCommand(light))
	remote.PressButton()

	if light.GetStatus() != "on" {
		t.Errorf("Expected light on, got %s", light.GetStatus())
	}
}

func TestCommandUndo(t *testing.T) {
	editor := NewTextEditor()
	history := NewCommandHistory()

	// Can't undo when history is empty
	err := history.Undo()
	if err == nil {
		t.Error("Expected error when undoing empty history")
	}

	// Execute and undo multiple times
	for i := 0; i < 5; i++ {
		history.Execute(NewWriteCommand(editor, "x"))
	}

	if editor.GetContent() != "xxxxx" {
		t.Errorf("Expected 'xxxxx', got %q", editor.GetContent())
	}

	// Undo all
	for i := 0; i < 5; i++ {
		history.Undo()
	}

	if editor.GetContent() != "" {
		t.Errorf("Expected empty content, got %q", editor.GetContent())
	}

	// Can't redo beyond history
	for i := 0; i < 5; i++ {
		history.Redo()
	}
	err = history.Redo()
	if err == nil {
		t.Error("Expected error when redoing beyond history")
	}
}

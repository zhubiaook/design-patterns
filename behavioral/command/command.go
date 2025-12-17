// Package command demonstrates the Command pattern
//
// CHARACTERISTICS:
// - Encapsulates a request as an object
// - Allows parameterization of clients with different requests
// - Supports undoable operations
//
// PURPOSE:
// Use Command when:
// - You want to parameterize objects with operations
// - You need to queue operations, schedule execution, or execute remotely
// - You need to support undo/redo functionality
// - You want to structure system around high-level operations
//
// BENEFITS:
// - Decouples object that invokes operation from one that performs it
// - Easy to add new commands without changing existing code
// - Supports undo/redo functionality naturally
// - Can compose commands into macro commands
//
// Reference: Database transaction patterns, UI undo/redo systems
// Real-world examples: Text editor operations, transaction managers recording
package command

import (
	"fmt"
	"log"
)

// === Example 1: Text Editor with Undo/Redo ===

// Command interface
type Command interface {
	Execute() error
	Undo() error
	GetName() string
}

// TextEditor is the receiver
type TextEditor struct {
	content string
}

func NewTextEditor() *TextEditor {
	return &TextEditor{content: ""}
}

func (e *TextEditor) GetContent() string {
	return e.content
}

func (e *TextEditor) Write(text string) {
	e.content += text
}

func (e *TextEditor) Delete(count int) string {
	if count > len(e.content) {
		count = len(e.content)
	}
	deleted := e.content[len(e.content)-count:]
	e.content = e.content[:len(e.content)-count]
	return deleted
}

// WriteCommand is a concrete command
type WriteCommand struct {
	editor *TextEditor
	text   string
}

func NewWriteCommand(editor *TextEditor, text string) *WriteCommand {
	return &WriteCommand{editor: editor, text: text}
}

func (c *WriteCommand) Execute() error {
	c.editor.Write(c.text)
	return nil
}

func (c *WriteCommand) Undo() error {
	c.editor.Delete(len(c.text))
	return nil
}

func (c *WriteCommand) GetName() string {
	return fmt.Sprintf("Write(%q)", c.text)
}

// DeleteCommand is another concrete command
type DeleteCommand struct {
	editor  *TextEditor
	count   int
	deleted string
}

func NewDeleteCommand(editor *TextEditor, count int) *DeleteCommand {
	return &DeleteCommand{editor: editor, count: count}
}

func (c *DeleteCommand) Execute() error {
	c.deleted = c.editor.Delete(c.count)
	return nil
}

func (c *DeleteCommand) Undo() error {
	c.editor.Write(c.deleted)
	return nil
}

func (c *DeleteCommand) GetName() string {
	return fmt.Sprintf("Delete(%d)", c.count)
}

// CommandHistory manages undo/redo
type CommandHistory struct {
	history []Command
	current int
}

func NewCommandHistory() *CommandHistory {
	return &CommandHistory{
		history: make([]Command, 0),
		current: -1,
	}
}

func (h *CommandHistory) Execute(cmd Command) error {
	// Remove any commands after current position (for redo)
	h.history = h.history[:h.current+1]

	if err := cmd.Execute(); err != nil {
		return err
	}

	h.history = append(h.history, cmd)
	h.current++
	return nil
}

func (h *CommandHistory) Undo() error {
	if h.current < 0 {
		return fmt.Errorf("nothing to undo")
	}

	cmd := h.history[h.current]
	if err := cmd.Undo(); err != nil {
		return err
	}

	h.current--
	return nil
}

func (h *CommandHistory) Redo() error {
	if h.current >= len(h.history)-1 {
		return fmt.Errorf("nothing to redo")
	}

	h.current++
	cmd := h.history[h.current]
	return cmd.Execute()
}

// === Example 2: Database Transaction ===

// Database is the receiver
type Database struct {
	records map[string]string
}

func NewDatabase() *Database {
	return &Database{
		records: make(map[string]string),
	}
}

// InsertCommand inserts a record
type InsertCommand struct {
	db    *Database
	key   string
	value string
}

func NewInsertCommand(db *Database, key, value string) *InsertCommand {
	return &InsertCommand{db: db, key: key, value: value}
}

func (c *InsertCommand) Execute() error {
	c.db.records[c.key] = c.value
	log.Printf("Inserted: %s = %s", c.key, c.value)
	return nil
}

func (c *InsertCommand) Undo() error {
	delete(c.db.records, c.key)
	log.Printf("Rolled back insert: %s", c.key)
	return nil
}

func (c *InsertCommand) GetName() string {
	return fmt.Sprintf("Insert(%s)", c.key)
}

// UpdateCommand updates a record
type UpdateCommand struct {
	db       *Database
	key      string
	newValue string
	oldValue string
}

func NewUpdateCommand(db *Database, key, newValue string) *UpdateCommand {
	return &UpdateCommand{
		db:       db,
		key:      key,
		newValue: newValue,
		oldValue: db.records[key],
	}
}

func (c *UpdateCommand) Execute() error {
	c.db.records[c.key] = c.newValue
	log.Printf("Updated: %s = %s", c.key, c.newValue)
	return nil
}

func (c *UpdateCommand) Undo() error {
	c.db.records[c.key] = c.oldValue
	log.Printf("Rolled back update: %s = %s", c.key, c.oldValue)
	return nil
}

func (c *UpdateCommand) GetName() string {
	return fmt.Sprintf("Update(%s)", c.key)
}

// Transaction executes multiple commands atomically
type Transaction struct {
	commands []Command
}

func NewTransaction() *Transaction {
	return &Transaction{
		commands: make([]Command, 0),
	}
}

func (t *Transaction) Add(cmd Command) {
	t.commands = append(t.commands, cmd)
}

func (t *Transaction) Execute() error {
	for _, cmd := range t.commands {
		if err := cmd.Execute(); err != nil {
			// Rollback on error
			t.Rollback()
			return err
		}
	}
	return nil
}

func (t *Transaction) Rollback() {
	// Undo in reverse order
	for i := len(t.commands) - 1; i >= 0; i-- {
		t.commands[i].Undo()
	}
}

// === Example 3: Remote Control (IoT) ===

// Device interface
type Device interface {
	TurnOn()
	TurnOff()
	GetStatus() string
}

// Light device
type Light struct {
	isOn bool
}

func (l *Light) TurnOn() {
	l.isOn = true
}

func (l *Light) TurnOff() {
	l.isOn = false
}

func (l *Light) GetStatus() string {
	if l.isOn {
		return "on"
	}
	return "off"
}

// TurnOnCommand for devices
type TurnOnCommand struct {
	device Device
}

func NewTurnOnCommand(device Device) *TurnOnCommand {
	return &TurnOnCommand{device: device}
}

func (c *TurnOnCommand) Execute() error {
	c.device.TurnOn()
	return nil
}

func (c *TurnOnCommand) Undo() error {
	c.device.TurnOff()
	return nil
}

func (c *TurnOnCommand) GetName() string {
	return "TurnOn"
}

// RemoteControl is the invoker
type RemoteControl struct {
	command Command
}

func (r *RemoteControl) SetCommand(cmd Command) {
	r.command = cmd
}

func (r *RemoteControl) PressButton() error {
	if r.command != nil {
		return r.command.Execute()
	}
	return nil
}

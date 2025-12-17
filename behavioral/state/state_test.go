package state

import (
	"strings"
	"testing"
)

func TestTCPConnection(t *testing.T) {
	conn := NewTCPConnection()

	// Try to write when closed
	result := conn.Write("data")
	if !strings.Contains(result, "Error") {
		t.Errorf("Expected error writing to closed connection, got: %s", result)
	}

	// Open connection
	result = conn.Open()
	if !strings.Contains(result, "opened") {
		t.Errorf("Expected 'opened', got: %s", result)
	}

	// Write when open
	result = conn.Write("hello")
	if !strings.Contains(result, "hello") {
		t.Errorf("Expected write to succeed, got: %s", result)
	}

	// Read when open
	result = conn.Read()
	if !strings.Contains(result, "Reading") {
		t.Errorf("Expected read to succeed, got: %s", result)
	}

	// Close connection
	result = conn.Close()
	if !strings.Contains(result, "closed") {
		t.Errorf("Expected 'closed', got: %s", result)
	}

	// Try to read when closed
	result = conn.Read()
	if !strings.Contains(result, "Error") {
		t.Errorf("Expected error reading from closed connection, got: %s", result)
	}
}

func TestDocumentWorkflow(t *testing.T) {
	doc := NewDocument()

	if doc.GetStateName() != "Draft" {
		t.Errorf("Expected initial state 'Draft', got %s", doc.GetStateName())
	}

	// Edit draft
	result := doc.Edit("New content")
	if !strings.Contains(result, "Editing") {
		t.Errorf("Expected edit to succeed, got: %s", result)
	}

	// Publish to moderation
	result = doc.Publish()
	if !strings.Contains(result, "moderation") {
		t.Errorf("Expected 'moderation', got: %s", result)
	}

	if doc.GetStateName() != "Moderation" {
		t.Errorf("Expected state 'Moderation', got %s", doc.GetStateName())
	}

	// Cannot edit in moderation
	result = doc.Edit("More content")
	if !strings.Contains(result, "Cannot") {
		t.Errorf("Expected edit to fail, got: %s", result)
	}

	// Approve
	result = doc.Approve()
	if !strings.Contains(result, "published") {
		t.Errorf("Expected 'published', got: %s", result)
	}

	if doc.GetStateName() != "Published" {
		t.Errorf("Expected state 'Published', got %s", doc.GetStateName())
	}
}

func TestVendingMachine(t *testing.T) {
	vm := NewVendingMachine()

	// Cannot select product without money
	result := vm.SelectProduct("Coke")
	if !strings.Contains(result, "Please insert coin") {
		t.Errorf("Expected 'insert coin', got: %s", result)
	}

	// Insert coin
	result = vm.InsertCoin()
	if !strings.Contains(result, "inserted") {
		t.Errorf("Expected 'inserted', got: %s", result)
	}

	// Select product
	result = vm.SelectProduct("Coke")
	if !strings.Contains(result, "Coke") {
		t.Errorf("Expected 'Coke selected', got: %s", result)
	}

	// Dispense
	result = vm.Dispense()
	if !strings.Contains(result, "Dispensing") || !strings.Contains(result, "Coke") {
		t.Errorf("Expected 'Dispensing Coke', got: %s", result)
	}

	// Should be back to idle
	result = vm.Dispense()
	if !strings.Contains(result, "insert coin") {
		t.Errorf("Expected idle state, got: %s", result)
	}
}

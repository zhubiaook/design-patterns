// Package state demonstrates the State pattern
//
// CHARACTERISTICS:
// - Allows object to alter behavior when internal state changes
// - Object appears to change its class
// - Encapsulates state-specific behavior
//
// PURPOSE:
// Use State when:
// - Object behavior depends on its state and must change at runtime
// - Operations have large conditional statements on object's state
// - State transitions are explicit
//
// BENEFITS:
// - Localizes state-specific behavior
// - Makes state transitions explicit
// - State objects can be shared
// - Easier to add new states
//
// Reference: FSM (Finite State Machine) implementations
// Real-world examples: TCP connections, document workflows, game states
package state

import (
	"fmt"
)

// === Example 1: TCP Connection State ===

// ConnectionState interface
type ConnectionState interface {
	Open() string
	Close() string
	Read() string
	Write(data string) string
}

// TCPConnection context
type TCPConnection struct {
	state ConnectionState
}

func NewTCPConnection() *TCPConnection {
	conn := &TCPConnection{}
	conn.state = &ClosedState{connection: conn}
	return conn
}

func (c *TCPConnection) SetState(state ConnectionState) {
	c.state = state
}

func (c *TCPConnection) Open() string {
	return c.state.Open()
}

func (c *TCPConnection) Close() string {
	return c.state.Close()
}

func (c *TCPConnection) Read() string {
	return c.state.Read()
}

func (c *TCPConnection) Write(data string) string {
	return c.state.Write(data)
}

// ClosedState
type ClosedState struct {
	connection *TCPConnection
}

func (s *ClosedState) Open() string {
	s.connection.SetState(&OpenState{connection: s.connection})
	return "Connection opened"
}

func (s *ClosedState) Close() string {
	return "Connection already closed"
}

func (s *ClosedState) Read() string {
	return "Error: Cannot read from closed connection"
}

func (s *ClosedState) Write(data string) string {
	return "Error: Cannot write to closed connection"
}

// OpenState
type OpenState struct {
	connection *TCPConnection
}

func (s *OpenState) Open() string {
	return "Connection already open"
}

func (s *OpenState) Close() string {
	s.connection.SetState(&ClosedState{connection: s.connection})
	return "Connection closed"
}

func (s *OpenState) Read() string {
	return "Reading data from connection"
}

func (s *OpenState) Write(data string) string {
	return fmt.Sprintf("Writing '%s' to connection", data)
}

// === Example 2: Document Workflow ===

// DocumentState interface
type DocumentState interface {
	Edit(doc *Document) string
	Publish(doc *Document) string
	Approve(doc *Document) string
	GetName() string
}

// Document context
type Document struct {
	content string
	state   DocumentState
}

func NewDocument() *Document {
	doc := &Document{content: ""}
	doc.state = &DraftState{}
	return doc
}

func (d *Document) SetState(state DocumentState) {
	d.state = state
}

func (d *Document) Edit(content string) string {
	result := d.state.Edit(d)
	d.content = content
	return result
}

func (d *Document) Publish() string {
	return d.state.Publish(d)
}

func (d *Document) Approve() string {
	return d.state.Approve(d)
}

func (d *Document) GetStateName() string {
	return d.state.GetName()
}

// DraftState
type DraftState struct{}

func (s *DraftState) Edit(doc *Document) string {
	return "Editing draft document"
}

func (s *DraftState) Publish(doc *Document) string {
	doc.SetState(&ModerationState{})
	return "Document sent to moderation"
}

func (s *DraftState) Approve(doc *Document) string {
	return "Cannot approve draft document"
}

func (s *DraftState) GetName() string {
	return "Draft"
}

// ModerationState
type ModerationState struct{}

func (s *ModerationState) Edit(doc *Document) string {
	return "Cannot edit document in moderation"
}

func (s *ModerationState) Publish(doc *Document) string {
	return "Document already in moderation"
}

func (s *ModerationState) Approve(doc *Document) string {
	doc.SetState(&PublishedState{})
	return "Document approved and published"
}

func (s *ModerationState) GetName() string {
	return "Moderation"
}

// PublishedState
type PublishedState struct{}

func (s *PublishedState) Edit(doc *Document) string {
	return "Cannot edit published document"
}

func (s *PublishedState) Publish(doc *Document) string {
	return "Document already published"
}

func (s *PublishedState) Approve(doc *Document) string {
	return "Document already approved"
}

func (s *PublishedState) GetName() string {
	return "Published"
}

// === Example 3: Vending Machine ===

// VendingMachineState interface
type VendingMachineState interface {
	InsertCoin(vm *VendingMachine) string
	SelectProduct(vm *VendingMachine, product string) string
	Dispense(vm *VendingMachine) string
}

// VendingMachine context
type VendingMachine struct {
	state           VendingMachineState
	selectedProduct string
	balance         int
}

func NewVendingMachine() *VendingMachine {
	vm := &VendingMachine{balance: 0}
	vm.state = &IdleState{}
	return vm
}

func (vm *VendingMachine) SetState(state VendingMachineState) {
	vm.state = state
}

func (vm *VendingMachine) InsertCoin() string {
	return vm.state.InsertCoin(vm)
}

func (vm *VendingMachine) SelectProduct(product string) string {
	return vm.state.SelectProduct(vm, product)
}

func (vm *VendingMachine) Dispense() string {
	return vm.state.Dispense(vm)
}

// IdleState
type IdleState struct{}

func (s *IdleState) InsertCoin(vm *VendingMachine) string {
	vm.balance += 1
	vm.SetState(&HasMoneyState{})
	return "Coin inserted"
}

func (s *IdleState) SelectProduct(vm *VendingMachine, product string) string {
	return "Please insert coin first"
}

func (s *IdleState) Dispense(vm *VendingMachine) string {
	return "Please insert coin and select product"
}

// HasMoneyState
type HasMoneyState struct{}

func (s *HasMoneyState) InsertCoin(vm *VendingMachine) string {
	vm.balance += 1
	return "Coin inserted"
}

func (s *HasMoneyState) SelectProduct(vm *VendingMachine, product string) string {
	vm.selectedProduct = product
	vm.SetState(&ProductSelectedState{})
	return fmt.Sprintf("Product '%s' selected", product)
}

func (s *HasMoneyState) Dispense(vm *VendingMachine) string {
	return "Please select a product first"
}

// ProductSelectedState
type ProductSelectedState struct{}

func (s *ProductSelectedState) InsertCoin(vm *VendingMachine) string {
	vm.balance += 1
	return "Coin inserted"
}

func (s *ProductSelectedState) SelectProduct(vm *VendingMachine, product string) string {
	vm.selectedProduct = product
	return fmt.Sprintf("Product changed to '%s'", product)
}

func (s *ProductSelectedState) Dispense(vm *VendingMachine) string {
	result := fmt.Sprintf("Dispensing '%s'", vm.selectedProduct)
	vm.balance = 0
	vm.selectedProduct = ""
	vm.SetState(&IdleState{})
	return result
}

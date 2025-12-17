// Package mediator demonstrates the Mediator pattern
//
// CHARACTERISTICS:
// - Defines object that encapsulates how set of objects interact
// - Promotes loose coupling by keeping objects from referring to each other explicitly
// - Centralizes complex communications
//
// PURPOSE:
// Use Mediator when:
// - Set of objects communicate in complex but well-defined ways
// - Reusing object is difficult due to many dependencies
// - Behavior distributed among several classes should be customizable
//
// BENEFITS:
// - Reduces coupling between colleague objects
// - Centralizes control logic
// - Simplifies object protocols
// - Makes system easier to understand and maintain
//
// Reference: Event bus systems, pub-sub patterns
// Real-world examples: Chat rooms, air traffic control, event dispatchersrs, message brokers
package mediator

import (
	"fmt"
	"log"
	"sync"
)

// === Example 1: Chat Room Mediator ===

// ChatMediator coordinates communication between users
type ChatMediator interface {
	SendMessage(message string, sender *User)
	AddUser(user *User)
}

// ChatRoom is the concrete mediator
type ChatRoom struct {
	users []*User
	mu    sync.RWMutex
}

func NewChatRoom() *ChatRoom {
	return &ChatRoom{
		users: make([]*User, 0),
	}
}

func (c *ChatRoom) AddUser(user *User) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.users = append(c.users, user)
	log.Printf("User %s joined the chat", user.Name)
}

func (c *ChatRoom) SendMessage(message string, sender *User) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	log.Printf("[%s]: %s", sender.Name, message)

	// Broadcast to all users except sender
	for _, user := range c.users {
		if user != sender {
			user.Receive(message, sender.Name)
		}
	}
}

// User is a colleague
type User struct {
	Name     string
	mediator ChatMediator
	messages []string
	mu       sync.Mutex
}

func NewUser(name string, mediator ChatMediator) *User {
	user := &User{
		Name:     name,
		mediator: mediator,
		messages: make([]string, 0),
	}
	mediator.AddUser(user)
	return user
}

func (u *User) Send(message string) {
	u.mediator.SendMessage(message, u)
}

func (u *User) Receive(message string, from string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	formatted := fmt.Sprintf("[From %s]: %s", from, message)
	u.messages = append(u.messages, formatted)
}

func (u *User) GetMessages() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string{}, u.messages...)
}

// === Example 2: Air Traffic Control ===

// ControlTower coordinates aircraft
type ControlTower struct {
	aircraft map[string]*Aircraft
	mu       sync.RWMutex
}

func NewControlTower() *ControlTower {
	return &ControlTower{
		aircraft: make(map[string]*Aircraft),
	}
}

func (c *ControlTower) RegisterAircraft(aircraft *Aircraft) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.aircraft[aircraft.CallSign] = aircraft
	log.Printf("Aircraft %s registered", aircraft.CallSign)
}

func (c *ControlTower) RequestLanding(aircraft *Aircraft) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Check if runway is clear
	for _, other := range c.aircraft {
		if other != aircraft && other.Status == "landing" {
			return fmt.Sprintf("Negative %s, runway occupied. Hold position.", aircraft.CallSign)
		}
	}

	aircraft.Status = "landing"
	return fmt.Sprintf("Cleared to land %s, runway 27R.", aircraft.CallSign)
}

func (c *ControlTower) RequestTakeoff(aircraft *Aircraft) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Check if runway is clear
	for _, other := range c.aircraft {
		if other != aircraft && (other.Status == "takeoff" || other.Status == "landing") {
			return fmt.Sprintf("Negative %s, runway in use. Hold short.", aircraft.CallSign)
		}
	}

	aircraft.Status = "takeoff"
	return fmt.Sprintf("Cleared for takeoff %s, runway 27R.", aircraft.CallSign)
}

// Aircraft is a colleague
type Aircraft struct {
	CallSign string
	Status   string
	tower    *ControlTower
}

func NewAircraft(callSign string, tower *ControlTower) *Aircraft {
	aircraft := &Aircraft{
		CallSign: callSign,
		Status:   "idle",
		tower:    tower,
	}
	tower.RegisterAircraft(aircraft)
	return aircraft
}

func (a *Aircraft) RequestLanding() string {
	return a.tower.RequestLanding(a)
}

func (a *Aircraft) RequestTakeoff() string {
	return a.tower.RequestTakeoff(a)
}

// === Example 3: Event Bus ===

// EventBus is a mediator for publish-subscribe
type EventBus struct {
	subscribers map[string][]EventHandler
	mu          sync.RWMutex
}

type EventHandler func(data any)

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]EventHandler),
	}
}

func (e *EventBus) Subscribe(event string, handler EventHandler) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if _, ok := e.subscribers[event]; !ok {
		e.subscribers[event] = make([]EventHandler, 0)
	}
	e.subscribers[event] = append(e.subscribers[event], handler)
}

func (e *EventBus) Publish(event string, data any) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if handlers, ok := e.subscribers[event]; ok {
		for _, handler := range handlers {
			// Execute handlers in goroutines for async processing
			go handler(data)
		}
	}
}

// Component represents a component that uses the event bus
type Component struct {
	name     string
	eventBus *EventBus
	received []any
	mu       sync.Mutex
}

func NewComponent(name string, eventBus *EventBus) *Component {
	comp := &Component{
		name:     name,
		eventBus: eventBus,
		received: make([]any, 0),
	}

	// Subscribe to events
	eventBus.Subscribe("data_updated", func(data any) {
		comp.OnDataUpdated(data)
	})

	return comp
}

func (c *Component) OnDataUpdated(data any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.received = append(c.received, data)
	log.Printf("%s received data: %v", c.name, data)
}

func (c *Component) PublishUpdate(data any) {
	c.eventBus.Publish("data_updated", data)
}

func (c *Component) GetReceived() []any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]any{}, c.received...)
}

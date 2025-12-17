// Package factorymethod demonstrates the Factory Method pattern
//
// CHARACTERISTICS:
// - Defines an interface for creating objects
// - Lets subclasses/implementations decide which class to instantiate
// - Registration-based pattern in Go (unlike classical OOP inheritance)
//
// PURPOSE:
// Use Factory Method when:
// - You don't know beforehand the exact types of objects to create
// - You want to provide extensibility for adding new types
// - You need a plugin system or driver architecture
//
// BENEFITS:
// - Decouples object creation from usage
// - Easy to add new types without modifying existing code (Open/Closed Principle)
// - Centralizes object creation logic
// - Supports plugin architectures
//
// Reference: database/sql package driver registration mechanism
// Real-world examples: sql.Register(), image.RegisterFormat()
package factorymethod

import (
	"errors"
	"sync"
)

// Transport defines transport interface
type Transport interface {
	Deliver(from, to string) string
}

// Driver registry, reference database/sql implementation
var (
	driversMu sync.RWMutex
	drivers   = make(map[string]func() Transport)
)

// Register registers a transport driver
// Reference: sql.Register() design
func Register(name string, factory func() Transport) {
	driversMu.Lock()
	defer driversMu.Unlock()
	if factory == nil {
		panic("transport: Register factory is nil")
	}
	if _, dup := drivers[name]; dup {
		panic("transport: Register called twice for driver " + name)
	}
	drivers[name] = factory
}

// New creates transport instance by name
// Reference: sql.Open() design
func New(name string) (Transport, error) {
	driversMu.RLock()
	factory, ok := drivers[name]
	driversMu.RUnlock()
	if !ok {
		return nil, errors.New("transport: unknown driver " + name)
	}
	return factory(), nil
}

// Truck implements land transport
type Truck struct{}

func (t *Truck) Deliver(from, to string) string {
	return "Truck: delivering from " + from + " to " + to + " by land"
}

// Ship implements sea transport
type Ship struct{}

func (s *Ship) Deliver(from, to string) string {
	return "Ship: delivering from " + from + " to " + to + " by sea"
}

// Plane implements air transport
type Plane struct{}

func (p *Plane) Deliver(from, to string) string {
	return "Plane: delivering from " + from + " to " + to + " by air"
}

// Register drivers using init() function, this is Go's standard practice
func init() {
	Register("truck", func() Transport { return &Truck{} })
	Register("ship", func() Transport { return &Ship{} })
	Register("plane", func() Transport { return &Plane{} })
}

// Package flyweight demonstrates the Flyweight pattern
//
// CHARACTERISTICS:
// - Shares common data among multiple objects to save memory
// - Separates intrinsic (shared) from extrinsic (unique) state
// - Objects are lightweight and reusable
//
// PURPOSE:
// Use Flyweight when:
// - Application uses large number of objects
// - Storage costs are high due to object quantity
// - Most object state can be made extrinsic
// - Many objects can be replaced by few shared objects
//
// BENEFITS:
// - Reduces memory consumption significantly
// - Improves performance (fewer objects, less GC pressure)
// - Centralizes state management
// - Enables handling more objects in memory
//
// Reference: sync.Pool for object reuse
// Real-world examples: String interning, connection pools, particle systemshared textures), text editors (shared fonts)
package flyweight

import (
	"fmt"
	"sync"
)

// === Example 1: sync.Pool style Flyweight ===

// Connection represents a database connection
type Connection struct {
	ID    int
	Host  string
	InUse bool
}

// ConnectionPool manages shared connections
// This is similar to how sync.Pool works
type ConnectionPool struct {
	pool    []*Connection
	maxSize int
	mu      sync.Mutex
	nextID  int
}

func NewConnectionPool(maxSize int, host string) *ConnectionPool {
	pool := &ConnectionPool{
		maxSize: maxSize,
	}
	// Pre-create connections (intrinsic state)
	for i := 0; i < maxSize; i++ {
		pool.pool = append(pool.pool, &Connection{
			ID:   i,
			Host: host,
		})
		pool.nextID = i + 1
	}
	return pool
}

func (p *ConnectionPool) Acquire() *Connection {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, conn := range p.pool {
		if !conn.InUse {
			conn.InUse = true
			return conn
		}
	}
	return nil // Pool exhausted
}

func (p *ConnectionPool) Release(conn *Connection) {
	p.mu.Lock()
	defer p.mu.Unlock()
	conn.InUse = false
}

func (p *ConnectionPool) Available() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 0
	for _, conn := range p.pool {
		if !conn.InUse {
			count++
		}
	}
	return count
}

// === Example 2: Game Particle System ===

// ParticleType contains intrinsic state (shared)
type ParticleType struct {
	Name    string
	Texture string // Shared texture data
	Color   string // Shared color
}

// Particle contains extrinsic state (unique per instance)
type Particle struct {
	Type   *ParticleType // Flyweight reference
	X, Y   float64       // Unique position
	VX, VY float64       // Unique velocity
}

func (p *Particle) Draw() string {
	return fmt.Sprintf("%s at (%.1f, %.1f)", p.Type.Name, p.X, p.Y)
}

// ParticleFactory manages shared particle types (flyweights)
type ParticleFactory struct {
	types map[string]*ParticleType
	mu    sync.RWMutex
}

func NewParticleFactory() *ParticleFactory {
	return &ParticleFactory{
		types: make(map[string]*ParticleType),
	}
}

// GetType returns a shared particle type (flyweight)
func (f *ParticleFactory) GetType(name, texture, color string) *ParticleType {
	f.mu.Lock()
	defer f.mu.Unlock()

	key := name + "_" + color
	if pt, ok := f.types[key]; ok {
		return pt // Return existing flyweight
	}

	// Create new flyweight
	pt := &ParticleType{
		Name:    name,
		Texture: texture,
		Color:   color,
	}
	f.types[key] = pt
	return pt
}

// GetTypeCount returns the number of unique flyweights
func (f *ParticleFactory) GetTypeCount() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.types)
}

// CreateParticle creates a particle with shared type
func (f *ParticleFactory) CreateParticle(typeName, texture, color string, x, y float64) *Particle {
	pt := f.GetType(typeName, texture, color)
	return &Particle{
		Type: pt,
		X:    x,
		Y:    y,
	}
}

// === Example 3: Text Editor Character Flyweight ===

// CharacterStyle contains intrinsic state
type CharacterStyle struct {
	FontFamily string
	FontSize   int
	Bold       bool
	Italic     bool
}

// Character contains extrinsic state
type Character struct {
	Char     rune
	Style    *CharacterStyle // Flyweight reference
	Position int             // Unique position in document
}

// CharacterFactory manages shared character styles
type CharacterFactory struct {
	styles map[string]*CharacterStyle
	mu     sync.RWMutex
}

func NewCharacterFactory() *CharacterFactory {
	return &CharacterFactory{
		styles: make(map[string]*CharacterStyle),
	}
}

func (f *CharacterFactory) GetStyle(family string, size int, bold, italic bool) *CharacterStyle {
	f.mu.Lock()
	defer f.mu.Unlock()

	key := fmt.Sprintf("%s_%d_%t_%t", family, size, bold, italic)
	if style, ok := f.styles[key]; ok {
		return style
	}

	style := &CharacterStyle{
		FontFamily: family,
		FontSize:   size,
		Bold:       bold,
		Italic:     italic,
	}
	f.styles[key] = style
	return style
}

func (f *CharacterFactory) GetStyleCount() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.styles)
}

// Document uses character flyweights
type Document struct {
	characters []*Character
	factory    *CharacterFactory
}

func NewDocument() *Document {
	return &Document{
		factory: NewCharacterFactory(),
	}
}

func (d *Document) AddCharacter(char rune, family string, size int, bold, italic bool) {
	style := d.factory.GetStyle(family, size, bold, italic)
	d.characters = append(d.characters, &Character{
		Char:     char,
		Style:    style,
		Position: len(d.characters),
	})
}

func (d *Document) GetText() string {
	result := ""
	for _, c := range d.characters {
		result += string(c.Char)
	}
	return result
}

func (d *Document) GetStyleCount() int {
	return d.factory.GetStyleCount()
}

func (d *Document) GetCharacterCount() int {
	return len(d.characters)
}

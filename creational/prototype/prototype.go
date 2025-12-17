// Package prototype demonstrates the Prototype pattern
//
// CHARACTERISTICS:
// - Creates new objects by copying existing ones (cloning)
// - Avoids expensive initialization by copying pre-configured instances
// - Implements Clone() method for duplication
//
// PURPOSE:
// Use Prototype when:
// - Object creation is expensive (database queries, network calls)
// - You need many similar objects with slight variations
// - You want to avoid subclass explosion
// - System should be independent of how objects are created
//
// BENEFITS:
// - Reduces initialization overhead
// - Avoids complex constructors
// - Can clone complex object graphs
// - Runtime flexibility in adding/removing prototypes
// - Hides concrete product classes from client
//
// Reference: proto.Clone() usage in protobuf
// In Go, typically implemented through Clone() methods
package prototype

import (
	"encoding/json"
)

// Cloner prototype interface
type Cloner[T any] interface {
	Clone() T
}

// Document document object
type Document struct {
	Title    string            `json:"title"`
	Content  string            `json:"content"`
	Author   string            `json:"author"`
	Metadata map[string]string `json:"metadata"`
	Tags     []string          `json:"tags"`
}

// Clone deep copy document
// Note: must correctly handle reference types (map, slice)
func (d *Document) Clone() *Document {
	// Approach 1: manual deep copy
	clone := &Document{
		Title:   d.Title,
		Content: d.Content,
		Author:  d.Author,
	}

	// Deep copy map
	if d.Metadata != nil {
		clone.Metadata = make(map[string]string, len(d.Metadata))
		for k, v := range d.Metadata {
			clone.Metadata[k] = v
		}
	}

	// Deep copy slice
	if d.Tags != nil {
		clone.Tags = make([]string, len(d.Tags))
		copy(clone.Tags, d.Tags)
	}

	return clone
}

// Shape shape interface
type Shape interface {
	Clone() Shape
	GetInfo() string
}

// Circle circle
type Circle struct {
	Radius int
	Color  string
}

func (c *Circle) Clone() Shape {
	return &Circle{
		Radius: c.Radius,
		Color:  c.Color,
	}
}

func (c *Circle) GetInfo() string {
	return "Circle with radius " + string(rune(c.Radius+'0')) + " and color " + c.Color
}

// Rectangle rectangle
type Rectangle struct {
	Width  int
	Height int
	Color  string
}

func (r *Rectangle) Clone() Shape {
	return &Rectangle{
		Width:  r.Width,
		Height: r.Height,
		Color:  r.Color,
	}
}

func (r *Rectangle) GetInfo() string {
	return "Rectangle " + string(rune(r.Width+'0')) + "x" + string(rune(r.Height+'0'))
}

// ShapeCache shape prototype cache
// Reference: prototype registry pattern
type ShapeCache struct {
	cache map[string]Shape
}

// NewShapeCache creates shape cache
func NewShapeCache() *ShapeCache {
	return &ShapeCache{
		cache: make(map[string]Shape),
	}
}

// Register registers prototype
func (c *ShapeCache) Register(key string, shape Shape) {
	c.cache[key] = shape
}

// Get retrieves clone of prototype
func (c *ShapeCache) Get(key string) Shape {
	if shape, ok := c.cache[key]; ok {
		return shape.Clone()
	}
	return nil
}

// === Generic deep copy using JSON serialization ===
// This approach is simple but lower performance, suitable for complex objects

// DeepCopy performs deep copy using JSON
func DeepCopy[T any](src T) (T, error) {
	var dst T
	data, err := json.Marshal(src)
	if err != nil {
		return dst, err
	}
	err = json.Unmarshal(data, &dst)
	return dst, err
}

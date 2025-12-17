// Package adapter demonstrates the Adapter pattern
//
// CHARACTERISTICS:
// - Converts interface of a class into another interface clients expect
// - Allows incompatible interfaces to work together
// - Wraps existing class with new interface
//
// PURPOSE:
// Use Adapter when:
// - You want to use an existing class with incompatible interface
// - You need to integrate legacy code with new system
// - You want to create reusable class that cooperates with unrelated classes
//
// BENEFITS:
// - Allows reuse of existing code without modification
// - Promotes single responsibility (adapting is separate concern)
// - Increased flexibility and reusability
// - Can adapt multiple classes with same adapter
//
// Reference: io.Reader/io.Writer adapters in Go standard library
// Real-world examples: bytes.NewReader(), strings.NewReader(), bufio.NewReader()
package adapter

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"strings"
)

// Target interface that the client expects
type DataRenderer interface {
	Render(data any) (string, error)
}

// JSONRenderer - already compatible with our target interface
type JSONRenderer struct {
	Indent bool
}

func (r *JSONRenderer) Render(data any) (string, error) {
	var b []byte
	var err error
	if r.Indent {
		b, err = json.MarshalIndent(data, "", "  ")
	} else {
		b, err = json.Marshal(data)
	}
	return string(b), err
}

// LegacyXMLGenerator - legacy component with incompatible interface
// This simulates a third-party or legacy service we can't modify
type LegacyXMLGenerator struct{}

func (g *LegacyXMLGenerator) GenerateXML(input any) ([]byte, error) {
	return xml.MarshalIndent(input, "", "  ")
}

// XMLAdapter adapts LegacyXMLGenerator to DataRenderer interface
// This is the adapter - it wraps the adaptee and implements the target interface
type XMLAdapter struct {
	generator *LegacyXMLGenerator
}

func NewXMLAdapter(generator *LegacyXMLGenerator) *XMLAdapter {
	return &XMLAdapter{generator: generator}
}

func (a *XMLAdapter) Render(data any) (string, error) {
	b, err := a.generator.GenerateXML(data)
	return string(b), err
}

// === Function Adapter Pattern ===
// In Go, we often use function types as adapters
// Reference: http.HandlerFunc adapts a function to http.Handler interface

// RenderFunc is a function type that implements DataRenderer
type RenderFunc func(data any) (string, error)

func (f RenderFunc) Render(data any) (string, error) {
	return f(data)
}

// === io.Reader Adapter Example ===
// Demonstrates the common Go pattern of adapting different sources to io.Reader

// StringToReader adapts a string to io.Reader
// This is exactly what strings.NewReader does
func StringToReader(s string) io.Reader {
	return strings.NewReader(s)
}

// ReaderFunc adapts a function to io.Reader
type ReaderFunc func(p []byte) (n int, err error)

func (f ReaderFunc) Read(p []byte) (n int, err error) {
	return f(p)
}

// Client code can work with any DataRenderer without knowing the underlying implementation
func RenderData(renderer DataRenderer, data any) (string, error) {
	return renderer.Render(data)
}

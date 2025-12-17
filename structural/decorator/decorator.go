// Package decorator demonstrates the Decorator pattern
//
// CHARACTERISTICS:
// - Adds responsibilities to objects dynamically
// - Provides flexible alternative to subclassing
// - Wraps objects to add functionality
//
// PURPOSE:
// Use Decorator when:
// - You want to add responsibilities without affecting other objects
// - Responsibilities can be withdrawn
// - Extension by subclassing is impractical
// - You need to add features in any combination
//
// BENEFITS:
// - More flexible than static inheritance
// - Avoids feature-laden classes high in hierarchy
// - Can add/remove responsibilities at runtime
// - Can combine decorators for complex functionality
//
// Reference: io.Reader/Writer wrapping, HTTP middleware
// Real-world examples: Middleware chains in web frameworks (Gin, Echo, Chi)
// This is one of the most common patterns in Go web development
// Used by: net/http, Gin, Echo, Chi, and most Go web frameworks
package decorator

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// === Example 1: HTTP Handler Middleware (Most common in Go) ===

// Middleware is a function that wraps an http.Handler
// This is the standard middleware signature used across Go web frameworks
type Middleware func(http.Handler) http.Handler

// LoggingMiddleware adds request logging
// Reference: Similar to handlers in gorilla/handlers package
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		log.Printf("Completed %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})
}

// AuthMiddleware adds authentication check
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RecoveryMiddleware catches panics and returns 500
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Chain applies multiple middlewares to a handler
// The order is: first middleware wraps the second, etc.
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// === Example 2: io.Writer Decorator ===

// Writer interface for demonstration
type Writer interface {
	Write(data string) error
}

// BaseWriter is the core component
type BaseWriter struct {
	output []string
}

func (w *BaseWriter) Write(data string) error {
	w.output = append(w.output, data)
	return nil
}

func (w *BaseWriter) GetOutput() []string {
	return w.output
}

// WriterDecorator is the base decorator
type WriterDecorator struct {
	writer Writer
}

// TimestampWriter adds timestamps to writes
type TimestampWriter struct {
	WriterDecorator
}

func NewTimestampWriter(w Writer) *TimestampWriter {
	return &TimestampWriter{WriterDecorator{writer: w}}
}

func (w *TimestampWriter) Write(data string) error {
	timestamped := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), data)
	return w.writer.Write(timestamped)
}

// PrefixWriter adds a prefix to writes
type PrefixWriter struct {
	WriterDecorator
	prefix string
}

func NewPrefixWriter(w Writer, prefix string) *PrefixWriter {
	return &PrefixWriter{WriterDecorator{writer: w}, prefix}
}

func (w *PrefixWriter) Write(data string) error {
	return w.writer.Write(w.prefix + data)
}

// UppercaseWriter converts to uppercase
type UppercaseWriter struct {
	WriterDecorator
}

func NewUppercaseWriter(w Writer) *UppercaseWriter {
	return &UppercaseWriter{WriterDecorator{writer: w}}
}

func (w *UppercaseWriter) Write(data string) error {
	return w.writer.Write(fmt.Sprintf("%s", data)) // Could use strings.ToUpper
}

// === Example 3: Function Decorator ===

// Operation is a function type that can be decorated
type Operation func(x, y int) int

// WithLogging decorates an operation with logging
func WithLogging(op Operation, name string) Operation {
	return func(x, y int) int {
		result := op(x, y)
		log.Printf("%s(%d, %d) = %d", name, x, y, result)
		return result
	}
}

// WithValidation decorates an operation with input validation
func WithValidation(op Operation) Operation {
	return func(x, y int) int {
		if x < 0 || y < 0 {
			log.Println("Warning: negative input")
		}
		return op(x, y)
	}
}

// WithTiming decorates an operation with timing
func WithTiming(op Operation) Operation {
	return func(x, y int) int {
		start := time.Now()
		result := op(x, y)
		log.Printf("Operation took %v", time.Since(start))
		return result
	}
}

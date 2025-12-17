// Package chain demonstrates the Chain of Responsibility pattern
//
// CHARACTERISTICS:
// - Passes request along chain of handlers
// - Each handler decides to process or pass to next
// - Decouples sender from receiver
//
// PURPOSE:
// Use Chain of Responsibility when:
// - Multiple objects may handle a request, handler unknown beforehand
//   - You want to issue request to one of several objects without specifying receiver
//
// - Set of handlers should be specified dynamically
//
// BENEFITS:
// - Reduces coupling between sender and receiver
// - Adds flexibility in assigning responsibilities
// - Allows adding/removing handlers dynamically
// - Each handler focuses on single responsibility
//
// Reference: HTTP middleware pattern in Go web frameworks
// Real-world examples: Middleware chains (logging, auth, recovery)
package chain

import (
	"fmt"
	"log"
	"net/http"
)

// === Example 1: HTTP Middleware Chain (Most idiomatic in Go) ===

// Handler type follows http.Handler pattern
type Handler func(http.ResponseWriter, *http.Request) bool

// Middleware wraps a handler
type Middleware func(Handler) Handler

// Chain creates a middleware chain
func Chain(h Handler, middlewares ...Middleware) Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// AuthMiddleware checks authentication
func AuthMiddleware(next Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) bool {
		token := r.Header.Get("Authorization")
		if token == "" {
			log.Println("Auth: Unauthorized request")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return false // Stop chain
		}
		log.Println("Auth: Passed")
		return next(w, r) // Continue chain
	}
}

// RateLimitMiddleware checks rate limits
func RateLimitMiddleware(next Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) bool {
		// Simplified rate limit check
		if r.Header.Get("X-Rate-Limit") == "exceeded" {
			log.Println("RateLimit: Exceeded")
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return false
		}
		log.Println("RateLimit: Passed")
		return next(w, r)
	}
}

// LoggingMiddleware logs requests
func LoggingMiddleware(next Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) bool {
		log.Printf("Logging: %s %s", r.Method, r.URL.Path)
		result := next(w, r)
		log.Printf("Logging: Request completed, success=%v", result)
		return result
	}
}

// === Example 2: Traditional Chain Pattern ===

// Request represents a request to be processed
type Request struct {
	Type    string
	Content string
	Handled bool
}

// RequestHandler interface
type RequestHandler interface {
	SetNext(handler RequestHandler) RequestHandler
	Handle(request *Request) string
}

// BaseHandler provides common functionality
type BaseHandler struct {
	next RequestHandler
}

func (h *BaseHandler) SetNext(handler RequestHandler) RequestHandler {
	h.next = handler
	return handler
}

// AuthHandler handles authentication requests
type AuthHandler struct {
	BaseHandler
}

func (h *AuthHandler) Handle(request *Request) string {
	if request.Type == "auth" {
		request.Handled = true
		return "AuthHandler: Handled authentication"
	}
	if h.next != nil {
		return h.next.Handle(request)
	}
	return "No handler found"
}

// ValidationHandler handles validation requests
type ValidationHandler struct {
	BaseHandler
}

func (h *ValidationHandler) Handle(request *Request) string {
	if request.Type == "validation" {
		request.Handled = true
		return "ValidationHandler: Validated data"
	}
	if h.next != nil {
		return h.next.Handle(request)
	}
	return "No handler found"
}

// ProcessingHandler handles processing requests
type ProcessingHandler struct {
	BaseHandler
}

func (h *ProcessingHandler) Handle(request *Request) string {
	if request.Type == "process" {
		request.Handled = true
		return fmt.Sprintf("ProcessingHandler: Processed '%s'", request.Content)
	}
	if h.next != nil {
		return h.next.Handle(request)
	}
	return "No handler found"
}

// DefaultHandler handles everything else
type DefaultHandler struct {
	BaseHandler
}

func (h *DefaultHandler) Handle(request *Request) string {
	request.Handled = true
	return "DefaultHandler: Handled as default"
}

// === Example 3: Support System Chain ===

// SupportTicket represents a support request
type SupportTicket struct {
	Priority int
	Issue    string
	Resolved bool
}

// SupportLevel interface
type SupportLevel interface {
	SetNext(level SupportLevel)
	HandleTicket(ticket *SupportTicket) string
}

// BaseSupportLevel provides common implementation
type BaseSupportLevel struct {
	next SupportLevel
}

func (s *BaseSupportLevel) SetNext(level SupportLevel) {
	s.next = level
}

// Level1Support handles low priority tickets
type Level1Support struct {
	BaseSupportLevel
}

func (s *Level1Support) HandleTicket(ticket *SupportTicket) string {
	if ticket.Priority <= 1 {
		ticket.Resolved = true
		return "Level1: Resolved basic issue"
	}
	if s.next != nil {
		return s.next.HandleTicket(ticket)
	}
	return "Level1: Could not resolve"
}

// Level2Support handles medium priority tickets
type Level2Support struct {
	BaseSupportLevel
}

func (s *Level2Support) HandleTicket(ticket *SupportTicket) string {
	if ticket.Priority <= 2 {
		ticket.Resolved = true
		return "Level2: Resolved intermediate issue"
	}
	if s.next != nil {
		return s.next.HandleTicket(ticket)
	}
	return "Level2: Could not resolve"
}

// Level3Support handles high priority tickets
type Level3Support struct {
	BaseSupportLevel
}

func (s *Level3Support) HandleTicket(ticket *SupportTicket) string {
	ticket.Resolved = true
	return "Level3: Resolved critical issue (escalated)"
}

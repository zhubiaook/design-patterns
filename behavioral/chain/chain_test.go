package chain

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPMiddlewareChain(t *testing.T) {
	// Final handler
	handler := func(w http.ResponseWriter, r *http.Request) bool {
		w.Write([]byte("Success"))
		return true
	}

	// Build chain
	chain := Chain(handler, LoggingMiddleware, AuthMiddleware, RateLimitMiddleware)

	t.Run("authorized request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/users", nil)
		req.Header.Set("Authorization", "Bearer token")
		rec := httptest.NewRecorder()

		result := chain(rec, req)
		if !result {
			t.Error("Expected request to succeed")
		}
		if rec.Code != http.StatusOK {
			t.Errorf("Expected 200, got %d", rec.Code)
		}
	})

	t.Run("unauthorized request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/users", nil)
		rec := httptest.NewRecorder()

		result := chain(rec, req)
		if result {
			t.Error("Expected request to fail")
		}
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401, got %d", rec.Code)
		}
	})

	t.Run("rate limited request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/users", nil)
		req.Header.Set("Authorization", "Bearer token")
		req.Header.Set("X-Rate-Limit", "exceeded")
		rec := httptest.NewRecorder()

		result := chain(rec, req)
		if result {
			t.Error("Expected request to fail")
		}
		if rec.Code != http.StatusTooManyRequests {
			t.Errorf("Expected 429, got %d", rec.Code)
		}
	})
}

func TestTraditionalChain(t *testing.T) {
	// Build chain
	auth := &AuthHandler{}
	validation := &ValidationHandler{}
	processing := &ProcessingHandler{}
	defaultHandler := &DefaultHandler{}

	auth.SetNext(validation).SetNext(processing).SetNext(defaultHandler)

	tests := []struct {
		name     string
		request  *Request
		expected string
	}{
		{
			name:     "auth request",
			request:  &Request{Type: "auth", Content: "login"},
			expected: "AuthHandler: Handled authentication",
		},
		{
			name:     "validation request",
			request:  &Request{Type: "validation", Content: "data"},
			expected: "ValidationHandler: Validated data",
		},
		{
			name:     "processing request",
			request:  &Request{Type: "process", Content: "task"},
			expected: "ProcessingHandler: Processed 'task'",
		},
		{
			name:     "unknown request",
			request:  &Request{Type: "unknown", Content: "something"},
			expected: "DefaultHandler: Handled as default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := auth.Handle(tt.request)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
			if !tt.request.Handled {
				t.Error("Request should be marked as handled")
			}
		})
	}
}

func TestSupportChain(t *testing.T) {
	// Build support chain
	level1 := &Level1Support{}
	level2 := &Level2Support{}
	level3 := &Level3Support{}

	level1.SetNext(level2)
	level2.SetNext(level3)

	tests := []struct {
		name          string
		priority      int
		expectedMsg   string
		shouldResolve bool
	}{
		{
			name:          "low priority",
			priority:      1,
			expectedMsg:   "Level1: Resolved basic issue",
			shouldResolve: true,
		},
		{
			name:          "medium priority",
			priority:      2,
			expectedMsg:   "Level2: Resolved intermediate issue",
			shouldResolve: true,
		},
		{
			name:          "high priority",
			priority:      3,
			expectedMsg:   "Level3: Resolved critical issue (escalated)",
			shouldResolve: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ticket := &SupportTicket{
				Priority: tt.priority,
				Issue:    "Test issue",
			}

			result := level1.HandleTicket(ticket)
			if result != tt.expectedMsg {
				t.Errorf("Expected %q, got %q", tt.expectedMsg, result)
			}
			if ticket.Resolved != tt.shouldResolve {
				t.Errorf("Expected resolved=%v, got %v", tt.shouldResolve, ticket.Resolved)
			}
		})
	}
}

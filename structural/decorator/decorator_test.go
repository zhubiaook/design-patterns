package decorator

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPMiddlewareChain(t *testing.T) {
	// Core handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	// Apply middleware chain
	decorated := Chain(handler, LoggingMiddleware, RecoveryMiddleware)

	// Test request
	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	decorated.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	if rec.Body.String() != "Hello, World!" {
		t.Errorf("Unexpected body: %s", rec.Body.String())
	}
}

func TestAuthMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Protected content"))
	})

	decorated := AuthMiddleware(handler)

	// Without auth header
	req := httptest.NewRequest("GET", "/protected", nil)
	rec := httptest.NewRecorder()
	decorated.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rec.Code)
	}

	// With auth header
	req = httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer token123")
	rec = httptest.NewRecorder()
	decorated.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestWriterDecorators(t *testing.T) {
	base := &BaseWriter{}

	// Stack decorators
	writer := NewPrefixWriter(
		NewTimestampWriter(base),
		"[INFO] ",
	)

	writer.Write("Test message")

	output := base.GetOutput()
	if len(output) != 1 {
		t.Fatalf("Expected 1 output, got %d", len(output))
	}

	// Check that decorators were applied
	if !strings.Contains(output[0], "[INFO]") {
		t.Error("Expected prefix in output")
	}
	if !strings.Contains(output[0], ":") { // Time contains colons
		t.Error("Expected timestamp in output")
	}

	t.Logf("Output: %s", output[0])
}

func TestFunctionDecorators(t *testing.T) {
	add := func(x, y int) int {
		return x + y
	}

	// Decorate the function
	decoratedAdd := WithLogging(WithValidation(add), "add")

	result := decoratedAdd(5, 3)
	if result != 8 {
		t.Errorf("Expected 8, got %d", result)
	}

	// Test with negative input (should log warning)
	result = decoratedAdd(-1, 5)
	if result != 4 {
		t.Errorf("Expected 4, got %d", result)
	}
}

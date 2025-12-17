package builder

import (
	"testing"
	"time"
)

func TestQueryBuilder(t *testing.T) {
	query := NewQueryBuilder().
		Select("id", "name", "email").
		From("users").
		Where("age > 18").
		Where("status = 'active'").
		OrderBy("created_at DESC").
		Limit(10).
		Build()

	expected := "SELECT id, name, email FROM users WHERE age > 18 AND status = 'active' ORDER BY created_at DESC LIMIT 10"
	if query != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, query)
	}
}

func TestQueryBuilderSimple(t *testing.T) {
	query := NewQueryBuilder().
		From("products").
		Build()

	expected := "SELECT * FROM products"
	if query != expected {
		t.Errorf("Expected %q, got %q", expected, query)
	}
}

func TestFunctionalOptions(t *testing.T) {
	// Use default configuration
	server1 := NewServer()
	if server1.Port != 8080 {
		t.Errorf("Expected default port 8080, got %d", server1.Port)
	}

	// Custom configuration
	server2 := NewServer(
		WithHost("0.0.0.0"),
		WithPort(443),
		WithTimeout(10*time.Second, 10*time.Second),
		WithMaxConns(1000),
		WithTLS(),
	)

	if server2.Host != "0.0.0.0" {
		t.Errorf("Expected host 0.0.0.0, got %s", server2.Host)
	}
	if server2.Port != 443 {
		t.Errorf("Expected port 443, got %d", server2.Port)
	}
	if !server2.TLSEnabled {
		t.Error("Expected TLS to be enabled")
	}
}

func TestBuildHTTPRequest(t *testing.T) {
	req, err := BuildHTTPRequest("POST", "https://api.example.com/users", `{"name":"test"}`)
	if err != nil {
		t.Fatalf("Failed to build request: %v", err)
	}

	if req.Method != "POST" {
		t.Errorf("Expected method POST, got %s", req.Method)
	}

	if ct := req.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", ct)
	}
}

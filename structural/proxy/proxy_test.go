package proxy

import (
	"strings"
	"testing"
	"time"
)

func TestVirtualProxy(t *testing.T) {
	// Proxy doesn't load image until first use
	proxy := NewProxyImage("photo.jpg")

	// First display triggers loading
	result := proxy.Display()
	if !strings.Contains(result, "photo.jpg") {
		t.Errorf("Expected photo.jpg in result, got: %s", result)
	}

	// Second display uses already loaded image
	result = proxy.Display()
	if !strings.Contains(result, "photo.jpg") {
		t.Errorf("Expected photo.jpg in result, got: %s", result)
	}
}

func TestProtectionProxy(t *testing.T) {
	// Regular user
	userProxy := NewDocumentProxy("alice", "user")

	// Can read
	content, err := userProxy.Read()
	if err != nil {
		t.Errorf("User should be able to read: %v", err)
	}
	if content == "" {
		t.Error("Expected content")
	}

	// Cannot write
	err = userProxy.Write("new content")
	if err == nil {
		t.Error("User should not be able to write")
	}

	// Admin user
	adminProxy := NewDocumentProxy("bob", "admin")

	// Can write
	err = adminProxy.Write("admin content")
	if err != nil {
		t.Errorf("Admin should be able to write: %v", err)
	}

	// Verify write succeeded
	content, err = adminProxy.Read()
	if err != nil {
		t.Errorf("Failed to read: %v", err)
	}
	if content != "admin content" {
		t.Errorf("Expected 'admin content', got: %s", content)
	}
}

func TestCachingProxy(t *testing.T) {
	realDB := &RealDatabase{}
	cache := NewCachingDatabase(realDB)

	// First query - cache miss
	result1, err := cache.Query("SELECT * FROM users")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	// Second query - cache hit (should be faster)
	start := time.Now()
	result2, err := cache.Query("SELECT * FROM users")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	duration := time.Since(start)

	// Cache hit should be very fast (no 50ms sleep)
	if duration > 10*time.Millisecond {
		t.Errorf("Cache hit took too long: %v", duration)
	}

	// Results should be identical
	if len(result1) != len(result2) {
		t.Error("Cached result differs from original")
	}

	// Different query - new cache miss
	_, err = cache.Query("SELECT * FROM products")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	// Clear cache
	cache.ClearCache()

	// Query after clear - cache miss again
	_, err = cache.Query("SELECT * FROM users")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
}

func TestRemoteProxy(t *testing.T) {
	proxy := NewServiceProxy("https://api.example.com")

	// Execute command through proxy
	result, err := proxy.Execute("GET /users")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if !strings.Contains(result, "api.example.com") {
		t.Errorf("Expected api.example.com in result, got: %s", result)
	}

	// Subsequent calls reuse connection
	result, err = proxy.Execute("GET /products")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result == "" {
		t.Error("Expected non-empty result")
	}
}

func TestProxyPerformanceBenefit(t *testing.T) {
	realDB := &RealDatabase{}
	cache := NewCachingDatabase(realDB)

	query := "SELECT * FROM large_table"

	// Warm up cache
	cache.Query(query)

	// Measure cache performance
	iterations := 10
	start := time.Now()
	for i := 0; i < iterations; i++ {
		cache.Query(query)
	}
	cachedDuration := time.Since(start)

	// The cached version should be much faster
	t.Logf("Cached queries (%d iterations): %v", iterations, cachedDuration)

	// Each cached query should be very fast (no 50ms sleep)
	avgCached := cachedDuration / time.Duration(iterations)
	if avgCached > 5*time.Millisecond {
		t.Errorf("Average cached query too slow: %v", avgCached)
	}
}

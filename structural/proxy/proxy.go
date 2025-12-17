// Package proxy demonstrates the Proxy pattern
//
// CHARACTERISTICS:
// - Provides surrogate or placeholder for another object
// - Controls access to the original object
// - Can add additional functionality
//
// PURPOSE:
// Use Proxy when:
// - You need lazy initialization (virtual proxy)
// - You need access control (protection proxy)
// - You need caching (caching proxy)
// - You need remote object access (remote proxy)
//
// BENEFITS:
// - Controls object access without changing the object
// - Can perform lazy initialization
// - Can implement caching and logging
// - Provides local representation of remote objects
//
// Reference: httputil.ReverseProxy
// Real-world examples: Lazy loading, access control, caching layersual proxies
package proxy

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// === Example 1: Virtual Proxy (Lazy Loading) ===

// Image interface
type Image interface {
	Display() string
}

// RealImage loads and displays image (expensive operation)
type RealImage struct {
	filename string
	data     []byte
}

func NewRealImage(filename string) *RealImage {
	img := &RealImage{filename: filename}
	img.loadFromDisk()
	return img
}

func (i *RealImage) loadFromDisk() {
	// Simulate expensive loading operation
	log.Printf("Loading image from disk: %s", i.filename)
	time.Sleep(100 * time.Millisecond)
	i.data = []byte("image data")
}

func (i *RealImage) Display() string {
	return fmt.Sprintf("Displaying %s", i.filename)
}

// ProxyImage controls access to RealImage with lazy loading
type ProxyImage struct {
	filename  string
	realImage *RealImage
	mu        sync.Mutex
}

func NewProxyImage(filename string) *ProxyImage {
	return &ProxyImage{filename: filename}
}

func (p *ProxyImage) Display() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Lazy initialization - only load when needed
	if p.realImage == nil {
		p.realImage = NewRealImage(p.filename)
	}
	return p.realImage.Display()
}

// === Example 2: Protection Proxy (Access Control) ===

// Document interface
type Document interface {
	Read() (string, error)
	Write(content string) error
}

// SecureDocument is the real document
type SecureDocument struct {
	content string
}

func (d *SecureDocument) Read() (string, error) {
	return d.content, nil
}

func (d *SecureDocument) Write(content string) error {
	d.content = content
	return nil
}

// DocumentProxy adds access control
type DocumentProxy struct {
	doc      *SecureDocument
	user     string
	userRole string
}

func NewDocumentProxy(user, role string) *DocumentProxy {
	return &DocumentProxy{
		doc:      &SecureDocument{content: "Secret content"},
		user:     user,
		userRole: role,
	}
}

func (p *DocumentProxy) Read() (string, error) {
	// All authenticated users can read
	log.Printf("User %s (%s) reading document", p.user, p.userRole)
	return p.doc.Read()
}

func (p *DocumentProxy) Write(content string) error {
	// Only admins can write
	if p.userRole != "admin" {
		return fmt.Errorf("access denied: %s does not have write permission", p.user)
	}
	log.Printf("User %s (%s) writing document", p.user, p.userRole)
	return p.doc.Write(content)
}

// === Example 3: Caching Proxy ===

// Database interface
type Database interface {
	Query(sql string) ([]map[string]any, error)
}

// RealDatabase executes actual queries
type RealDatabase struct {
	queryCount int
}

func (db *RealDatabase) Query(sql string) ([]map[string]any, error) {
	db.queryCount++
	log.Printf("Executing query: %s (count: %d)", sql, db.queryCount)

	// Simulate database query
	time.Sleep(50 * time.Millisecond)

	return []map[string]any{
		{"id": 1, "name": "Result"},
	}, nil
}

// CachingDatabase caches query results
type CachingDatabase struct {
	db     *RealDatabase
	cache  map[string][]map[string]any
	mu     sync.RWMutex
	ttl    time.Duration
	expiry map[string]time.Time
}

func NewCachingDatabase(db *RealDatabase) *CachingDatabase {
	return &CachingDatabase{
		db:     db,
		cache:  make(map[string][]map[string]any),
		ttl:    5 * time.Minute,
		expiry: make(map[string]time.Time),
	}
}

func (c *CachingDatabase) Query(sql string) ([]map[string]any, error) {
	c.mu.RLock()
	if result, ok := c.cache[sql]; ok {
		if time.Now().Before(c.expiry[sql]) {
			c.mu.RUnlock()
			log.Printf("Cache hit for: %s", sql)
			return result, nil
		}
	}
	c.mu.RUnlock()

	// Cache miss - query real database
	log.Printf("Cache miss for: %s", sql)
	result, err := c.db.Query(sql)
	if err != nil {
		return nil, err
	}

	// Store in cache
	c.mu.Lock()
	c.cache[sql] = result
	c.expiry[sql] = time.Now().Add(c.ttl)
	c.mu.Unlock()

	return result, nil
}

func (c *CachingDatabase) ClearCache() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string][]map[string]any)
	c.expiry = make(map[string]time.Time)
	log.Println("Cache cleared")
}

// === Example 4: Remote Proxy (Network Service) ===

// Service interface
type Service interface {
	Execute(command string) (string, error)
}

// RemoteService simulates a network service
type RemoteService struct {
	url string
}

func (s *RemoteService) Execute(command string) (string, error) {
	// Simulate network call
	log.Printf("Executing on remote server %s: %s", s.url, command)
	time.Sleep(200 * time.Millisecond)
	return fmt.Sprintf("Result from %s", s.url), nil
}

// ServiceProxy handles connection and retry logic
type ServiceProxy struct {
	service    *RemoteService
	maxRetries int
	connected  bool
	mu         sync.Mutex
}

func NewServiceProxy(url string) *ServiceProxy {
	return &ServiceProxy{
		service:    &RemoteService{url: url},
		maxRetries: 3,
	}
}

func (p *ServiceProxy) connect() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.connected {
		log.Println("Connecting to remote service...")
		time.Sleep(100 * time.Millisecond)
		p.connected = true
	}
	return nil
}

func (p *ServiceProxy) Execute(command string) (string, error) {
	if err := p.connect(); err != nil {
		return "", err
	}

	var lastErr error
	for i := 0; i < p.maxRetries; i++ {
		result, err := p.service.Execute(command)
		if err == nil {
			return result, nil
		}
		lastErr = err
		log.Printf("Retry %d/%d", i+1, p.maxRetries)
	}

	return "", fmt.Errorf("failed after %d retries: %w", p.maxRetries, lastErr)
}

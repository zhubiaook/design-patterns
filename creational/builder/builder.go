// Package builder demonstrates the Builder pattern
//
// CHARACTERISTICS:
// - Separates complex object construction from its representation
// - Allows step-by-step object construction
// - Can produce different representations with same construction process
//
// PURPOSE:
// Use Builder when:
// - Object has many optional parameters (avoids telescoping constructors)
// - Construction process has multiple steps
// - You want to create different representations of same object
// - Need readable, self-documenting object creation
//
// BENEFITS:
// - Avoids constructor with too many parameters
// - Supports method chaining for fluent API
// - Functional Options pattern is idiomatic in Go
// - Makes code more readable and maintainable
// - Can create immutable objects
//
// Reference: strings.Builder, http.Request construction
// Go commonly uses Functional Options pattern (see gRPC, zap logger)
package builder

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// === Approach 1: Method Chaining Builder (similar to strings.Builder) ===

// QueryBuilder SQL query builder
type QueryBuilder struct {
	table      string
	columns    []string
	conditions []string
	orderBy    string
	limit      int
}

// NewQueryBuilder creates a query builder
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		columns: []string{"*"},
		limit:   -1,
	}
}

// Select sets query columns
func (b *QueryBuilder) Select(columns ...string) *QueryBuilder {
	b.columns = columns
	return b
}

// From sets table name
func (b *QueryBuilder) From(table string) *QueryBuilder {
	b.table = table
	return b
}

// Where adds condition
func (b *QueryBuilder) Where(condition string) *QueryBuilder {
	b.conditions = append(b.conditions, condition)
	return b
}

// OrderBy sets ordering
func (b *QueryBuilder) OrderBy(order string) *QueryBuilder {
	b.orderBy = order
	return b
}

// Limit sets limit
func (b *QueryBuilder) Limit(n int) *QueryBuilder {
	b.limit = n
	return b
}

// Build constructs SQL statement
func (b *QueryBuilder) Build() string {
	var sb strings.Builder

	sb.WriteString("SELECT ")
	sb.WriteString(strings.Join(b.columns, ", "))
	sb.WriteString(" FROM ")
	sb.WriteString(b.table)

	if len(b.conditions) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(b.conditions, " AND "))
	}

	if b.orderBy != "" {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(b.orderBy)
	}

	if b.limit > 0 {
		sb.WriteString(" LIMIT ")
		sb.WriteString(strconv.Itoa(b.limit))
	}

	return sb.String()
}

// === Approach 2: Functional Options (Go idiomatic pattern) ===
// Reference: gRPC's grpc.Dial(target, opts...)
// Reference: zap logger's zap.New(core, options...)

// ServerConfig server configuration
type ServerConfig struct {
	Host         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	MaxConns     int
	TLSEnabled   bool
}

// ServerOption server configuration option
type ServerOption func(*ServerConfig)

// WithHost sets host
func WithHost(host string) ServerOption {
	return func(c *ServerConfig) {
		c.Host = host
	}
}

// WithPort sets port
func WithPort(port int) ServerOption {
	return func(c *ServerConfig) {
		c.Port = port
	}
}

// WithTimeout sets timeout
func WithTimeout(read, write time.Duration) ServerOption {
	return func(c *ServerConfig) {
		c.ReadTimeout = read
		c.WriteTimeout = write
	}
}

// WithMaxConns sets max connections
func WithMaxConns(n int) ServerOption {
	return func(c *ServerConfig) {
		c.MaxConns = n
	}
}

// WithTLS enables TLS
func WithTLS() ServerOption {
	return func(c *ServerConfig) {
		c.TLSEnabled = true
	}
}

// NewServer creates server configuration using Functional Options
func NewServer(opts ...ServerOption) *ServerConfig {
	// Default configuration
	config := &ServerConfig{
		Host:         "localhost",
		Port:         8080,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		MaxConns:     100,
		TLSEnabled:   false,
	}

	// Apply options
	for _, opt := range opts {
		opt(config)
	}

	return config
}

// === Approach 3: Standard Library Builder Pattern ===

// BuildHTTPRequest demonstrates building HTTP request using standard library
func BuildHTTPRequest(method, url string, body string) (*http.Request, error) {
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		return nil, err
	}

	// Chain set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "GoDesignPatterns/1.0")

	return req, nil
}

// Package singleton demonstrates the Singleton pattern
//
// CHARACTERISTICS:
// - Ensures a class has only one instance throughout the application
// - Provides global access point to that instance
// - Lazy initialization (created only when first needed)
//
// PURPOSE:
// Use Singleton when you need exactly one instance of a class. Common scenarios:
// - Database connections, connection pools
// - Configuration managers, loggers
// - Caches, thread pools
// - Hardware interface access (printer spoolers, file systems)
//
// BENEFITS:
// - Controlled access to sole instance
// - Reduced memory footprint (only one instance exists)
// - Thread-safe initialization when using sync.Once
// - Global access point without using global variables
//
// Reference: sync.Once pattern widely used in Go standard library
// Real-world examples: http.DefaultClient, http.DefaultServeMux
package singleton

import "sync"

// Database represents a database connection singleton
// In real projects, this might be *sql.DB or a connection pool
type Database struct {
	connected bool
}

var (
	instance *Database
	once     sync.Once
)

// GetInstance returns the database singleton instance
// Uses sync.Once to ensure thread-safe lazy initialization
// This is the standard way to implement Singleton in Go
func GetInstance() *Database {
	once.Do(func() {
		instance = &Database{connected: true}
	})
	return instance
}

// IsConnected checks if the database is connected
func (db *Database) IsConnected() bool {
	return db.connected
}

// Alternative pattern: eager initialization using init() function
// var defaultDB = &Database{connected: true}
// func GetDefaultDB() *Database { return defaultDB }

// Package bridge demonstrates the Bridge pattern
//
// CHARACTERISTICS:
// - Separates abstraction from its implementation
// - Both can vary independently
// - Uses composition over inheritance
//
// PURPOSE:
// Use Bridge when:
// - You want to avoid permanent binding between abstraction and implementation
// - Both abstractions and implementations should be extensible by subclassing
// - Changes in implementation shouldn't affect clients
// - You want to share implementation among multiple objects
//
// BENEFITS:
// - Decouples interface from implementation
// - Improved extensibility (extend abstraction and implementation independently)
// - Hides implementation details from clients
// - Allows switching implementations at runtime
//
// Reference: database/sql separates DB abstraction from driver implementation
// The abstraction (sql.DB) and implementation (driver.Driver) vary independently
package bridge

import (
	"fmt"
)

// === Implementation hierarchy ===

// MessageSender is the implementation interface (like driver.Driver in database/sql)
type MessageSender interface {
	Send(message string) error
	GetName() string
}

// EmailSender sends messages via email
type EmailSender struct {
	SMTPServer string
}

func (e *EmailSender) Send(message string) error {
	fmt.Printf("[Email via %s]: %s\n", e.SMTPServer, message)
	return nil
}

func (e *EmailSender) GetName() string {
	return "Email"
}

// SMSSender sends messages via SMS
type SMSSender struct {
	Gateway string
}

func (s *SMSSender) Send(message string) error {
	fmt.Printf("[SMS via %s]: %s\n", s.Gateway, message)
	return nil
}

func (s *SMSSender) GetName() string {
	return "SMS"
}

// SlackSender sends messages via Slack
type SlackSender struct {
	WebhookURL string
}

func (s *SlackSender) Send(message string) error {
	fmt.Printf("[Slack webhook]: %s\n", message)
	return nil
}

func (s *SlackSender) GetName() string {
	return "Slack"
}

// === Abstraction hierarchy ===

// Notification is the abstraction (like sql.DB)
// It holds a reference to the implementation (MessageSender)
type Notification struct {
	sender MessageSender
}

func NewNotification(sender MessageSender) *Notification {
	return &Notification{sender: sender}
}

func (n *Notification) Notify(message string) error {
	return n.sender.Send(message)
}

func (n *Notification) GetSenderName() string {
	return n.sender.GetName()
}

// UrgentNotification is a refined abstraction
// It extends the base abstraction with additional behavior
type UrgentNotification struct {
	*Notification
}

func NewUrgentNotification(sender MessageSender) *UrgentNotification {
	return &UrgentNotification{
		Notification: NewNotification(sender),
	}
}

func (u *UrgentNotification) Notify(message string) error {
	urgentMessage := "[URGENT] " + message
	// Send multiple times for urgent messages
	if err := u.sender.Send(urgentMessage); err != nil {
		return err
	}
	return u.sender.Send(urgentMessage + " (reminder)")
}

// ScheduledNotification is another refined abstraction
type ScheduledNotification struct {
	*Notification
	Schedule string
}

func NewScheduledNotification(sender MessageSender, schedule string) *ScheduledNotification {
	return &ScheduledNotification{
		Notification: NewNotification(sender),
		Schedule:     schedule,
	}
}

func (s *ScheduledNotification) Notify(message string) error {
	scheduledMessage := fmt.Sprintf("[Scheduled for %s] %s", s.Schedule, message)
	return s.sender.Send(scheduledMessage)
}

// === Database driver style bridge ===
// This more closely mirrors the database/sql package design

// DBDriver represents a database driver implementation
type DBDriver interface {
	Connect(dsn string) error
	Query(query string) ([]map[string]any, error)
	Execute(query string) (int64, error)
	Close() error
}

// Database is the abstraction over database drivers
type Database struct {
	driver DBDriver
	dsn    string
}

func Open(driver DBDriver, dsn string) (*Database, error) {
	if err := driver.Connect(dsn); err != nil {
		return nil, err
	}
	return &Database{driver: driver, dsn: dsn}, nil
}

func (db *Database) Query(query string) ([]map[string]any, error) {
	return db.driver.Query(query)
}

func (db *Database) Execute(query string) (int64, error) {
	return db.driver.Execute(query)
}

func (db *Database) Close() error {
	return db.driver.Close()
}

// MockDriver is a mock implementation for testing
type MockDriver struct {
	connected bool
}

func (m *MockDriver) Connect(dsn string) error {
	m.connected = true
	return nil
}

func (m *MockDriver) Query(query string) ([]map[string]any, error) {
	return []map[string]any{{"id": 1, "name": "test"}}, nil
}

func (m *MockDriver) Execute(query string) (int64, error) {
	return 1, nil
}

func (m *MockDriver) Close() error {
	m.connected = false
	return nil
}

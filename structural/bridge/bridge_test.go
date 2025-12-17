package bridge

import "testing"

func TestNotificationWithDifferentSenders(t *testing.T) {
	senders := []MessageSender{
		&EmailSender{SMTPServer: "smtp.example.com"},
		&SMSSender{Gateway: "twilio"},
		&SlackSender{WebhookURL: "https://hooks.slack.com/..."},
	}

	for _, sender := range senders {
		notification := NewNotification(sender)
		err := notification.Notify("Hello, World!")
		if err != nil {
			t.Errorf("Notification via %s failed: %v", sender.GetName(), err)
		}
	}
}

func TestUrgentNotification(t *testing.T) {
	sender := &EmailSender{SMTPServer: "smtp.example.com"}
	urgent := NewUrgentNotification(sender)

	err := urgent.Notify("System is down!")
	if err != nil {
		t.Errorf("Urgent notification failed: %v", err)
	}
}

func TestScheduledNotification(t *testing.T) {
	sender := &SlackSender{WebhookURL: "https://hooks.slack.com/..."}
	scheduled := NewScheduledNotification(sender, "2024-01-01 09:00")

	err := scheduled.Notify("Happy New Year!")
	if err != nil {
		t.Errorf("Scheduled notification failed: %v", err)
	}
}

func TestDatabaseBridge(t *testing.T) {
	driver := &MockDriver{}
	db, err := Open(driver, "mock://localhost/test")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	results, err := db.Query("SELECT * FROM users")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected results from query")
	}

	affected, err := db.Execute("UPDATE users SET active = true")
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if affected != 1 {
		t.Errorf("Expected 1 affected row, got %d", affected)
	}
}

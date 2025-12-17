package observer

import (
	"fmt"
	"testing"
	"time"
)

func TestEventPublisher(t *testing.T) {
	publisher := NewEventPublisher()

	// Subscribe
	sub1 := publisher.Subscribe()
	sub2 := publisher.Subscribe()

	// Publish event
	go publisher.Publish(Event{Type: "test", Data: "hello"})

	// Receive on both subscribers
	select {
	case event := <-sub1:
		if event.Type != "test" {
			t.Errorf("Expected 'test', got %q", event.Type)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for event on sub1")
	}

	select {
	case event := <-sub2:
		if event.Data != "hello" {
			t.Errorf("Expected 'hello', got %v", event.Data)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for event on sub2")
	}
}

func TestWeatherStation(t *testing.T) {
	station := NewWeatherStation()

	display1 := NewCurrentConditionsDisplay("display1")
	display2 := NewCurrentConditionsDisplay("display2")
	stats := NewStatisticsDisplay("stats")

	station.Attach(display1)
	station.Attach(display2)
	station.Attach(stats)

	// Update measurements
	station.SetMeasurements(25.5, 65.0, 1013.0)

	// Check display1
	if display1.temperature != 25.5 {
		t.Errorf("Expected temp 25.5, got %.1f", display1.temperature)
	}

	// Update again
	station.SetMeasurements(26.0, 70.0, 1014.0)

	// Check stats average
	avg := stats.GetAverage()
	if avg != 25.75 {
		t.Errorf("Expected average 25.75, got %.2f", avg)
	}

	// Detach display2
	station.Detach(display2)

	// Update measurements
	station.SetMeasurements(24.0, 60.0, 1012.0)

	// display1 should be updated
	if display1.temperature != 24.0 {
		t.Errorf("Expected temp 24.0, got %.1f", display1.temperature)
	}

	// display2 should not be updated (still at 26.0)
	if display2.temperature != 26.0 {
		t.Errorf("Expected display2 temp to remain 26.0, got %.1f", display2.temperature)
	}
}

func TestStockObserver(t *testing.T) {
	stock := NewStock("AAPL", 150.0)

	trader1 := NewTrader("Alice")
	trader2 := NewTrader("Bob")

	stock.AddObserver(trader1)
	stock.AddObserver(trader2)

	// Price increase
	stock.SetPrice(155.0)

	trader1Notifs := trader1.GetNotifications()
	if len(trader1Notifs) != 1 {
		t.Errorf("Expected 1 notification, got %d", len(trader1Notifs))
	}

	trader2Notifs := trader2.GetNotifications()
	if len(trader2Notifs) != 1 {
		t.Errorf("Expected 1 notification, got %d", len(trader2Notifs))
	}

	// Price decrease
	stock.SetPrice(145.0)

	trader1Notifs = trader1.GetNotifications()
	if len(trader1Notifs) != 2 {
		t.Errorf("Expected 2 notifications, got %d", len(trader1Notifs))
	}

	// Verify current price
	if stock.GetPrice() != 145.0 {
		t.Errorf("Expected price 145.0, got %.1f", stock.GetPrice())
	}
}

func TestObserverConcurrency(t *testing.T) {
	station := NewWeatherStation()

	// Add many observers
	for i := 0; i < 100; i++ {
		display := NewCurrentConditionsDisplay(fmt.Sprintf("display%d", i))
		station.Attach(display)
	}

	// Concurrent updates
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(temp float64) {
			station.SetMeasurements(temp, 50.0, 1000.0)
			done <- true
		}(float64(20 + i))
	}

	// Wait for all updates
	for i := 0; i < 10; i++ {
		<-done
	}
}

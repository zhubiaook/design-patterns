package mediator

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestChatRoomMediator(t *testing.T) {
	chatRoom := NewChatRoom()

	alice := NewUser("Alice", chatRoom)
	bob := NewUser("Bob", chatRoom)
	charlie := NewUser("Charlie", chatRoom)

	// Alice sends message
	alice.Send("Hello everyone!")

	// Small delay for message processing
	time.Sleep(10 * time.Millisecond)

	// Bob and Charlie should receive the message
	bobMsgs := bob.GetMessages()
	if len(bobMsgs) != 1 {
		t.Errorf("Expected Bob to have 1 message, got %d", len(bobMsgs))
	}

	charlieMsgs := charlie.GetMessages()
	if len(charlieMsgs) != 1 {
		t.Errorf("Expected Charlie to have 1 message, got %d", len(charlieMsgs))
	}

	// Alice should not receive her own message
	aliceMsgs := alice.GetMessages()
	if len(aliceMsgs) != 0 {
		t.Errorf("Expected Alice to have 0 messages, got %d", len(aliceMsgs))
	}

	// Bob replies
	bob.Send("Hi Alice!")
	time.Sleep(10 * time.Millisecond)

	// Alice and Charlie should receive Bob's message
	aliceMsgs = alice.GetMessages()
	if len(aliceMsgs) != 1 {
		t.Errorf("Expected Alice to have 1 message, got %d", len(aliceMsgs))
	}
}

func TestAirTrafficControl(t *testing.T) {
	tower := NewControlTower()

	flight1 := NewAircraft("UA123", tower)
	flight2 := NewAircraft("AA456", tower)

	// First aircraft requests landing
	response1 := flight1.RequestLanding()
	if !strings.Contains(response1, "Cleared to land") {
		t.Errorf("Expected clearance, got: %s", response1)
	}

	// Second aircraft tries to land (should be denied)
	response2 := flight2.RequestLanding()
	if !strings.Contains(response2, "runway occupied") {
		t.Errorf("Expected denial, got: %s", response2)
	}

	// Reset status
	flight1.Status = "idle"

	// Now flight2 can take off
	response3 := flight2.RequestTakeoff()
	if !strings.Contains(response3, "Cleared for takeoff") {
		t.Errorf("Expected clearance, got: %s", response3)
	}
}

func TestEventBus(t *testing.T) {
	eventBus := NewEventBus()

	comp1 := NewComponent("Component1", eventBus)
	comp2 := NewComponent("Component2", eventBus)
	comp3 := NewComponent("Component3", eventBus)

	// Component1 publishes data
	comp1.PublishUpdate("test data")

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	// All other components should receive the data
	comp2Received := comp2.GetReceived()
	if len(comp2Received) != 1 {
		t.Errorf("Expected Component2 to receive 1 update, got %d", len(comp2Received))
	}

	comp3Received := comp3.GetReceived()
	if len(comp3Received) != 1 {
		t.Errorf("Expected Component3 to receive 1 update, got %d", len(comp3Received))
	}

	// Component1 also subscribes, so it receives its own publish
	comp1Received := comp1.GetReceived()
	if len(comp1Received) != 1 {
		t.Errorf("Expected Component1 to receive 1 update, got %d", len(comp1Received))
	}
}

func TestEventBusMultipleSubscribers(t *testing.T) {
	eventBus := NewEventBus()

	received := make([]string, 0)
	var mu sync.Mutex

	// Multiple handlers for same event
	eventBus.Subscribe("test_event", func(data any) {
		mu.Lock()
		defer mu.Unlock()
		received = append(received, "handler1")
	})

	eventBus.Subscribe("test_event", func(data any) {
		mu.Lock()
		defer mu.Unlock()
		received = append(received, "handler2")
	})

	eventBus.Publish("test_event", "data")

	// Wait for async processing
	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	count := len(received)
	mu.Unlock()

	if count != 2 {
		t.Errorf("Expected 2 handlers to be called, got %d", count)
	}
}

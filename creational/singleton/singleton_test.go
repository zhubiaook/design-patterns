package singleton

import (
	"sync"
	"testing"
)

func TestGetInstance(t *testing.T) {
	// Get instance twice, verify it's the same object
	db1 := GetInstance()
	db2 := GetInstance()

	if db1 != db2 {
		t.Error("Expected same instance, got different instances")
	}

	if !db1.IsConnected() {
		t.Error("Expected database to be connected")
	}
}

func TestConcurrentAccess(t *testing.T) {
	// Reset singleton for concurrent testing
	instance = nil
	once = sync.Once{}

	var wg sync.WaitGroup
	instances := make([]*Database, 100)

	// Concurrent instance acquisition
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			instances[index] = GetInstance()
		}(i)
	}

	wg.Wait()

	// Verify all instances are the same
	first := instances[0]
	for i, inst := range instances {
		if inst != first {
			t.Errorf("Instance %d differs from first instance", i)
		}
	}
}

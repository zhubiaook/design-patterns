package flyweight

import (
	"sync"
	"testing"
)

func TestConnectionPool(t *testing.T) {
	pool := NewConnectionPool(3, "localhost:5432")

	if pool.Available() != 3 {
		t.Errorf("Expected 3 available, got %d", pool.Available())
	}

	conn1 := pool.Acquire()
	conn2 := pool.Acquire()

	if pool.Available() != 1 {
		t.Errorf("Expected 1 available, got %d", pool.Available())
	}

	pool.Release(conn1)
	if pool.Available() != 2 {
		t.Errorf("Expected 2 available, got %d", pool.Available())
	}

	pool.Acquire()
	pool.Acquire()
	if pool.Acquire() != nil {
		t.Error("Expected nil when pool exhausted")
	}

	pool.Release(conn2)
	if pool.Acquire() == nil {
		t.Error("Should be able to acquire after release")
	}
}

func TestConnectionPoolConcurrent(t *testing.T) {
	pool := NewConnectionPool(10, "localhost:5432")

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn := pool.Acquire()
			if conn != nil {
				pool.Release(conn)
			}
		}()
	}
	wg.Wait()

	if pool.Available() != 10 {
		t.Errorf("Expected all connections available, got %d", pool.Available())
	}
}

func TestParticleFlyweight(t *testing.T) {
	factory := NewParticleFactory()

	for i := 0; i < 500; i++ {
		factory.CreateParticle("fire", "fire.png", "red", float64(i), 0)
	}
	for i := 0; i < 300; i++ {
		factory.CreateParticle("smoke", "smoke.png", "gray", float64(i), 0)
	}
	for i := 0; i < 200; i++ {
		factory.CreateParticle("fire", "fire.png", "orange", float64(i), 0)
	}

	if factory.GetTypeCount() != 3 {
		t.Errorf("Expected 3 flyweights, got %d", factory.GetTypeCount())
	}
}

func TestDocumentCharacterFlyweight(t *testing.T) {
	doc := NewDocument()

	text := "Hello World"
	for i, char := range text {
		if i < 5 {
			doc.AddCharacter(char, "Arial", 12, true, false)
		} else {
			doc.AddCharacter(char, "Arial", 12, false, false)
		}
	}

	if doc.GetStyleCount() != 2 {
		t.Errorf("Expected 2 styles, got %d", doc.GetStyleCount())
	}

	if doc.GetText() != text {
		t.Errorf("Expected %q, got %q", text, doc.GetText())
	}
}

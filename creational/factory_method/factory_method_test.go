package factorymethod

import "testing"

func TestFactoryMethod(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		to       string
		contains string
	}{
		{"truck", "Beijing", "Shanghai", "by land"},
		{"ship", "Shanghai", "Tokyo", "by sea"},
		{"plane", "Beijing", "New York", "by air"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport, err := New(tt.name)
			if err != nil {
				t.Fatalf("Failed to create transport: %v", err)
			}

			result := transport.Deliver(tt.from, tt.to)
			if result == "" {
				t.Error("Expected non-empty delivery message")
			}
			t.Logf("Result: %s", result)
		})
	}
}

func TestUnknownDriver(t *testing.T) {
	_, err := New("unknown")
	if err == nil {
		t.Error("Expected error for unknown driver")
	}
}

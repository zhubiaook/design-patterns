package prototype

import "testing"

func TestDocumentClone(t *testing.T) {
	original := &Document{
		Title:   "Design Patterns",
		Content: "GoF patterns in Go",
		Author:  "Developer",
		Metadata: map[string]string{
			"version": "1.0",
			"lang":    "go",
		},
		Tags: []string{"pattern", "go", "design"},
	}

	clone := original.Clone()

	// Verify values are equal
	if clone.Title != original.Title {
		t.Error("Title should be equal")
	}

	// Verify they are different objects
	if clone == original {
		t.Error("Clone should be a different object")
	}

	// Verify deep copy - modifying clone should not affect original
	clone.Metadata["version"] = "2.0"
	if original.Metadata["version"] == "2.0" {
		t.Error("Modifying clone should not affect original (deep copy failed)")
	}

	clone.Tags[0] = "modified"
	if original.Tags[0] == "modified" {
		t.Error("Modifying clone tags should not affect original")
	}
}

func TestShapeCache(t *testing.T) {
	cache := NewShapeCache()

	// Register prototypes
	cache.Register("red-circle", &Circle{Radius: 5, Color: "red"})
	cache.Register("blue-rect", &Rectangle{Width: 10, Height: 20, Color: "blue"})

	// Get clones
	circle1 := cache.Get("red-circle").(*Circle)
	circle2 := cache.Get("red-circle").(*Circle)

	// Verify they are different objects
	if circle1 == circle2 {
		t.Error("Should get different clones")
	}

	// Verify values are equal
	if circle1.Color != circle2.Color {
		t.Error("Clones should have same values")
	}

	// Verify unknown key returns nil
	if cache.Get("unknown") != nil {
		t.Error("Unknown key should return nil")
	}
}

func TestDeepCopy(t *testing.T) {
	original := Document{
		Title:    "Test",
		Metadata: map[string]string{"key": "value"},
	}

	clone, err := DeepCopy(original)
	if err != nil {
		t.Fatalf("DeepCopy failed: %v", err)
	}

	// Modifying clone should not affect original object
	clone.Metadata["key"] = "modified"
	if original.Metadata["key"] == "modified" {
		t.Error("DeepCopy should create independent copy")
	}
}

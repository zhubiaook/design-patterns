package adapter

import (
	"strings"
	"testing"
)

type TestData struct {
	Name  string `json:"name" xml:"name"`
	Value int    `json:"value" xml:"value"`
}

func TestJSONRenderer(t *testing.T) {
	renderer := &JSONRenderer{Indent: false}
	data := TestData{Name: "test", Value: 42}

	result, err := renderer.Render(data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result, `"name":"test"`) {
		t.Errorf("Expected JSON output, got: %s", result)
	}
}

func TestXMLAdapter(t *testing.T) {
	// Legacy component
	legacy := &LegacyXMLGenerator{}

	// Adapt it to our interface
	adapter := NewXMLAdapter(legacy)

	data := TestData{Name: "test", Value: 42}

	// Use through the common interface
	result, err := adapter.Render(data)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result, "<name>test</name>") {
		t.Errorf("Expected XML output, got: %s", result)
	}
}

func TestRenderFunc(t *testing.T) {
	// Use a function as a renderer through RenderFunc adapter
	customRenderer := RenderFunc(func(data any) (string, error) {
		return "custom: rendered", nil
	})

	result, err := RenderData(customRenderer, nil)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if result != "custom: rendered" {
		t.Errorf("Unexpected result: %s", result)
	}
}

func TestPolymorphicRender(t *testing.T) {
	data := TestData{Name: "polymorphic", Value: 100}

	renderers := []DataRenderer{
		&JSONRenderer{Indent: false},
		NewXMLAdapter(&LegacyXMLGenerator{}),
		RenderFunc(func(d any) (string, error) {
			return "plain text", nil
		}),
	}

	for i, renderer := range renderers {
		result, err := RenderData(renderer, data)
		if err != nil {
			t.Errorf("Renderer %d failed: %v", i, err)
		}
		t.Logf("Renderer %d output: %s", i, result)
	}
}

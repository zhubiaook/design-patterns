package abstractfactory

import "testing"

func TestAbstractFactory(t *testing.T) {
	tests := []struct {
		os       string
		expected string
	}{
		{"windows", "[Windows Button] [Windows Checkbox]"},
		{"mac", "(Mac Button) (Mac Checkbox)"},
		{"linux", "<Linux Button> <Linux Checkbox>"},
	}

	for _, tt := range tests {
		t.Run(tt.os, func(t *testing.T) {
			factory := GetFactory(tt.os)
			app := NewApplication(factory)
			result := app.Render()

			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestProductConsistency(t *testing.T) {
	// Verify factory creates products with consistent style
	factory := GetFactory("mac")
	button := factory.CreateButton()
	checkbox := factory.CreateCheckbox()

	// Mac products should all use parentheses style
	if button.Render()[0] != '(' || checkbox.Render()[0] != '(' {
		t.Error("Mac products should have consistent style")
	}
}

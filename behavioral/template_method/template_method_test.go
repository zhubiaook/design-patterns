package templatemethod

import (
	"strings"
	"testing"
)

func TestDataParsers(t *testing.T) {
	csvParser := NewCSVParser()
	result := csvParser.Process("name,age,city")

	if !strings.Contains(result, "CSV") {
		t.Errorf("Expected CSV result, got: %s", result)
	}

	jsonParser := NewJSONParser()
	result = jsonParser.Process("{key: value}")

	if !strings.Contains(result, "JSON") {
		t.Errorf("Expected JSON result, got: %s", result)
	}

	// Test invalid data
	result = jsonParser.Process("invalid")
	if !strings.Contains(result, "Error") {
		t.Errorf("Expected error, got: %s", result)
	}
}

func TestBeverageMakers(t *testing.T) {
	tea := NewTea()
	result := tea.MakeBeverage()

	if !strings.Contains(result, "Steeping") {
		t.Errorf("Expected 'Steeping' for tea, got: %s", result)
	}
	if !strings.Contains(result, "lemon") {
		t.Errorf("Expected 'lemon' for tea, got: %s", result)
	}

	coffee := NewCoffee()
	result = coffee.MakeBeverage()

	if !strings.Contains(result, "Dripping coffee") {
		t.Errorf("Expected 'Dripping coffee', got: %s", result)
	}
	if !strings.Contains(result, "sugar") {
		t.Errorf("Expected 'sugar' for coffee, got: %s", result)
	}
}

func TestReportGenerators(t *testing.T) {
	pdfReport := NewPDFReport("Sales Report", "Q4 2024 Sales Data")
	result := pdfReport.Generate()

	if !strings.Contains(result, "[PDF Header]") {
		t.Errorf("Expected PDF header, got: %s", result)
	}
	if !strings.Contains(result, "Sales Report") {
		t.Errorf("Expected title in result, got: %s", result)
	}

	htmlReport := NewHTMLReport("Web Report", "Website Analytics")
	result = htmlReport.Generate()

	if !strings.Contains(result, "<html>") {
		t.Errorf("Expected HTML tags, got: %s", result)
	}
	if !strings.Contains(result, "Website Analytics") {
		t.Errorf("Expected content in result, got: %s", result)
	}
}

func TestGameAI(t *testing.T) {
	aggressive := NewAggressiveAI()
	result := aggressive.TakeTurn()

	if !strings.Contains(result, "Attack") {
		t.Errorf("Expected 'Attack' for aggressive AI, got: %s", result)
	}
	if !strings.Contains(result, "Fire weapons") {
		t.Errorf("Expected 'Fire weapons', got: %s", result)
	}

	defensive := NewDefensiveAI()
	result = defensive.TakeTurn()

	if !strings.Contains(result, "cover") {
		t.Errorf("Expected 'cover' for defensive AI, got: %s", result)
	}
	if !strings.Contains(result, "safe position") {
		t.Errorf("Expected 'safe position', got: %s", result)
	}
}

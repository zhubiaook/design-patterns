package interpreter

import "testing"

func TestMathExpressionInterpreter(t *testing.T) {
	context := map[string]int{
		"x": 10,
		"y": 5,
	}

	// x + y
	expr := NewAddExpression(
		NewVariableExpression("x"),
		NewVariableExpression("y"),
	)

	result := expr.Interpret(context)
	if result != 15 {
		t.Errorf("Expected 15, got %d", result)
	}

	// (x - y) * 2
	expr2 := NewMultiplyExpression(
		NewSubtractExpression(
			NewVariableExpression("x"),
			NewVariableExpression("y"),
		),
		NewNumberExpression(2),
	)

	result = expr2.Interpret(context)
	if result != 10 {
		t.Errorf("Expected 10, got %d", result)
	}
}

func TestBooleanExpressionInterpreter(t *testing.T) {
	context := map[string]bool{
		"isActive":  true,
		"isAdmin":   false,
		"isBlocked": false,
	}

	// isActive AND NOT isBlocked
	expr := NewAndExpression(
		NewVariable("isActive"),
		NewNotExpression(NewVariable("isBlocked")),
	)

	result := expr.Interpret(context)
	if !result {
		t.Error("Expected true")
	}

	// isAdmin OR (isActive AND NOT isBlocked)
	expr2 := NewOrExpression(
		NewVariable("isAdmin"),
		NewAndExpression(
			NewVariable("isActive"),
			NewNotExpression(NewVariable("isBlocked")),
		),
	)

	result = expr2.Interpret(context)
	if !result {
		t.Error("Expected true")
	}
}

func TestExpressionParser(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"2 + 3", 5},
		{"10 - 4", 6},
		{"5 * 3", 15},
		{"42", 42},
	}

	context := make(map[string]int)

	for _, tt := range tests {
		expr, err := ParseExpression(tt.input)
		if err != nil {
			t.Errorf("Failed to parse %q: %v", tt.input, err)
			continue
		}

		result := expr.Interpret(context)
		if result != tt.expected {
			t.Errorf("For %q: expected %d, got %d", tt.input, tt.expected, result)
		}
	}
}

func TestConditionInterpreter(t *testing.T) {
	row := map[string]string{
		"name":   "John Doe",
		"status": "active",
		"city":   "New York",
	}

	// status = "active"
	cond1 := NewEqualsCondition("status", "active")
	if !cond1.Evaluate(row) {
		t.Error("Expected status = active to be true")
	}

	// name contains "John"
	cond2 := NewContainsCondition("name", "John")
	if !cond2.Evaluate(row) {
		t.Error("Expected name contains John to be true")
	}

	// status = "active" AND name contains "John"
	andCond := NewAndCondition(cond1, cond2)
	if !andCond.Evaluate(row) {
		t.Error("Expected AND condition to be true")
	}

	// status = "inactive" OR city = "New York"
	orCond := NewOrCondition(
		NewEqualsCondition("status", "inactive"),
		NewEqualsCondition("city", "New York"),
	)
	if !orCond.Evaluate(row) {
		t.Error("Expected OR condition to be true")
	}
}

// Package interpreter demonstrates the Interpreter pattern
//
// CHARACTERISTICS:
// - Defines representation for grammar
// - Provides interpreter to interpret sentences in the language
// - Represents rules as classes
//
// PURPOSE:
// Use Interpreter when:
// - Grammar is simple
// - Efficiency is not a critical concern
// - You need to interpret sentences in a language
//
// BENEFITS:
// - Easy to change and extend grammar
// - Implementing grammar is straightforward
// - Adding new ways to interpret expressions is easy
// - Complex grammars become manageable
//
// Reference: text/template, regexp package
// Real-world examples: Expression evaluators, query languages, configuration parserssion evaluators
package interpreter

import (
	"fmt"
	"strconv"
	"strings"
)

// === Example 1: Simple Expression Interpreter ===

// Expression interface
type Expression interface {
	Interpret(context map[string]int) int
}

// NumberExpression terminal expression
type NumberExpression struct {
	value int
}

func NewNumberExpression(value int) *NumberExpression {
	return &NumberExpression{value: value}
}

func (n *NumberExpression) Interpret(context map[string]int) int {
	return n.value
}

// VariableExpression terminal expression
type VariableExpression struct {
	name string
}

func NewVariableExpression(name string) *VariableExpression {
	return &VariableExpression{name: name}
}

func (v *VariableExpression) Interpret(context map[string]int) int {
	if val, ok := context[v.name]; ok {
		return val
	}
	return 0
}

// AddExpression non-terminal expression
type AddExpression struct {
	left  Expression
	right Expression
}

func NewAddExpression(left, right Expression) *AddExpression {
	return &AddExpression{left: left, right: right}
}

func (a *AddExpression) Interpret(context map[string]int) int {
	return a.left.Interpret(context) + a.right.Interpret(context)
}

// SubtractExpression non-terminal expression
type SubtractExpression struct {
	left  Expression
	right Expression
}

func NewSubtractExpression(left, right Expression) *SubtractExpression {
	return &SubtractExpression{left: left, right: right}
}

func (s *SubtractExpression) Interpret(context map[string]int) int {
	return s.left.Interpret(context) - s.right.Interpret(context)
}

// MultiplyExpression non-terminal expression
type MultiplyExpression struct {
	left  Expression
	right Expression
}

func NewMultiplyExpression(left, right Expression) *MultiplyExpression {
	return &MultiplyExpression{left: left, right: right}
}

func (m *MultiplyExpression) Interpret(context map[string]int) int {
	return m.left.Interpret(context) * m.right.Interpret(context)
}

// === Example 2: Boolean Expression Interpreter ===

// BoolExpression interface
type BoolExpression interface {
	Interpret(context map[string]bool) bool
}

// Constant terminal expression
type Constant struct {
	value bool
}

func NewConstant(value bool) *Constant {
	return &Constant{value: value}
}

func (c *Constant) Interpret(context map[string]bool) bool {
	return c.value
}

// Variable terminal expression
type Variable struct {
	name string
}

func NewVariable(name string) *Variable {
	return &Variable{name: name}
}

func (v *Variable) Interpret(context map[string]bool) bool {
	if val, ok := context[v.name]; ok {
		return val
	}
	return false
}

// AndExpression non-terminal expression
type AndExpression struct {
	left  BoolExpression
	right BoolExpression
}

func NewAndExpression(left, right BoolExpression) *AndExpression {
	return &AndExpression{left: left, right: right}
}

func (a *AndExpression) Interpret(context map[string]bool) bool {
	return a.left.Interpret(context) && a.right.Interpret(context)
}

// OrExpression non-terminal expression
type OrExpression struct {
	left  BoolExpression
	right BoolExpression
}

func NewOrExpression(left, right BoolExpression) *OrExpression {
	return &OrExpression{left: left, right: right}
}

func (o *OrExpression) Interpret(context map[string]bool) bool {
	return o.left.Interpret(context) || o.right.Interpret(context)
}

// NotExpression non-terminal expression
type NotExpression struct {
	expr BoolExpression
}

func NewNotExpression(expr BoolExpression) *NotExpression {
	return &NotExpression{expr: expr}
}

func (n *NotExpression) Interpret(context map[string]bool) bool {
	return !n.expr.Interpret(context)
}

// === Example 3: Simple Calculator Parser ===

// Parser for simple expressions like "2 + 3 * 4"
func ParseExpression(input string) (Expression, error) {
	tokens := strings.Fields(input)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("empty expression")
	}

	// Very simple parser: assumes format "number op number"
	if len(tokens) == 3 {
		leftVal, err := strconv.Atoi(tokens[0])
		if err != nil {
			return nil, err
		}
		left := NewNumberExpression(leftVal)

		rightVal, err := strconv.Atoi(tokens[2])
		if err != nil {
			return nil, err
		}
		right := NewNumberExpression(rightVal)

		switch tokens[1] {
		case "+":
			return NewAddExpression(left, right), nil
		case "-":
			return NewSubtractExpression(left, right), nil
		case "*":
			return NewMultiplyExpression(left, right), nil
		default:
			return nil, fmt.Errorf("unknown operator: %s", tokens[1])
		}
	}

	// Single number
	if len(tokens) == 1 {
		val, err := strconv.Atoi(tokens[0])
		if err != nil {
			return nil, err
		}
		return NewNumberExpression(val), nil
	}

	return nil, fmt.Errorf("invalid expression format")
}

// === Example 4: SQL-like WHERE Clause Interpreter ===

// Condition interface
type Condition interface {
	Evaluate(row map[string]string) bool
}

// EqualsCondition checks equality
type EqualsCondition struct {
	field string
	value string
}

func NewEqualsCondition(field, value string) *EqualsCondition {
	return &EqualsCondition{field: field, value: value}
}

func (e *EqualsCondition) Evaluate(row map[string]string) bool {
	return row[e.field] == e.value
}

// ContainsCondition checks if field contains value
type ContainsCondition struct {
	field string
	value string
}

func NewContainsCondition(field, value string) *ContainsCondition {
	return &ContainsCondition{field: field, value: value}
}

func (c *ContainsCondition) Evaluate(row map[string]string) bool {
	return strings.Contains(row[c.field], c.value)
}

// AndCondition combines conditions
type AndCondition struct {
	left  Condition
	right Condition
}

func NewAndCondition(left, right Condition) *AndCondition {
	return &AndCondition{left: left, right: right}
}

func (a *AndCondition) Evaluate(row map[string]string) bool {
	return a.left.Evaluate(row) && a.right.Evaluate(row)
}

// OrCondition combines conditions
type OrCondition struct {
	left  Condition
	right Condition
}

func NewOrCondition(left, right Condition) *OrCondition {
	return &OrCondition{left: left, right: right}
}

func (o *OrCondition) Evaluate(row map[string]string) bool {
	return o.left.Evaluate(row) || o.right.Evaluate(row)
}

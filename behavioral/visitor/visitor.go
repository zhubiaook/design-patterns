// Package visitor demonstrates the Visitor pattern
//
// CHARACTERISTICS:
// - Represents operation to be performed on elements of object structure
// - Lets you define new operation without changing element classes
// - Separates algorithm from object structure
//
// PURPOSE:
// Use Visitor when:
// - Object structure contains many classes with differing interfaces
// - You need to perform many distinct operations on these objects
// - Object structure rarely changes but operations on it change often
//
// BENEFITS:
// - Easy to add new operations
// - Gathers related operations together
// - Can accumulate state while visiting
// - Can visit across class hierarchies
//
// Reference: go/ast visitor for AST traversal
// Real-world examples: Compiler AST visitors, report generators
package visitor

import (
	"fmt"
	"strings"
)

// === Example 1: AST Visitor (like go/ast.Walk) ===

// Element interface (visitable)
type Element interface {
	Accept(visitor Visitor)
}

// Visitor interface
type Visitor interface {
	VisitNumber(n *NumberNode)
	VisitString(s *StringNode)
	VisitBinary(b *BinaryNode)
}

// NumberNode represents a number
type NumberNode struct {
	Value int
}

func (n *NumberNode) Accept(visitor Visitor) {
	visitor.VisitNumber(n)
}

// StringNode represents a string
type StringNode struct {
	Value string
}

func (s *StringNode) Accept(visitor Visitor) {
	visitor.VisitString(s)
}

// BinaryNode represents a binary operation
type BinaryNode struct {
	Left  Element
	Right Element
	Op    string
}

func (b *BinaryNode) Accept(visitor Visitor) {
	b.Left.Accept(visitor)
	b.Right.Accept(visitor)
	visitor.VisitBinary(b)
}

// PrintVisitor prints the AST
type PrintVisitor struct {
	output strings.Builder
	depth  int
}

func NewPrintVisitor() *PrintVisitor {
	return &PrintVisitor{}
}

func (v *PrintVisitor) VisitNumber(n *NumberNode) {
	v.output.WriteString(fmt.Sprintf("%sNumber(%d)\n", v.indent(), n.Value))
}

func (v *PrintVisitor) VisitString(s *StringNode) {
	v.output.WriteString(fmt.Sprintf("%sString(%q)\n", v.indent(), s.Value))
}

func (v *PrintVisitor) VisitBinary(b *BinaryNode) {
	v.output.WriteString(fmt.Sprintf("%sBinaryOp(%s)\n", v.indent(), b.Op))
	v.depth++
}

func (v *PrintVisitor) indent() string {
	return strings.Repeat("  ", v.depth)
}

func (v *PrintVisitor) GetOutput() string {
	return v.output.String()
}

// EvalVisitor evaluates the expression (simplified)
type EvalVisitor struct {
	result int
}

func NewEvalVisitor() *EvalVisitor {
	return &EvalVisitor{}
}

func (v *EvalVisitor) VisitNumber(n *NumberNode) {
	v.result = n.Value
}

func (v *EvalVisitor) VisitString(s *StringNode) {
	// For simplicity, convert string length to int
	v.result = len(s.Value)
}

func (v *EvalVisitor) VisitBinary(b *BinaryNode) {
	leftEval := NewEvalVisitor()
	b.Left.Accept(leftEval)

	rightEval := NewEvalVisitor()
	b.Right.Accept(rightEval)

	switch b.Op {
	case "+":
		v.result = leftEval.result + rightEval.result
	case "-":
		v.result = leftEval.result - rightEval.result
	case "*":
		v.result = leftEval.result * rightEval.result
	}
}

func (v *EvalVisitor) GetResult() int {
	return v.result
}

// === Example 2: Shape Visitor ===

// Shape interface
type Shape interface {
	Accept(v ShapeVisitor)
}

// ShapeVisitor interface
type ShapeVisitor interface {
	VisitCircle(c *Circle)
	VisitRectangle(r *Rectangle)
	VisitTriangle(t *Triangle)
}

// Circle shape
type Circle struct {
	Radius float64
}

func (c *Circle) Accept(v ShapeVisitor) {
	v.VisitCircle(c)
}

// Rectangle shape
type Rectangle struct {
	Width  float64
	Height float64
}

func (r *Rectangle) Accept(v ShapeVisitor) {
	v.VisitRectangle(r)
}

// Triangle shape
type Triangle struct {
	Base   float64
	Height float64
}

func (t *Triangle) Accept(v ShapeVisitor) {
	v.VisitTriangle(t)
}

// AreaCalculator visitor
type AreaCalculator struct {
	totalArea float64
}

func NewAreaCalculator() *AreaCalculator {
	return &AreaCalculator{}
}

func (a *AreaCalculator) VisitCircle(c *Circle) {
	area := 3.14159 * c.Radius * c.Radius
	a.totalArea += area
}

func (a *AreaCalculator) VisitRectangle(r *Rectangle) {
	area := r.Width * r.Height
	a.totalArea += area
}

func (a *AreaCalculator) VisitTriangle(t *Triangle) {
	area := 0.5 * t.Base * t.Height
	a.totalArea += area
}

func (a *AreaCalculator) GetTotalArea() float64 {
	return a.totalArea
}

// ShapeRenderer visitor
type ShapeRenderer struct {
	output []string
}

func NewShapeRenderer() *ShapeRenderer {
	return &ShapeRenderer{output: make([]string, 0)}
}

func (s *ShapeRenderer) VisitCircle(c *Circle) {
	s.output = append(s.output, fmt.Sprintf("Drawing circle with radius %.2f", c.Radius))
}

func (s *ShapeRenderer) VisitRectangle(r *Rectangle) {
	s.output = append(s.output, fmt.Sprintf("Drawing rectangle %.2fx%.2f", r.Width, r.Height))
}

func (s *ShapeRenderer) VisitTriangle(t *Triangle) {
	s.output = append(s.output, fmt.Sprintf("Drawing triangle base=%.2f height=%.2f", t.Base, t.Height))
}

func (s *ShapeRenderer) GetOutput() []string {
	return s.output
}

// === Example 3: File System Visitor ===

// FileSystemNode interface
type FileSystemNode interface {
	Accept(v FileVisitor)
	GetName() string
}

// FileVisitor interface
type FileVisitor interface {
	VisitFile(f *File)
	VisitDirectory(d *Directory)
}

// File node
type File struct {
	Name string
	Size int64
}

func (f *File) Accept(v FileVisitor) {
	v.VisitFile(f)
}

func (f *File) GetName() string {
	return f.Name
}

// Directory node
type Directory struct {
	Name     string
	Children []FileSystemNode
}

func (d *Directory) Accept(v FileVisitor) {
	v.VisitDirectory(d)
	for _, child := range d.Children {
		child.Accept(v)
	}
}

func (d *Directory) GetName() string {
	return d.Name
}

// SizeCalculator visitor
type SizeCalculator struct {
	totalSize int64
}

func NewSizeCalculator() *SizeCalculator {
	return &SizeCalculator{}
}

func (s *SizeCalculator) VisitFile(f *File) {
	s.totalSize += f.Size
}

func (s *SizeCalculator) VisitDirectory(d *Directory) {
	// Directory traversal handled by Accept method
}

func (s *SizeCalculator) GetTotalSize() int64 {
	return s.totalSize
}

// FileSearcher visitor
type FileSearcher struct {
	pattern string
	found   []string
}

func NewFileSearcher(pattern string) *FileSearcher {
	return &FileSearcher{
		pattern: pattern,
		found:   make([]string, 0),
	}
}

func (f *FileSearcher) VisitFile(file *File) {
	if strings.Contains(file.Name, f.pattern) {
		f.found = append(f.found, file.Name)
	}
}

func (f *FileSearcher) VisitDirectory(d *Directory) {
	// Directory traversal handled by Accept method
}

func (f *FileSearcher) GetFound() []string {
	return f.found
}

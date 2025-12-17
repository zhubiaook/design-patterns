package visitor

import (
	"strings"
	"testing"
)

func TestASTVisitor(t *testing.T) {
	// Build AST: (5 + 3)
	ast := &BinaryNode{
		Left:  &NumberNode{Value: 5},
		Right: &NumberNode{Value: 3},
		Op:    "+",
	}

	// Print visitor
	printVisitor := NewPrintVisitor()
	ast.Accept(printVisitor)
	output := printVisitor.GetOutput()

	if !strings.Contains(output, "BinaryOp(+)") {
		t.Errorf("Expected binary op in output, got: %s", output)
	}

	// Eval visitor
	evalVisitor := NewEvalVisitor()
	ast.Accept(evalVisitor)

	if evalVisitor.GetResult() != 8 {
		t.Errorf("Expected result 8, got %d", evalVisitor.GetResult())
	}
}

func TestShapeVisitors(t *testing.T) {
	shapes := []Shape{
		&Circle{Radius: 5},
		&Rectangle{Width: 10, Height: 20},
		&Triangle{Base: 6, Height: 8},
	}

	// Area calculator
	areaCalc := NewAreaCalculator()
	for _, shape := range shapes {
		shape.Accept(areaCalc)
	}

	totalArea := areaCalc.GetTotalArea()
	if totalArea < 1 {
		t.Error("Expected total area > 0")
	}

	// Renderer
	renderer := NewShapeRenderer()
	for _, shape := range shapes {
		shape.Accept(renderer)
	}

	output := renderer.GetOutput()
	if len(output) != 3 {
		t.Errorf(" Expected 3 render outputs, got %d", len(output))
	}
}

func TestFileSystemVisitor(t *testing.T) {
	// Build file system
	root := &Directory{
		Name: "root",
		Children: []FileSystemNode{
			&File{Name: "readme.txt", Size: 1024},
			&File{Name: "main.go", Size: 2048},
			&Directory{
				Name: "src",
				Children: []FileSystemNode{
					&File{Name: "utils.go", Size: 512},
					&File{Name: "handler.go", Size: 1536},
				},
			},
		},
	}

	// Size calculator
	sizeCalc := NewSizeCalculator()
	root.Accept(sizeCalc)

	expectedSize := int64(1024 + 2048 + 512 + 1536)
	if sizeCalc.GetTotalSize() != expectedSize {
		t.Errorf("Expected total size %d, got %d", expectedSize, sizeCalc.GetTotalSize())
	}

	// File searcher
	searcher := NewFileSearcher(".go")
	root.Accept(searcher)

	found := searcher.GetFound()
	if len(found) != 3 {
		t.Errorf("Expected 3 .go files, got %d", len(found))
	}
}

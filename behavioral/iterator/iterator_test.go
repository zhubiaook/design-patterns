package iterator

import (
	"strings"
	"testing"
)

func TestBookIterator(t *testing.T) {
	collection := NewBookCollection()
	collection.AddBook(&Book{Title: "Design Patterns", Author: "GoF", ISBN: "123"})
	collection.AddBook(&Book{Title: "Clean Code", Author: "Martin", ISBN: "456"})
	collection.AddBook(&Book{Title: "The Pragmatic Programmer", Author: "Hunt", ISBN: "789"})

	iterator := collection.CreateIterator()
	count := 0

	for iterator.HasNext() {
		book := iterator.Next()
		if book == nil {
			t.Error("Expected non-nil book")
		}
		count++
	}

	if count != 3 {
		t.Errorf("Expected 3 books, got %d", count)
	}
}

func TestTreeIterator(t *testing.T) {
	// Build tree
	root := &TreeNode{Value: 1}
	child1 := &TreeNode{Value: 2}
	child2 := &TreeNode{Value: 3}
	grandchild1 := &TreeNode{Value: 4}
	grandchild2 := &TreeNode{Value: 5}

	root.Children = []*TreeNode{child1, child2}
	child1.Children = []*TreeNode{grandchild1, grandchild2}

	// Iterate (DFS: 1, 2, 4, 5, 3)
	iterator := NewTreeIterator(root)
	values := make([]int, 0)

	for iterator.HasNext() {
		node := iterator.Next()
		values = append(values, node.Value)
	}

	expected := []int{1, 2, 4, 5, 3}
	if len(values) != len(expected) {
		t.Errorf("Expected %d values, got %d", len(expected), len(values))
	}

	for i, v := range values {
		if v != expected[i] {
			t.Errorf("At index %d: expected %d, got %d", i, expected[i], v)
		}
	}
}

func TestLineScanner(t *testing.T) {
	text := "line1\nline2\nline3"
	reader := strings.NewReader(text)
	scanner := NewLineScanner(reader)

	lines := make([]string, 0)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if scanner.Err() != nil {
		t.Errorf("Scanner error: %v", scanner.Err())
	}

	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}

	if lines[0] != "line1" {
		t.Errorf("Expected 'line1', got %q", lines[0])
	}
}

func TestRangeIterator(t *testing.T) {
	// Range from 0 to 10, step 2
	r := NewRange(0, 10, 2)
	values := make([]int, 0)

	for r.HasNext() {
		values = append(values, r.Next())
	}

	expected := []int{0, 2, 4, 6, 8}
	if len(values) != len(expected) {
		t.Errorf("Expected %d values, got %d", len(expected), len(values))
	}

	for i, v := range values {
		if v != expected[i] {
			t.Errorf("At index %d: expected %d, got %d", i, expected[i], v)
		}
	}

	// Test reset
	r.Reset()
	if !r.HasNext() {
		t.Error("Expected iterator to have next after reset")
	}
	if r.Next() != 0 {
		t.Error("Expected first value to be 0 after reset")
	}
}

func TestSequenceIterator(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Filter even numbers greater than 5
	seq := NewSequence(items).
		Filter(func(n int) bool { return n%2 == 0 }).
		Filter(func(n int) bool { return n > 5 })

	result := seq.Collect()
	expected := []int{6, 8, 10}

	if len(result) != len(expected) {
		t.Errorf("Expected %d values, got %d", len(expected), len(result))
	}

	for i, v := range result {
		if v != expected[i] {
			t.Errorf("At index %d: expected %d, got %d", i, expected[i], v)
		}
	}
}

func TestChannelIterator(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	ch := ChannelIterator(items)

	result := make([]int, 0)
	for value := range ch {
		result = append(result, value)
	}

	if len(result) != len(items) {
		t.Errorf("Expected %d values, got %d", len(items), len(result))
	}
}

func TestFibonacciIterator(t *testing.T) {
	ch := FibonacciIterator(100)

	result := make([]int, 0)
	for value := range ch {
		result = append(result, value)
	}

	expected := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89}
	if len(result) != len(expected) {
		t.Errorf("Expected %d values, got %d", len(expected), len(result))
	}

	for i, v := range result {
		if v != expected[i] {
			t.Errorf("At index %d: expected %d, got %d", i, expected[i], v)
		}
	}
}

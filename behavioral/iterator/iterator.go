// Package iterator demonstrates the Iterator pattern
//
// CHARACTERISTICS:
// - Provides way to access elements sequentially without exposing representation
// - Separates iteration logic from collection
// - Supports multiple simultaneous iterations
//
// PURPOSE:
// Use Iterator when:
// - You want to access collection's contents without exposing internal structure
// - You need multiple traversal algorithms
// - You want uniform interface for traversing different collection types
//
// BENEFITS:
// - Simplifies collection interface (no need for iteration methods)
// - Supports multiple simultaneous traversals
// - Easy to add new traversal algorithms
// - Follows single responsibility principle
//
// Reference: bufio.Scanner, range over channels
// Real-world examples: Scanner pattern, channel iteration, database cursors
package iterator

import (
	"bufio"
	"io"
)

// === Example 1: Custom Collection Iterator ===

// Iterator interface
type Iterator[T any] interface {
	HasNext() bool
	Next() T
}

// Book represents a book
type Book struct {
	Title  string
	Author string
	ISBN   string
}

// BookCollection stores books
type BookCollection struct {
	books []*Book
}

func NewBookCollection() *BookCollection {
	return &BookCollection{
		books: make([]*Book, 0),
	}
}

func (c *BookCollection) AddBook(book *Book) {
	c.books = append(c.books, book)
}

// CreateIterator returns an iterator for the collection
func (c *BookCollection) CreateIterator() Iterator[*Book] {
	return &BookIterator{
		books: c.books,
		index: 0,
	}
}

// BookIterator iterates over books
type BookIterator struct {
	books []*Book
	index int
}

func (it *BookIterator) HasNext() bool {
	return it.index < len(it.books)
}

func (it *BookIterator) Next() *Book {
	if it.HasNext() {
		book := it.books[it.index]
		it.index++
		return book
	}
	return nil
}

// === Example 2: Tree Iterator (DFS) ===

// TreeNode represents a tree node
type TreeNode struct {
	Value    int
	Children []*TreeNode
}

// TreeIterator performs DFS traversal
type TreeIterator struct {
	stack []*TreeNode
}

func NewTreeIterator(root *TreeNode) *TreeIterator {
	stack := make([]*TreeNode, 0)
	if root != nil {
		stack = append(stack, root)
	}
	return &TreeIterator{stack: stack}
}

func (it *TreeIterator) HasNext() bool {
	return len(it.stack) > 0
}

func (it *TreeIterator) Next() *TreeNode {
	if !it.HasNext() {
		return nil
	}

	// Pop from stack
	node := it.stack[len(it.stack)-1]
	it.stack = it.stack[:len(it.stack)-1]

	// Push children to stack (in reverse order for left-to-right traversal)
	for i := len(node.Children) - 1; i >= 0; i-- {
		it.stack = append(it.stack, node.Children[i])
	}

	return node
}

// === Example 3: Scanner-style Iterator (like bufio.Scanner) ===

// LineScanner scans lines from a reader
type LineScanner struct {
	scanner *bufio.Scanner
	current string
	err     error
}

func NewLineScanner(r io.Reader) *LineScanner {
	return &LineScanner{
		scanner: bufio.NewScanner(r),
	}
}

// Scan advances to the next line
func (s *LineScanner) Scan() bool {
	if s.scanner.Scan() {
		s.current = s.scanner.Text()
		return true
	}
	s.err = s.scanner.Err()
	return false
}

// Text returns the current line
func (s *LineScanner) Text() string {
	return s.current
}

// Err returns any error encountered
func (s *LineScanner) Err() error {
	return s.err
}

// === Example 4: Range-based Iterator ===

// Range represents a range of integers
type Range struct {
	start   int
	end     int
	step    int
	current int
}

func NewRange(start, end, step int) *Range {
	return &Range{
		start:   start,
		end:     end,
		step:    step,
		current: start,
	}
}

func (r *Range) HasNext() bool {
	if r.step > 0 {
		return r.current < r.end
	}
	return r.current > r.end
}

func (r *Range) Next() int {
	value := r.current
	r.current += r.step
	return value
}

// Reset resets the iterator
func (r *Range) Reset() {
	r.current = r.start
}

// === Example 5: Functional Iterator ===

// Sequence is a generic sequence iterator
type Sequence[T any] struct {
	items   []T
	index   int
	filters []func(T) bool
}

func NewSequence[T any](items []T) *Sequence[T] {
	return &Sequence[T]{
		items:   items,
		index:   0,
		filters: make([]func(T) bool, 0),
	}
}

// Filter adds a filter condition
func (s *Sequence[T]) Filter(f func(T) bool) *Sequence[T] {
	s.filters = append(s.filters, f)
	return s
}

func (s *Sequence[T]) HasNext() bool {
	for s.index < len(s.items) {
		item := s.items[s.index]
		passes := true

		// Check all filters
		for _, filter := range s.filters {
			if !filter(item) {
				passes = false
				break
			}
		}

		if passes {
			return true
		}
		s.index++
	}
	return false
}

func (s *Sequence[T]) Next() T {
	item := s.items[s.index]
	s.index++
	return item
}

// Collect returns all remaining items
func (s *Sequence[T]) Collect() []T {
	result := make([]T, 0)
	for s.HasNext() {
		result = append(result, s.Next())
	}
	return result
}

// === Example 6: Channel-based Iterator (Go idiomatic) ===

// ChannelIterator uses channels for iteration
func ChannelIterator(items []int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, item := range items {
			ch <- item
		}
	}()
	return ch
}

// FibonacciIterator generates Fibonacci numbers
func FibonacciIterator(limit int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		a, b := 0, 1
		for a <= limit {
			ch <- a
			a, b = b, a+b
		}
	}()
	return ch
}

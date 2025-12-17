// Package strategy demonstrates the Strategy pattern
//
// CHARACTERISTICS:
// - Defines family of algorithms
// - Encapsulates each one
// - Makes them interchangeable
//
// PURPOSE:
// Use Strategy when:
// - You need different variants of an algorithm
// - You want to avoid exposing complex algorithm-specific data structures
// - Class has many conditional statements selecting behavior
//
// BENEFITS:
// - Families of related algorithms
// - Alternative to subclassing
// - Eliminates conditional statements
// - Choice of implementations at runtime
//
// Reference: sort.Interface, io.Writer implementations
// Real-world examples: Sorting algorithms, payment methods, compression strategies algorithms, routing strategies
package strategy

import (
	"fmt"
	"strings"
)

// === Example 1: Sort Strategy (like sort.Interface) ===

// SortStrategy interface
type SortStrategy interface {
	Sort(data []int) []int
}

// BubbleSort strategy
type BubbleSort struct{}

func (s *BubbleSort) Sort(data []int) []int {
	arr := make([]int, len(data))
	copy(arr, data)

	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
	return arr
}

// QuickSort strategy
type QuickSort struct{}

func (s *QuickSort) Sort(data []int) []int {
	arr := make([]int, len(data))
	copy(arr, data)
	s.quickSort(arr, 0, len(arr)-1)
	return arr
}

func (s *QuickSort) quickSort(arr []int, low, high int) {
	if low < high {
		pi := s.partition(arr, low, high)
		s.quickSort(arr, low, pi-1)
		s.quickSort(arr, pi+1, high)
	}
}

func (s *QuickSort) partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1
	for j := low; j < high; j++ {
		if arr[j] < pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// Sorter context
type Sorter struct {
	strategy SortStrategy
}

func NewSorter(strategy SortStrategy) *Sorter {
	return &Sorter{strategy: strategy}
}

func (s *Sorter) SetStrategy(strategy SortStrategy) {
	s.strategy = strategy
}

func (s *Sorter) Sort(data []int) []int {
	return s.strategy.Sort(data)
}

// === Example 2: Payment Strategy ===

// PaymentStrategy interface
type PaymentStrategy interface {
	Pay(amount float64) string
}

// CreditCardPayment strategy
type CreditCardPayment struct {
	CardNumber string
	CVV        string
}

func (p *CreditCardPayment) Pay(amount float64) string {
	masked := "****" + p.CardNumber[len(p.CardNumber)-4:]
	return fmt.Sprintf("Paid $%.2f using Credit Card %s", amount, masked)
}

// PayPalPayment strategy
type PayPalPayment struct {
	Email string
}

func (p *PayPalPayment) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using PayPal account %s", amount, p.Email)
}

// CryptoPayment strategy
type CryptoPayment struct {
	WalletAddress string
}

func (p *CryptoPayment) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using Crypto wallet %s", amount, p.WalletAddress[:8]+"...")
}

// ShoppingCart context
type ShoppingCart struct {
	items         []string
	paymentMethod PaymentStrategy
}

func NewShoppingCart() *ShoppingCart {
	return &ShoppingCart{
		items: make([]string, 0),
	}
}

func (c *ShoppingCart) AddItem(item string) {
	c.items = append(c.items, item)
}

func (c *ShoppingCart) SetPaymentMethod(method PaymentStrategy) {
	c.paymentMethod = method
}

func (c *ShoppingCart) Checkout(amount float64) string {
	if c.paymentMethod == nil {
		return "No payment method selected"
	}
	return c.paymentMethod.Pay(amount)
}

// === Example 3: Compression Strategy ===

// CompressionStrategy interface
type CompressionStrategy interface {
	Compress(data string) string
	GetName() string
}

// ZipCompression strategy
type ZipCompression struct{}

func (c *ZipCompression) Compress(data string) string {
	return fmt.Sprintf("[ZIP]%s[/ZIP]", data)
}

func (c *ZipCompression) GetName() string {
	return "ZIP"
}

// RARCompression strategy
type RARCompression struct{}

func (c *RARCompression) Compress(data string) string {
	return fmt.Sprintf("[RAR]%s[/RAR]", data)
}

func (c *RARCompression) GetName() string {
	return "RAR"
}

// FileCompressor context
type FileCompressor struct {
	strategy CompressionStrategy
}

func NewFileCompressor(strategy CompressionStrategy) *FileCompressor {
	return &FileCompressor{strategy: strategy}
}

func (f *FileCompressor) Compress(file string) string {
	return f.strategy.Compress(file)
}

// === Example 4: Navigation Strategy ===

// RouteStrategy interface
type RouteStrategy interface {
	BuildRoute(from, to string) string
}

// CarRoute strategy
type CarRoute struct{}

func (r *CarRoute) BuildRoute(from, to string) string {
	return fmt.Sprintf("Driving route from %s to %s via highways", from, to)
}

// BicycleRoute strategy
type BicycleRoute struct{}

func (r *BicycleRoute) BuildRoute(from, to string) string {
	return fmt.Sprintf("Bicycle route from %s to %s via bike lanes", from, to)
}

// WalkingRoute strategy
type WalkingRoute struct{}

func (r *WalkingRoute) BuildRoute(from, to string) string {
	return fmt.Sprintf("Walking route from %s to %s via sidewalks", from, to)
}

// Navigator context
type Navigator struct {
	strategy RouteStrategy
}

func NewNavigator(strategy RouteStrategy) *Navigator {
	return &Navigator{strategy: strategy}
}

func (n *Navigator) SetStrategy(strategy RouteStrategy) {
	n.strategy = strategy
}

func (n *Navigator) Navigate(from, to string) string {
	return n.strategy.BuildRoute(from, to)
}

// === Example 5: Text Formatter Strategy ===

// TextFormatter interface
type TextFormatter interface {
	Format(text string) string
}

// UpperCaseFormatter strategy
type UpperCaseFormatter struct{}

func (f *UpperCaseFormatter) Format(text string) string {
	return strings.ToUpper(text)
}

// LowerCaseFormatter strategy
type LowerCaseFormatter struct{}

func (f *LowerCaseFormatter) Format(text string) string {
	return strings.ToLower(text)
}

// TitleCaseFormatter strategy
type TitleCaseFormatter struct{}

func (f *TitleCaseFormatter) Format(text string) string {
	return strings.Title(text)
}

// TextEditor context
type TextEditor struct {
	formatter TextFormatter
}

func NewTextEditor(formatter TextFormatter) *TextEditor {
	return &TextEditor{formatter: formatter}
}

func (e *TextEditor) SetFormatter(formatter TextFormatter) {
	e.formatter = formatter
}

func (e *TextEditor) PublishText(text string) string {
	return e.formatter.Format(text)
}

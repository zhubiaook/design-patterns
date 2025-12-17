package strategy

import (
	"strings"
	"testing"
)

func TestSortStrategies(t *testing.T) {
	data := []int{5, 2, 8, 1, 9, 3}

	// Test BubbleSort
	sorter := NewSorter(&BubbleSort{})
	result := sorter.Sort(data)
	expected := []int{1, 2, 3, 5, 8, 9}

	for i, v := range result {
		if v != expected[i] {
			t.Errorf("BubbleSort: At index %d, expected %d, got %d", i, expected[i], v)
		}
	}

	// Switch to QuickSort
	sorter.SetStrategy(&QuickSort{})
	result = sorter.Sort(data)

	for i, v := range result {
		if v != expected[i] {
			t.Errorf("QuickSort: At index %d, expected %d, got %d", i, expected[i], v)
		}
	}
}

func TestPaymentStrategies(t *testing.T) {
	cart := NewShoppingCart()
	cart.AddItem("Book")
	cart.AddItem("Pen")

	// Pay with credit card
	cart.SetPaymentMethod(&CreditCardPayment{CardNumber: "1234567890123456", CVV: "123"})
	result := cart.Checkout(49.99)

	if !strings.Contains(result, "Credit Card") {
		t.Errorf("Expected credit card payment, got: %s", result)
	}

	// Switch to PayPal
	cart.SetPaymentMethod(&PayPalPayment{Email: "user@example.com"})
	result = cart.Checkout(49.99)

	if !strings.Contains(result, "PayPal") {
		t.Errorf("Expected PayPal payment, got: %s", result)
	}

	// Switch to Crypto
	cart.SetPaymentMethod(&CryptoPayment{WalletAddress: "0x1234567890abcdef"})
	result = cart.Checkout(49.99)

	if !strings.Contains(result, "Crypto") {
		t.Errorf("Expected crypto payment, got: %s", result)
	}
}

func TestCompressionStrategies(t *testing.T) {
	compressor := NewFileCompressor(&ZipCompression{})

	result := compressor.Compress("myfile.txt")
	if !strings.Contains(result, "[ZIP]") {
		t.Errorf("Expected ZIP compression, got: %s", result)
	}
}

func TestNavigationStrategies(t *testing.T) {
	nav := NewNavigator(&CarRoute{})

	result := nav.Navigate("Home", "Work")
	if !strings.Contains(result, "highways") {
		t.Errorf("Expected car route, got: %s", result)
	}

	// Switch to bicycle
	nav.SetStrategy(&BicycleRoute{})
	result = nav.Navigate("Home", "Work")
	if !strings.Contains(result, "bike lanes") {
		t.Errorf("Expected bicycle route, got: %s", result)
	}

	// Switch to walking
	nav.SetStrategy(&WalkingRoute{})
	result = nav.Navigate("Home", "Work")
	if !strings.Contains(result, "sidewalks") {
		t.Errorf("Expected walking route, got: %s", result)
	}
}

func TestTextFormatterStrategies(t *testing.T) {
	text := "hello world"

	editor := NewTextEditor(&UpperCaseFormatter{})
	result := editor.PublishText(text)
	if result != "HELLO WORLD" {
		t.Errorf("Expected 'HELLO WORLD', got %q", result)
	}

	editor.SetFormatter(&LowerCaseFormatter{})
	result = editor.PublishText("HELLO WORLD")
	if result != "hello world" {
		t.Errorf("Expected 'hello world', got %q", result)
	}
}

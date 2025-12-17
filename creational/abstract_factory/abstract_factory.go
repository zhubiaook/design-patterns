// Package abstractfactory demonstrates the Abstract Factory pattern
//
// CHARACTERISTICS:
// - Provides interface for creating families of related objects
// - Creates groups of objects that work together
// - Ensures products from same family are used together
//
// PURPOSE:
// Use Abstract Factory when:
// - System needs to work with multiple families of related products
// - You want to ensure products from same family are used together
// - You need to abstract the creation of product families
// - Example: Cross-platform UI toolkits (Windows, Mac, Linux themes)
//
// BENEFITS:
// - Ensures compatibility between products of same family
// - Isolates concrete classes (clients work with interfaces)
// - Easy to switch entire product families
// - Promotes consistency among related products
//
// Reference: Cross-platform GUI toolkit design
// Go rarely uses this pattern directly, but it's useful when creating product families
package abstractfactory

// Button interface
type Button interface {
	Render() string
	OnClick() string
}

// Checkbox interface
type Checkbox interface {
	Render() string
	OnCheck() string
}

// GUIFactory abstract factory interface - creates a group of related products
type GUIFactory interface {
	CreateButton() Button
	CreateCheckbox() Checkbox
}

// === Windows product family ===

type WindowsButton struct{}

func (b *WindowsButton) Render() string  { return "[Windows Button]" }
func (b *WindowsButton) OnClick() string { return "Windows button clicked" }

type WindowsCheckbox struct{}

func (c *WindowsCheckbox) Render() string  { return "[Windows Checkbox]" }
func (c *WindowsCheckbox) OnCheck() string { return "Windows checkbox checked" }

type WindowsFactory struct{}

func (f *WindowsFactory) CreateButton() Button     { return &WindowsButton{} }
func (f *WindowsFactory) CreateCheckbox() Checkbox { return &WindowsCheckbox{} }

// === macOS product family ===

type MacButton struct{}

func (b *MacButton) Render() string  { return "(Mac Button)" }
func (b *MacButton) OnClick() string { return "Mac button clicked" }

type MacCheckbox struct{}

func (c *MacCheckbox) Render() string  { return "(Mac Checkbox)" }
func (c *MacCheckbox) OnCheck() string { return "Mac checkbox checked" }

type MacFactory struct{}

func (f *MacFactory) CreateButton() Button     { return &MacButton{} }
func (f *MacFactory) CreateCheckbox() Checkbox { return &MacCheckbox{} }

// === Linux product family ===

type LinuxButton struct{}

func (b *LinuxButton) Render() string  { return "<Linux Button>" }
func (b *LinuxButton) OnClick() string { return "Linux button clicked" }

type LinuxCheckbox struct{}

func (c *LinuxCheckbox) Render() string  { return "<Linux Checkbox>" }
func (c *LinuxCheckbox) OnCheck() string { return "Linux checkbox checked" }

type LinuxFactory struct{}

func (f *LinuxFactory) CreateButton() Button     { return &LinuxButton{} }
func (f *LinuxFactory) CreateCheckbox() Checkbox { return &LinuxCheckbox{} }

// GetFactory returns the corresponding factory based on operating system
func GetFactory(os string) GUIFactory {
	switch os {
	case "windows":
		return &WindowsFactory{}
	case "mac":
		return &MacFactory{}
	case "linux":
		return &LinuxFactory{}
	default:
		return &LinuxFactory{} // Default to Linux
	}
}

// Application uses abstract factory to create UI
type Application struct {
	button   Button
	checkbox Checkbox
}

// NewApplication creates application using factory
func NewApplication(factory GUIFactory) *Application {
	return &Application{
		button:   factory.CreateButton(),
		checkbox: factory.CreateCheckbox(),
	}
}

// Render renders application UI
func (app *Application) Render() string {
	return app.button.Render() + " " + app.checkbox.Render()
}

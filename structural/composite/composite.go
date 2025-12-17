// Package composite demonstrates the Composite pattern
//
// CHARACTERISTICS:
// - Composes objects into tree structures
// - Treats individual objects and compositions uniformly
// - Client code works same way with both
//
// PURPOSE:
// Use Composite when:
// - You want to represent part-whole hierarchies
// - You want clients to treat individual and composite objects uniformly
// - You need tree-like structures (files/folders, UI components, org charts)
//
// BENEFITS:
// - Simplifies client code (treats everything uniformly)
// - Makes it easy to add new component types
// - Provides flexibility in structure
// - Leverages polymorphism and recursion
//
// Reference: net/http Handler pattern
// Real-world examples: http.ServeMux, file systems, UI component treesarchies (os.FileInfo, fs.FS) also use this pattern
package composite

import (
	"fmt"
	"strings"
)

// Component interface - both leaves and composites implement this
// Similar to http.Handler where both HandlerFunc and ServeMux implement it
type Component interface {
	Execute() string
	GetName() string
}

// === Example 1: HTTP Handler/ServeMux style ===

// Handler represents an HTTP handler (leaf)
type Handler struct {
	name     string
	response string
}

func NewHandler(name, response string) *Handler {
	return &Handler{name: name, response: response}
}

func (h *Handler) Execute() string {
	return h.response
}

func (h *Handler) GetName() string {
	return h.name
}

// Router is a composite that routes to child handlers
// Similar to http.ServeMux
type Router struct {
	name     string
	handlers map[string]Component
}

func NewRouter(name string) *Router {
	return &Router{
		name:     name,
		handlers: make(map[string]Component),
	}
}

func (r *Router) Handle(path string, handler Component) {
	r.handlers[path] = handler
}

func (r *Router) Execute() string {
	var results []string
	for path, handler := range r.handlers {
		results = append(results, fmt.Sprintf("%s -> %s", path, handler.Execute()))
	}
	return strings.Join(results, "\n")
}

func (r *Router) GetName() string {
	return r.name
}

// === Example 2: File System style ===

// FileSystemNode represents both files and directories
type FileSystemNode interface {
	GetName() string
	GetSize() int64
	IsDir() bool
	Print(indent string) string
}

// File is a leaf node
type File struct {
	name string
	size int64
}

func NewFile(name string, size int64) *File {
	return &File{name: name, size: size}
}

func (f *File) GetName() string {
	return f.name
}

func (f *File) GetSize() int64 {
	return f.size
}

func (f *File) IsDir() bool {
	return false
}

func (f *File) Print(indent string) string {
	return fmt.Sprintf("%s📄 %s (%d bytes)", indent, f.name, f.size)
}

// Directory is a composite node containing other nodes
type Directory struct {
	name     string
	children []FileSystemNode
}

func NewDirectory(name string) *Directory {
	return &Directory{name: name}
}

func (d *Directory) Add(child FileSystemNode) {
	d.children = append(d.children, child)
}

func (d *Directory) GetName() string {
	return d.name
}

func (d *Directory) GetSize() int64 {
	var total int64
	for _, child := range d.children {
		total += child.GetSize()
	}
	return total
}

func (d *Directory) IsDir() bool {
	return true
}

func (d *Directory) Print(indent string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s📁 %s/\n", indent, d.name))
	for _, child := range d.children {
		sb.WriteString(child.Print(indent + "  "))
		if !child.IsDir() {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// === Example 3: UI Component Tree ===

// UIComponent represents a UI element
type UIComponent interface {
	Render() string
	AddChild(child UIComponent)
	GetChildren() []UIComponent
}

// Button is a leaf UI component
type Button struct {
	label string
}

func NewButton(label string) *Button {
	return &Button{label: label}
}

func (b *Button) Render() string {
	return fmt.Sprintf("<button>%s</button>", b.label)
}

func (b *Button) AddChild(child UIComponent) {
	// Buttons don't have children - this is a leaf
}

func (b *Button) GetChildren() []UIComponent {
	return nil
}

// Panel is a composite UI component
type Panel struct {
	title    string
	children []UIComponent
}

func NewPanel(title string) *Panel {
	return &Panel{title: title}
}

func (p *Panel) Render() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<div class=\"panel\" title=\"%s\">\n", p.title))
	for _, child := range p.children {
		sb.WriteString("  ")
		sb.WriteString(child.Render())
		sb.WriteString("\n")
	}
	sb.WriteString("</div>")
	return sb.String()
}

func (p *Panel) AddChild(child UIComponent) {
	p.children = append(p.children, child)
}

func (p *Panel) GetChildren() []UIComponent {
	return p.children
}

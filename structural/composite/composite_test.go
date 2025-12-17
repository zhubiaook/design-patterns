package composite

import (
	"strings"
	"testing"
)

func TestRouterComposite(t *testing.T) {
	// Create leaf handlers
	homeHandler := NewHandler("home", "Welcome!")
	aboutHandler := NewHandler("about", "About Us")

	// Create a sub-router (composite)
	apiRouter := NewRouter("api")
	apiRouter.Handle("/users", NewHandler("users", "User list"))
	apiRouter.Handle("/products", NewHandler("products", "Product list"))

	// Main router contains both handlers and sub-router
	mainRouter := NewRouter("main")
	mainRouter.Handle("/", homeHandler)
	mainRouter.Handle("/about", aboutHandler)
	mainRouter.Handle("/api", apiRouter)

	result := mainRouter.Execute()
	t.Logf("Router output:\n%s", result)

	if !strings.Contains(result, "Welcome!") {
		t.Error("Expected home handler output")
	}
}

func TestFileSystemComposite(t *testing.T) {
	// Build a directory tree
	root := NewDirectory("project")

	src := NewDirectory("src")
	src.Add(NewFile("main.go", 1024))
	src.Add(NewFile("utils.go", 512))

	pkg := NewDirectory("pkg")
	pkg.Add(NewFile("handler.go", 2048))
	pkg.Add(NewFile("handler_test.go", 1024))
	src.Add(pkg)

	root.Add(src)
	root.Add(NewFile("README.md", 256))
	root.Add(NewFile("go.mod", 128))

	// Total size calculated recursively
	totalSize := root.GetSize()
	expectedSize := int64(1024 + 512 + 2048 + 1024 + 256 + 128)
	if totalSize != expectedSize {
		t.Errorf("Expected total size %d, got %d", expectedSize, totalSize)
	}

	// Print the tree
	output := root.Print("")
	t.Logf("File tree:\n%s", output)

	if !strings.Contains(output, "📁 project/") {
		t.Error("Expected directory marker")
	}
	if !strings.Contains(output, "📄 main.go") {
		t.Error("Expected file marker")
	}
}

func TestUIComponentComposite(t *testing.T) {
	// Build a UI tree
	mainPanel := NewPanel("Main")

	buttonPanel := NewPanel("Actions")
	buttonPanel.AddChild(NewButton("Save"))
	buttonPanel.AddChild(NewButton("Cancel"))

	mainPanel.AddChild(buttonPanel)
	mainPanel.AddChild(NewButton("Help"))

	output := mainPanel.Render()
	t.Logf("UI output:\n%s", output)

	if !strings.Contains(output, "<button>Save</button>") {
		t.Error("Expected Save button")
	}
	if !strings.Contains(output, "class=\"panel\"") {
		t.Error("Expected panel div")
	}
}

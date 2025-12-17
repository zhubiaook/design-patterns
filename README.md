# GoF Design Patterns in Go

A comprehensive collection of all 23 Gang of Four (GoF) design patterns implemented in Go, following Go idioms and best practices.

## Overview

This repository demonstrates classic design patterns with practical, real-world examples in Go. Each pattern includes:
- **Detailed explanations** of characteristics, purpose, and benefits
- **Multiple examples** showing different use cases
- **References** to Go standard library usage
- **Comprehensive tests** to verify functionality

## Design Patterns

### Creational Patterns (5)

Creational patterns deal with object creation mechanisms, trying to create objects in a manner suitable to the situation.

| Pattern | Description | Example |
|---------|-------------|---------|
| [**Singleton**](creational/singleton/singleton.go) | Ensures a class has only one instance with global access | Database connections, configuration managers |
| [**Factory Method**](creational/factory_method/factory_method.go) | Defines interface for creating objects, letting subclasses decide which class to instantiate | Driver registration (`database/sql`) |
| [**Abstract Factory**](creational/abstract_factory/abstract_factory.go) | Creates families of related objects without specifying concrete classes | Cross-platform UI toolkits |
| [**Builder**](creational/builder/builder.go) | Separates complex object construction from representation | Query builders, functional options pattern |
| [**Prototype**](creational/prototype/prototype.go) | Creates new objects by copying existing instances | Object cloning, prototype cache |

### Structural Patterns (7)

Structural patterns explain how to assemble objects and classes into larger structures while keeping these structures flexible and efficient.

| Pattern | Description | Example |
|---------|-------------|---------|
| [**Adapter**](structural/adapter/adapter.go) | Converts interface of a class into another interface clients expect | `io.Reader`/`io.Writer` adapters |
| [**Bridge**](structural/bridge/bridge.go) | Separates abstraction from implementation so both can vary independently | Database abstraction (`database/sql`) |
| [**Composite**](structural/composite/composite.go) | Composes objects into tree structures to represent part-whole hierarchies | `http.Handler`, file systems |
| [**Decorator**](structural/decorator/decorator.go) | Adds responsibilities to objects dynamically | HTTP middleware chains |
| [**Facade**](structural/facade/facade.go) | Provides simplified interface to complex subsystem | `json.Marshal()`, `http.Get()` |
| [**Flyweight**](structural/flyweight/flyweight.go) | Shares common data among multiple objects to save memory | `sync.Pool`, connection pooling |
| [**Proxy**](structural/proxy/proxy.go) | Provides surrogate or placeholder for another object | Lazy loading, caching, access control |

### Behavioral Patterns (11)

Behavioral patterns are concerned with algorithms and the assignment of responsibilities between objects.

| Pattern | Description | Example |
|---------|-------------|---------|
| [**Chain of Responsibility**](behavioral/chain/chain.go) | Passes request along chain of handlers | HTTP middleware chains |
| [**Command**](behavioral/command/command.go) | Encapsulates request as an object | Undo/redo operations, transactions |
| [**Iterator**](behavioral/iterator/iterator.go) | Provides way to access elements sequentially | `bufio.Scanner`, channel iteration |
| [**Mediator**](behavioral/mediator/mediator.go) | Defines object that encapsulates how objects interact | Chat rooms, event buses |
| [**Memento**](behavioral/memento/memento.go) | Captures and externalizes object's internal state | Undo mechanisms, save states |
| [**Observer**](behavioral/observer/observer.go) | Defines one-to-many dependency between objects | Event systems, pub-sub patterns |
| [**State**](behavioral/state/state.go) | Allows object to alter behavior when internal state changes | TCP connections, workflows |
| [**Strategy**](behavioral/strategy/strategy.go) | Defines family of algorithms and makes them interchangeable | `sort.Interface`, payment methods |
| [**Template Method**](behavioral/template_method/template_method.go) | Defines skeleton of algorithm, deferring steps to subclasses | Data parsers, test frameworks |
| [**Visitor**](behavioral/visitor/visitor.go) | Represents operation to be performed on elements | AST traversal (`go/ast`) |
| [**Interpreter**](behavioral/interpreter/interpreter.go) | Defines representation for grammar and interpreter | Expression evaluators, DSLs |

## Project Structure

```
design-patterns/
├── creational/
│   ├── singleton/
│   ├── factory_method/
│   ├── abstract_factory/
│   ├── builder/
│   └── prototype/
├── structural/
│   ├── adapter/
│   ├── bridge/
│   ├── composite/
│   ├── decorator/
│   ├── facade/
│   ├── flyweight/
│   └── proxy/
├── behavioral/
│   ├── chain/
│   ├── command/
│   ├── iterator/
│   ├── mediator/
│   ├── memento/
│   ├── observer/
│   ├── state/
│   ├── strategy/
│   ├── template_method/
│   ├── visitor/
│   └── interpreter/
└── go.mod
```

Each pattern directory contains:
- `<pattern>.go` - Pattern implementation with detailed comments
- `<pattern>_test.go` - Comprehensive unit tests

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Building

```bash
# Build all patterns
go build ./...
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests for specific pattern
go test ./creational/singleton/
go test ./structural/decorator/
go test ./behavioral/observer/

# Run tests with verbose output
go test -v ./...
```

## Key Features

### 🎯 Go Idiomatic

All patterns follow Go best practices:
- Interfaces over inheritance
- Composition over inheritance
- Functional options pattern
- Channel-based concurrency
- Error handling

### 📚 Real-World References

Each pattern references actual usage in:
- Go standard library (`io`, `net/http`, `database/sql`, `sync`, etc.)
- Popular Go projects (gRPC, Gin, Echo, Chi)
- Production-ready code patterns

### ✅ Fully Tested

- Comprehensive test coverage
- Thread-safety verification where applicable
- Real-world usage scenarios

### 📖 Well Documented

- English comments throughout
- CHARACTERISTICS: What defines the pattern
- PURPOSE: When to use it
- BENEFITS: What you gain

## Pattern Selection Guide

**Need to create objects?** → Creational Patterns
- One instance globally? → **Singleton**
- Plugin system? → **Factory Method**
- Families of related objects? → **Abstract Factory**
- Many optional parameters? → **Builder**
- Clone expensive objects? → **Prototype**

**Need to structure code?** → Structural Patterns
- Incompatible interfaces? → **Adapter**
- Separate interface from implementation? → **Bridge**
- Tree structures? → **Composite**
- Add functionality dynamically? → **Decorator**
- Simplify complex subsystem? → **Facade**
- Many similar objects? → **Flyweight**
- Control access or add caching? → **Proxy**

**Need to manage behavior?** → Behavioral Patterns
- Pass request through chain? → **Chain of Responsibility**
- Parameterize operations/undo? → **Command**
- Traverse collection? → **Iterator**
- Coordinate object interactions? → **Mediator**
- Save/restore state? → **Memento**
- Notify multiple objects? → **Observer**
- Behavior depends on state? → **State**
- Interchangeable algorithms? → **Strategy**
- Algorithm with customizable steps? → **Template Method**
- Operations on object structure? → **Visitor**
- Interpret language grammar? → **Interpreter**

## References

- **Design Patterns: Elements of Reusable Object-Oriented Software** by Gang of Four
- [Go Documentation](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- Go standard library source code

## License

This project is for educational purposes, demonstrating design pattern implementations in Go.

---

**Note**: These implementations prioritize clarity and educational value. Production code may require additional error handling, logging, and optimizations based on specific requirements.

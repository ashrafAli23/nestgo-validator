# Contributing to NestGo Validator

Thank you for your interest in contributing!

## Getting Started

1. Fork and clone the repository
2. Install dependencies: `go mod download`
3. Run tests: `go test -v ./...`
4. Make your changes
5. Submit a pull request

## Development

### Prerequisites

- Go 1.23 or later

### Project Structure

```
nestgo-validator/
  validator.go      # Core Validator type, Validate(), struct metadata cache
  transformer.go    # Transform(), transform pipeline cache
  transforms.go     # Built-in transform functions (trim, lowercase, etc.)
  errors.go         # ValidationError, FieldError types
  doc.go            # Package documentation
  example_test.go   # Testable examples for pkg.go.dev
```

### Key Design Principles

1. **Standalone** — zero dependency on NestGo core. Must work with any Go project.
2. **Wrap, don't replace** — delegates to go-playground/validator for the actual rules. Custom logic is only for message resolution and transforms.
3. **Cache aggressively** — struct metadata and transform pipelines are computed once per type via `sync.Map`.
4. **Thread-safe** — global validator uses `atomic.Pointer`, message maps use `sync.RWMutex`.

### How to Add a Built-in Transform

1. Add the function to `transforms.go` following the `TransformFunc` signature
2. Register it in the `builtinTransforms` map
3. Add a testable example to `example_test.go`
4. Document it in the README's "Built-in Transforms" table

### How to Add a Default Message

1. Add a `case` to the `defaultMessage()` switch in `validator.go`
2. Use the field name from `fe.Field()` in the message format

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`)
- Keep comments minimal — code should be self-documenting
- Use Go doc format for exported symbols
- All example tests must have `// Output:` comments and pass

## Submitting Changes

1. Create a feature branch from `main`
2. Write clear commit messages
3. Ensure `go test -v ./...` passes (including example tests)
4. Ensure `go vet ./...` passes
5. Open a PR with a description of what changed and why

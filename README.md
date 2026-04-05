<p align="center">
  <h1 align="center">NestGo Validator</h1>
  <p align="center">Struct validation and transformation for Go, inspired by NestJS class-validator/class-transformer.</p>
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/ashrafAli23/nestgo-validator"><img src="https://pkg.go.dev/badge/github.com/ashrafAli23/nestgo-validator.svg" alt="Go Reference"></a>
  <a href="https://goreportcard.com/report/github.com/ashrafAli23/nestgo-validator"><img src="https://goreportcard.com/badge/github.com/ashrafAli23/nestgo-validator" alt="Go Report Card"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License"></a>
</p>

---

Wraps [go-playground/validator/v10](https://github.com/go-playground/validator) with structured error messages, per-field custom messages via struct tags, and a transform pipeline that sanitizes input before validation.

**Standalone** — no dependency on NestGo core. Use it with any Go project.

## Install

```bash
go get github.com/ashrafAli23/nestgo-validator
```

## Quick Start

### Validation

```go
package main

import (
    "fmt"
    validator "github.com/ashrafAli23/nestgo-validator"
)

type CreateUserDTO struct {
    Name  string `json:"name"  validate:"required,min=2"  message:"required=Name is required,min=Name too short"`
    Email string `json:"email" validate:"required,email"  message:"email=Must be a valid email"`
    Age   int    `json:"age"   validate:"gte=18,lte=120"`
}

func main() {
    dto := &CreateUserDTO{Name: "", Email: "bad", Age: 10}

    err := validator.Validate(dto)
    if err != nil {
        ve := err.(*validator.ValidationError)
        for _, fe := range ve.Errors {
            fmt.Printf("%s: %s\n", fe.Field, fe.Message)
        }
    }
    // name: Name is required
    // email: Must be a valid email
    // age: Age must be greater than or equal to 18
}
```

### Transformation

```go
type SignupDTO struct {
    Name  string `json:"name"  transform:"trim,title"`
    Email string `json:"email" transform:"trim,lowercase"`
    Role  string `json:"role"  transform:"default=user"`
}

dto := &SignupDTO{Name: "  john doe  ", Email: "  JOHN@GMAIL.COM  "}
validator.Transform(dto)
// dto.Name == "John Doe"
// dto.Email == "john@gmail.com"
// dto.Role == "user"
```

### Transform + Validate

```go
type LoginDTO struct {
    Email    string `json:"email"    transform:"trim,lowercase" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

dto := &LoginDTO{Email: "  USER@TEST.COM  ", Password: "secret123"}
validator.Transform(dto)
err := validator.Validate(dto)
```

## Struct Tags

### `validate` Tag

Standard [go-playground/validator](https://pkg.go.dev/github.com/go-playground/validator/v10) syntax:

```go
type Example struct {
    Name     string `validate:"required,min=2,max=100"`
    Email    string `validate:"required,email"`
    Age      int    `validate:"gte=0,lte=130"`
    Role     string `validate:"oneof=admin user guest"`
    Website  string `validate:"omitempty,url"`
    Password string `validate:"required,min=8"`
}
```

### `message` Tag

Custom error messages per field per rule:

```go
type Example struct {
    Name  string `validate:"required,min=2" message:"required=Name cannot be empty,min=Name is too short"`
    Email string `validate:"required,email" message:"required=Email is required,email=Invalid email format"`
}
```

Format: `message:"rule1=Message 1,rule2=Message 2"`

### `transform` Tag

Transformation pipeline (runs left to right):

```go
type Example struct {
    Name     string `transform:"trim,title"`           // "  john doe  " → "John Doe"
    Email    string `transform:"trim,lowercase"`        // "  FOO@BAR.COM  " → "foo@bar.com"
    Username string `transform:"trim,lowercase,snake"`  // "  John Doe  " → "john_doe"
    Role     string `transform:"default=user"`           // "" → "user"
    Code     string `transform:"trim,uppercase"`         // "  abc  " → "ABC"
}
```

## Message Priority

Error messages resolve in this order (first match wins):

1. **Per-field `message` tag** — `message:"required=Name is required"`
2. **Global RegisterMessage** — `v.RegisterMessage("required", "this field cannot be empty")`
3. **Auto-generated default** — `"Name is required"` (uses field name + rule)

## Built-in Transforms

| Transform | Description | Example |
|-----------|-------------|---------|
| `trim` | Remove leading/trailing whitespace | `"  hello  "` → `"hello"` |
| `lowercase` | Convert to lowercase | `"HELLO"` → `"hello"` |
| `uppercase` | Convert to uppercase | `"hello"` → `"HELLO"` |
| `title` | Title case each word | `"hello world"` → `"Hello World"` |
| `snake` | Convert to snake_case | `"camelCase"` → `"camel_case"` |
| `camel` | Convert to camelCase | `"snake_case"` → `"snakeCase"` |
| `default` | Set default if empty | `""` with `default=user` → `"user"` |

## Custom Validation Rules

```go
v := validator.New()

v.RegisterRule("phone", func(fl validator.FieldLevel) bool {
    matched, _ := regexp.MatchString(`^\+?[0-9]{10,15}$`, fl.Field().String())
    return matched
}, "must be a valid phone number")

type ContactDTO struct {
    Phone string `json:"phone" validate:"required,phone"`
}
```

## Custom Transforms

```go
validator.RegisterTransform("mask", func(value interface{}, param string) (interface{}, error) {
    s, ok := value.(string)
    if !ok || len(s) < 4 {
        return value, nil
    }
    return s[:2] + "****" + s[len(s)-2:], nil
})

type CardDTO struct {
    Number string `json:"number" transform:"mask"`
}

dto := &CardDTO{Number: "4111111111111111"}
validator.Transform(dto)
// dto.Number == "41****11"
```

## Structured Errors

Validation errors are returned as `*ValidationError`, which implements `error`:

```go
err := validator.Validate(dto)
if err != nil {
    ve := err.(*ValidationError)

    // Iterate all errors
    for _, fe := range ve.Errors {
        fmt.Println(fe.Field, fe.Rule, fe.Message)
    }

    // Get errors for a specific field
    emailErrors := ve.FieldErrors("email")

    // Check if there are errors
    if ve.HasErrors() {
        // ...
    }
}
```

Each `FieldError` contains:

| Field | Type | Description |
|-------|------|-------------|
| `Field` | `string` | JSON field name (from `json` tag, or struct field name) |
| `Rule` | `string` | Validation rule that failed (e.g. `"required"`, `"email"`) |
| `Param` | `string` | Rule parameter (e.g. `"2"` from `min=2`) |
| `Message` | `string` | Human-readable error message |
| `Value` | `interface{}` | The actual value that failed validation |

## Global vs Instance

```go
// Global validator (lazy-initialized, thread-safe)
validator.Validate(dto)
validator.Transform(dto)

// Custom instance
v := validator.New()
v.RegisterMessage("required", "cannot be blank")
v.Validate(dto)

// Replace the global instance
validator.SetGlobal(v)
```

## Integration with NestGo

Implement `core.Validatable` on your DTOs to get automatic validation in NestGo's pipe system:

```go
func (d *CreateUserDTO) Validate() error {
    return validator.Validate(d)
}
```

No changes to NestGo core required — users who prefer a different validation library can implement `Validate()` with any package.

## Performance

| Optimization | Technique |
|-------------|-----------|
| Struct metadata cache | `sync.Map` — JSON names and message tags computed once per type |
| Transform pipeline cache | `sync.Map` — function pointers pre-resolved on first use |
| Global validator | `atomic.Pointer` — data-race-free concurrent reads |
| Cache invalidation | `RegisterTransform()` clears the cache so new transforms take effect |

## Compatibility

| Dependency | Version |
|-----------|---------|
| Go | 1.23+ |
| go-playground/validator | v10.x |

## API Reference

Full documentation on [pkg.go.dev](https://pkg.go.dev/github.com/ashrafAli23/nestgo-validator).

### Core Functions

- **`Validate(v interface{}) error`** — validate using the global instance
- **`Transform(v interface{}) error`** — transform using struct tags
- **`New() *Validator`** — create a new validator instance
- **`Global() *Validator`** — get the global instance (lazy-init)
- **`SetGlobal(v *Validator)`** — replace the global instance
- **`RegisterTransform(name string, fn TransformFunc)`** — register a custom transform

### Validator Methods

- **`Validate(v interface{}) error`** — validate a struct
- **`RegisterRule(tag string, fn Func, defaultMsg string) error`** — register a custom rule
- **`RegisterMessage(tag string, msg string)`** — set a global message override
- **`Underlying() *validator.Validate`** — access the raw go-playground instance

## Related Packages

| Package | Description |
|---------|-------------|
| [nestgo](https://github.com/ashrafAli23/nestgo) | Core framework (interfaces, middleware, DI) |
| [nestgo-gin-adapter](https://github.com/ashrafAli23/nestgo-gin-adapter) | Gin adapter |
| [nestgo-fiber-adapter](https://github.com/ashrafAli23/nestgo-fiber-adapter) | Fiber v3 adapter |

## License

[MIT](LICENSE)

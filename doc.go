// Package validator provides struct validation and transformation for Go,
// inspired by NestJS class-validator and class-transformer.
//
// It wraps [go-playground/validator/v10] with structured error messages,
// per-field custom messages via struct tags, and a transform pipeline that
// sanitizes input before validation.
//
// This package is **standalone** — it has no dependency on NestGo core.
// Use it with any Go project, or integrate it with NestGo's [core.Validatable]
// interface for automatic request validation.
//
// # Install
//
//	go get github.com/ashrafAli23/nestgo-validator
//
// # Validation
//
// Use the `validate` struct tag (go-playground/validator syntax) and the
// optional `message` tag for custom error messages:
//
//	type CreateUserDTO struct {
//	    Name  string `json:"name"  validate:"required,min=2"  message:"required=Name is required,min=Name too short"`
//	    Email string `json:"email" validate:"required,email"  message:"email=Must be a valid email"`
//	    Age   int    `json:"age"   validate:"gte=18,lte=120"`
//	}
//
//	dto := &CreateUserDTO{Name: "", Email: "bad"}
//	err := validator.Validate(dto)
//	if err != nil {
//	    ve := err.(*validator.ValidationError)
//	    for _, fe := range ve.Errors {
//	        fmt.Printf("%s: %s\n", fe.Field, fe.Message)
//	    }
//	}
//
// # Message Priority
//
// Error messages are resolved in this order:
//
//  1. Per-field `message` struct tag (highest priority)
//  2. Global [Validator.RegisterMessage] overrides
//  3. Auto-generated default (e.g. "name is required")
//
// # Transformation
//
// Use the `transform` tag to sanitize fields before validation:
//
//	type SignupDTO struct {
//	    Name  string `json:"name"  transform:"trim,title"`
//	    Email string `json:"email" transform:"trim,lowercase"`
//	    Role  string `json:"role"  transform:"default=user"`
//	}
//
//	dto := &SignupDTO{Name: "  john doe  ", Email: "  JOHN@GMAIL.COM  "}
//	validator.Transform(dto)
//	// dto.Name == "John Doe", dto.Email == "john@gmail.com", dto.Role == "user"
//
// Built-in transforms: trim, lowercase, uppercase, title, snake, camel, default.
// Register custom transforms with [RegisterTransform].
//
// # Performance
//
// Both validation and transformation use aggressive caching:
//
//   - Struct metadata (JSON names, parsed message tags) is computed once per type
//     and cached in a [sync.Map] — subsequent [Validator.Validate] calls skip all
//     reflection and tag parsing.
//   - Transform pipelines are pre-resolved on first use — function pointers and
//     parameters are cached, so subsequent [Transform] calls are direct function
//     invocations with zero map lookups or string splitting.
//   - The global validator uses [atomic.Pointer] for data-race-free reads.
//
// # Integration with NestGo
//
// To use with NestGo's automatic request validation, implement [core.Validatable]
// on your DTOs:
//
//	func (d *CreateUserDTO) Validate() error {
//	    return validator.Validate(d)
//	}
//
// NestGo's pipe system calls Validate() automatically — no changes to core
// interfaces required. Users who prefer a different validation library can
// implement Validate() with any package.
//
// # Custom Rules
//
// Register custom validation rules with [Validator.RegisterRule]:
//
//	v := validator.New()
//	v.RegisterRule("phone", func(fl validator.FieldLevel) bool {
//	    matched, _ := regexp.MatchString(`^\+?[0-9]{10,15}$`, fl.Field().String())
//	    return matched
//	}, "must be a valid phone number")
//
// # Custom Transforms
//
// Register custom transforms with [RegisterTransform]:
//
//	validator.RegisterTransform("mask", func(value interface{}, param string) (interface{}, error) {
//	    s, ok := value.(string)
//	    if !ok || len(s) < 4 {
//	        return value, nil
//	    }
//	    return s[:2] + "****" + s[len(s)-2:], nil
//	})
//
// [go-playground/validator/v10]: https://github.com/go-playground/validator
package validator

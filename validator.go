package validator

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	playgroundValidator "github.com/go-playground/validator/v10"
)

// fieldMeta holds cached metadata for a single struct field.
type fieldMeta struct {
	jsonName string            // resolved JSON field name
	messages map[string]string // rule → custom message from `message` tag
}

// structMeta holds cached metadata for a struct type.
type structMeta struct {
	fields map[string]*fieldMeta // structFieldName → fieldMeta
}

// Validator wraps go-playground/validator/v10 with custom error message support.
type Validator struct {
	v *playgroundValidator.Validate

	mu             sync.RWMutex
	globalMessages map[string]string // rule → default message override

	// struct metadata cache — computed once per struct type, used on every Validate() call
	metaCache sync.Map // reflect.Type → *structMeta
}

// global instance — uses atomic.Pointer for data-race-free reads/writes.
var globalValidator atomic.Pointer[Validator]

// New creates a new Validator instance.
func New() *Validator {
	return &Validator{
		v:              playgroundValidator.New(playgroundValidator.WithRequiredStructEnabled()),
		globalMessages: make(map[string]string),
	}
}

// Global returns the global validator instance (lazy-initialized).
// Uses atomic.Pointer for data-race-free concurrent access.
func Global() *Validator {
	if v := globalValidator.Load(); v != nil {
		return v
	}
	// First call — initialize. CompareAndSwap ensures only one wins.
	v := New()
	if globalValidator.CompareAndSwap(nil, v) {
		return v
	}
	// Another goroutine won the race — use theirs.
	return globalValidator.Load()
}

// SetGlobal replaces the global validator instance.
// Safe to call concurrently with Global().
func SetGlobal(v *Validator) {
	globalValidator.Store(v)
}

// Validate validates a struct using the global validator.
// Reads `validate` tag for rules and `message` tag for custom error messages.
func Validate(v interface{}) error {
	return Global().Validate(v)
}

// Validate validates a struct using this validator instance.
func (val *Validator) Validate(v interface{}) error {
	err := val.v.Struct(v)
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(playgroundValidator.ValidationErrors)
	if !ok {
		return err
	}

	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	meta := val.getStructMeta(t)
	result := &ValidationError{}

	for _, fe := range validationErrors {
		fm := meta.fields[fe.StructField()]
		fieldError := FieldError{
			Rule:  fe.Tag(),
			Param: fe.Param(),
			Value: fe.Value(),
		}
		if fm != nil {
			fieldError.Field = fm.jsonName
			fieldError.Message = val.resolveMessageCached(fm, fe)
		} else {
			// Nested/embedded struct fields may not be in the top-level cache.
			// Fall back to the validator's field name and default message.
			fieldError.Field = fe.Field()
			fieldError.Message = defaultMessage(fe)
		}
		result.Errors = append(result.Errors, fieldError)
	}

	return result
}

// getStructMeta returns cached metadata for a struct type, computing it on first access.
func (val *Validator) getStructMeta(t reflect.Type) *structMeta {
	if cached, ok := val.metaCache.Load(t); ok {
		return cached.(*structMeta)
	}

	meta := &structMeta{
		fields: make(map[string]*fieldMeta, t.NumField()),
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fm := &fieldMeta{
			jsonName: resolveJSONName(field),
			messages: parseMessageTag(field.Tag.Get("message")),
		}
		meta.fields[field.Name] = fm
	}

	val.metaCache.Store(t, meta)
	return meta
}

// RegisterRule registers a custom validation rule.
//
//	v := validator.New()
//	v.RegisterRule("phone", func(fl validator.FieldLevel) bool {
//	    matched, _ := regexp.MatchString(`^\+?[0-9]{10,15}$`, fl.Field().String())
//	    return matched
//	}, "must be a valid phone number")
func (val *Validator) RegisterRule(tag string, fn playgroundValidator.Func, defaultMsg string) error {
	if err := val.v.RegisterValidation(tag, fn); err != nil {
		return err
	}
	if defaultMsg != "" {
		val.mu.Lock()
		val.globalMessages[tag] = defaultMsg
		val.mu.Unlock()
	}
	return nil
}

// RegisterMessage sets a global default message for a built-in or custom rule.
// This is overridden by per-field `message` tags.
//
//	v.RegisterMessage("required", "This field cannot be empty")
//	v.RegisterMessage("email", "Please provide a valid email")
func (val *Validator) RegisterMessage(tag string, msg string) {
	val.mu.Lock()
	val.globalMessages[tag] = msg
	val.mu.Unlock()
}

// Underlying returns the raw go-playground/validator instance for advanced usage.
func (val *Validator) Underlying() *playgroundValidator.Validate {
	return val.v
}

// resolveMessageCached determines the error message using cached field metadata.
// Priority: 1. message tag  2. RegisterMessage()  3. auto-generated default
func (val *Validator) resolveMessageCached(fm *fieldMeta, fe playgroundValidator.FieldError) string {
	// 1. Check cached message tag
	if msg, ok := fm.messages[fe.Tag()]; ok {
		return msg
	}

	// 2. Check global registered messages
	val.mu.RLock()
	if msg, ok := val.globalMessages[fe.Tag()]; ok {
		val.mu.RUnlock()
		return msg
	}
	val.mu.RUnlock()

	// 3. Auto-generate a default message
	return defaultMessage(fe)
}

// parseMessageTag parses a `message` struct tag into a rule→message map.
// Tag format: message:"required=Name is required,min=Name too short"
// Computed once per struct type and cached.
func parseMessageTag(tag string) map[string]string {
	if tag == "" {
		return nil
	}
	msgs := make(map[string]string)
	for _, part := range strings.Split(tag, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			msgs[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	return msgs
}

// resolveJSONName extracts the JSON field name from a struct field's json tag.
// Computed once per struct type and cached.
func resolveJSONName(field reflect.StructField) string {
	jsonTag := field.Tag.Get("json")
	if jsonTag == "" || jsonTag == "-" {
		return field.Name
	}
	name := strings.Split(jsonTag, ",")[0]
	if name == "" {
		return field.Name
	}
	return name
}

// defaultMessage generates a human-readable message from the validation error.
func defaultMessage(fe playgroundValidator.FieldError) string {
	field := fe.Field()

	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
		}
		return fmt.Sprintf("%s must be at least %s", field, fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
		}
		return fmt.Sprintf("%s must be at most %s", field, fe.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", field, fe.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, fe.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, fe.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, fe.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, fe.Param())
	case "eq":
		return fmt.Sprintf("%s must be equal to %s", field, fe.Param())
	case "ne":
		return fmt.Sprintf("%s must not be equal to %s", field, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, fe.Param())
	case "alpha":
		return fmt.Sprintf("%s must contain only letters", field)
	case "alphanum":
		return fmt.Sprintf("%s must contain only letters and numbers", field)
	case "numeric":
		return fmt.Sprintf("%s must be numeric", field)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "ip":
		return fmt.Sprintf("%s must be a valid IP address", field)
	case "contains":
		return fmt.Sprintf("%s must contain '%s'", field, fe.Param())
	case "startswith":
		return fmt.Sprintf("%s must start with '%s'", field, fe.Param())
	case "endswith":
		return fmt.Sprintf("%s must end with '%s'", field, fe.Param())
	case "json":
		return fmt.Sprintf("%s must be valid JSON", field)
	case "jwt":
		return fmt.Sprintf("%s must be a valid JWT", field)
	case "base64":
		return fmt.Sprintf("%s must be valid base64", field)
	case "datetime":
		return fmt.Sprintf("%s must match format %s", field, fe.Param())
	case "boolean":
		return fmt.Sprintf("%s must be a boolean", field)
	case "lowercase":
		return fmt.Sprintf("%s must be lowercase", field)
	case "uppercase":
		return fmt.Sprintf("%s must be uppercase", field)
	case "ascii":
		return fmt.Sprintf("%s must contain only ASCII characters", field)
	case "e164":
		return fmt.Sprintf("%s must be a valid E.164 phone number", field)
	default:
		if fe.Param() != "" {
			return fmt.Sprintf("%s failed validation on '%s' with parameter '%s'", field, fe.Tag(), fe.Param())
		}
		return fmt.Sprintf("%s failed validation on '%s'", field, fe.Tag())
	}
}

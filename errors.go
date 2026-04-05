package validator

import (
	"fmt"
	"strings"
)

// ValidationError holds all field validation failures.
// Implements the error interface.
type ValidationError struct {
	Errors []FieldError `json:"errors"`
}

// FieldError describes a single field validation failure.
type FieldError struct {
	Field   string      `json:"field"`
	Rule    string      `json:"rule"`
	Param   string      `json:"param,omitempty"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

func (e *ValidationError) Error() string {
	if len(e.Errors) == 0 {
		return "validation failed"
	}
	msgs := make([]string, len(e.Errors))
	for i, fe := range e.Errors {
		msgs[i] = fmt.Sprintf("%s: %s", fe.Field, fe.Message)
	}
	return fmt.Sprintf("validation failed: %s", strings.Join(msgs, "; "))
}

// HasErrors returns true if there are any validation errors.
func (e *ValidationError) HasErrors() bool {
	return len(e.Errors) > 0
}

// FieldErrors returns errors for a specific field.
func (e *ValidationError) FieldErrors(field string) []FieldError {
	var result []FieldError
	for _, fe := range e.Errors {
		if fe.Field == field {
			result = append(result, fe)
		}
	}
	return result
}

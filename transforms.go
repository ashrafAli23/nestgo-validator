package validator

import (
	"strings"
	"unicode"
)

// Built-in transform functions.
// Each takes a string value and an optional parameter, returns the transformed value.
var builtinTransforms = map[string]TransformFunc{
	"trim":      transformTrim,
	"lowercase": transformLowercase,
	"uppercase": transformUppercase,
	"title":     transformTitle,
	"snake":     transformSnakeCase,
	"camel":     transformCamelCase,
	"default":   transformDefault,
}

func transformTrim(value interface{}, _ string) (interface{}, error) {
	if s, ok := value.(string); ok {
		return strings.TrimSpace(s), nil
	}
	return value, nil
}

func transformLowercase(value interface{}, _ string) (interface{}, error) {
	if s, ok := value.(string); ok {
		return strings.ToLower(s), nil
	}
	return value, nil
}

func transformUppercase(value interface{}, _ string) (interface{}, error) {
	if s, ok := value.(string); ok {
		return strings.ToUpper(s), nil
	}
	return value, nil
}

func transformTitle(value interface{}, _ string) (interface{}, error) {
	if s, ok := value.(string); ok {
		words := strings.Fields(s)
		for i, w := range words {
			if len(w) > 0 {
				words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
			}
		}
		return strings.Join(words, " "), nil
	}
	return value, nil
}

func transformSnakeCase(value interface{}, _ string) (interface{}, error) {
	if s, ok := value.(string); ok {
		return toSnakeCase(s), nil
	}
	return value, nil
}

func transformCamelCase(value interface{}, _ string) (interface{}, error) {
	if s, ok := value.(string); ok {
		return toCamelCase(s), nil
	}
	return value, nil
}

// transformDefault sets the value to param if the current value is the zero value.
func transformDefault(value interface{}, param string) (interface{}, error) {
	if s, ok := value.(string); ok {
		if s == "" {
			return param, nil
		}
	}
	return value, nil
}

// toSnakeCase converts "CamelCase" or "camelCase" to "camel_case".
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				result.WriteRune('_')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// toCamelCase converts "snake_case" or "kebab-case" to "camelCase".
func toCamelCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	var result strings.Builder
	for i, part := range parts {
		if len(part) == 0 {
			continue
		}
		if i == 0 {
			result.WriteString(strings.ToLower(part))
		} else {
			result.WriteString(strings.ToUpper(part[:1]) + strings.ToLower(part[1:]))
		}
	}
	return result.String()
}

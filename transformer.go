package validator

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// TransformFunc transforms a field value.
// value is the current field value, param is the transform parameter (e.g. "user" from "default=user").
type TransformFunc func(value interface{}, param string) (interface{}, error)

// resolvedTransform is a pre-resolved transform entry with direct function pointer.
type resolvedTransform struct {
	fn    TransformFunc
	param string
}

// transformMeta holds pre-resolved transform pipelines for each field.
type transformMeta struct {
	fieldIndex int
	pipeline   []resolvedTransform
}

var (
	customTransforms   = make(map[string]TransformFunc)
	customTransformsMu sync.RWMutex

	// transformCache stores pre-resolved transform pipelines per struct type.
	transformCache sync.Map // reflect.Type → []transformMeta
)

// RegisterTransform registers a custom transform function.
//
//	validator.RegisterTransform("mask", func(value interface{}, param string) (interface{}, error) {
//	    s, ok := value.(string)
//	    if !ok || len(s) < 4 {
//	        return value, nil
//	    }
//	    return s[:2] + "****" + s[len(s)-2:], nil
//	})
//
//	type CardDTO struct {
//	    Number string `json:"number" transform:"mask"`
//	}
// RegisterTransform registers a custom transform function.
// Clears the transform cache so that newly registered transforms take effect
// for all struct types, including those already seen.
//
// All custom transforms should be registered at startup before handling requests.
func RegisterTransform(name string, fn TransformFunc) {
	customTransformsMu.Lock()
	customTransforms[name] = fn
	customTransformsMu.Unlock()

	// Clear cached pipelines so they're re-resolved with the new transform.
	transformCache = sync.Map{}
}

// Transform applies transformations to struct fields based on the `transform` tag.
// The struct must be passed as a pointer.
//
// Transform pipelines are resolved and cached on the first call per struct type.
// Subsequent calls skip all tag parsing, map lookups, and string splitting —
// just direct function calls on pre-resolved pipelines.
//
//	type SignupDTO struct {
//	    Name  string `transform:"trim"`
//	    Email string `transform:"trim,lowercase"`
//	    Role  string `transform:"default=user"`
//	}
//
//	dto := &SignupDTO{Name: "  John  ", Email: "  JOHN@GMAIL.COM  "}
//	validator.Transform(dto)
//	// dto.Name == "John", dto.Email == "john@gmail.com", dto.Role == "user"
func Transform(v interface{}) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("validator.Transform: expected non-nil pointer, got %T", v)
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return fmt.Errorf("validator.Transform: expected pointer to struct, got pointer to %s", rv.Kind())
	}

	t := rv.Type()
	metas := getTransformMeta(t)

	for _, meta := range metas {
		fv := rv.Field(meta.fieldIndex)
		for _, tr := range meta.pipeline {
			result, err := tr.fn(fv.Interface(), tr.param)
			if err != nil {
				return fmt.Errorf("transform on field index %d: %w", meta.fieldIndex, err)
			}
			resultVal := reflect.ValueOf(result)
			if resultVal.Type().AssignableTo(fv.Type()) {
				fv.Set(resultVal)
			}
		}
	}
	return nil
}

// getTransformMeta returns the cached transform pipeline for a struct type,
// building it on first access.
func getTransformMeta(t reflect.Type) []transformMeta {
	if cached, ok := transformCache.Load(t); ok {
		return cached.([]transformMeta)
	}

	var metas []transformMeta
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("transform")
		if tag == "" {
			continue
		}
		if !field.IsExported() {
			continue
		}

		entries := parseTransformTag(tag)
		var pipeline []resolvedTransform
		for _, entry := range entries {
			fn := lookupTransform(entry.name)
			if fn != nil {
				pipeline = append(pipeline, resolvedTransform{fn: fn, param: entry.param})
			}
		}
		if len(pipeline) > 0 {
			metas = append(metas, transformMeta{fieldIndex: i, pipeline: pipeline})
		}
	}

	transformCache.Store(t, metas)
	return metas
}

type transformEntry struct {
	name  string
	param string
}

// parseTransformTag parses "trim,lowercase,default=user" into entries.
func parseTransformTag(tag string) []transformEntry {
	parts := strings.Split(tag, ",")
	entries := make([]transformEntry, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		entry := transformEntry{name: kv[0]}
		if len(kv) == 2 {
			entry.param = kv[1]
		}
		entries = append(entries, entry)
	}
	return entries
}

func lookupTransform(name string) TransformFunc {
	// Check built-ins first
	if fn, ok := builtinTransforms[name]; ok {
		return fn
	}
	// Check custom
	customTransformsMu.RLock()
	fn := customTransforms[name]
	customTransformsMu.RUnlock()
	return fn
}

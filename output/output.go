// Package output models the output component of a prompt: the structural
// constraints placed on a model response, and the structural distance between
// those constraints and a candidate response.
//
// An OutputSpec selects a Format and carries the constraint it needs: a JSON
// Schema (FormatSchema), a grammar name (FormatGrammar), or a token ceiling
// (MaxTokens). StructDist projects the specification and a response onto a
// scalar in [0, 1] — the component loss L_O of the prompt math — which is 0.0
// when the response satisfies the specification and 1.0 when it does not.
//
// The Schema type implements a small, dependency-free subset of JSON Schema
// sufficient to bind a model response to a shape: the type, enum, const,
// properties, required, items and additionalProperties keywords. Keywords
// outside this subset are ignored.
package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
)

// Format identifies how a response is constrained. The zero value FormatUnknown
// is not a real format; it imposes no constraint.
type Format int

const (
	// FormatUnknown is the zero value; it imposes no structural constraint.
	FormatUnknown Format = iota
	// FormatText represents free-form text with no structural constraint.
	FormatText
	// FormatJSON requires the response to be a single well-formed JSON value.
	FormatJSON
	// FormatSchema requires the response to satisfy the Schema JSON Schema.
	FormatSchema
	// FormatGrammar names a grammar in Grammar; it is not enforced in v0.1.
	FormatGrammar
)

// String returns the canonical lower-case name of the format. FormatUnknown and
// any out-of-range value return "unknown".
func (f Format) String() string {
	switch f {
	case FormatText:
		return "text"
	case FormatJSON:
		return "json"
	case FormatSchema:
		return "schema"
	case FormatGrammar:
		return "grammar"
	default:
		return "unknown"
	}
}

// OutputSpec describes the structural constraints placed on a model response.
//
// It is a value type. When Schema is non-nil the Schema must not be mutated
// after construction, so that an OutputSpec stays safe for concurrent reads.
type OutputSpec struct {
	Format    Format  `json:"format"`
	Schema    *Schema `json:"schema,omitempty"`
	Grammar   string  `json:"grammar,omitempty"`
	MaxTokens int     `json:"max_tokens,omitempty"`
}

// StructDist returns the structural distance L_O between the specification and a
// candidate response, in [0, 1]: 0.0 when the response satisfies the
// specification, and 1.0 when it does not. It is the numeric projection the loss
// composition consumes.
func (o *OutputSpec) StructDist(response string) float64 {
	if o.Validate(response) != nil {
		return 1
	}
	return 0
}

// Validate reports whether response satisfies the constraints of the
// specification.
//
//   - FormatUnknown and FormatText impose no structure and accept every
//     response.
//   - FormatJSON requires a single well-formed JSON value, rejecting an empty
//     response and any trailing data after the value.
//   - FormatSchema requires a well-formed JSON value that also satisfies Schema;
//     it returns an error when Schema is nil.
//   - FormatGrammar is not enforced in v0.1 and accepts every response.
func (o *OutputSpec) Validate(response string) error {
	switch o.Format {
	case FormatJSON:
		_, err := decodeResponse(response)
		return err
	case FormatSchema:
		if o.Schema == nil {
			return errors.New("output: format is schema but no schema is set")
		}
		return o.Schema.ValidateJSON(response)
	default:
		return nil
	}
}

// Schema is a JSON Schema document used to constrain the shape of a model
// response. It stores the decoded document and is treated as immutable once
// constructed, so a Schema is safe for concurrent use.
//
// ParseSchema is the constructor. The zero value is an empty schema, which (like
// "{}") accepts every value; a nil *Schema is not.
type Schema struct {
	doc map[string]any
}

// ParseSchema decodes data as a JSON Schema document. It returns an error when
// data is not a single JSON object.
func ParseSchema(data []byte) (*Schema, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("output: parse schema: %w", err)
	}
	if doc == nil {
		return nil, errors.New("output: parse schema: schema must be a JSON object")
	}
	return &Schema{doc: doc}, nil
}

// ValidateJSON reports whether response is a single well-formed JSON value that
// satisfies the schema. It returns nil on success and a descriptive error naming
// the offending location otherwise.
func (s *Schema) ValidateJSON(response string) error {
	if s == nil {
		return errors.New("output: nil schema")
	}

	value, err := decodeResponse(response)
	if err != nil {
		return err
	}

	if err := validate(s.doc, value, "$"); err != nil {
		return fmt.Errorf("output: response does not satisfy schema: %w", err)
	}
	return nil
}

// MarshalJSON encodes the schema as its underlying JSON document.
func (s *Schema) MarshalJSON() ([]byte, error) {
	if s.doc == nil {
		return []byte("null"), nil
	}
	return json.Marshal(s.doc)
}

// UnmarshalJSON decodes a JSON object into the schema.
func (s *Schema) UnmarshalJSON(data []byte) error {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("output: unmarshal schema: %w", err)
	}
	s.doc = doc
	return nil
}

// decodeResponse parses response as a single JSON value. It returns an error
// when response is empty, malformed, or carries trailing data after the value.
func decodeResponse(response string) (any, error) {
	value, err := parseJSON(response)
	if err != nil {
		return nil, fmt.Errorf("output: response is not a single JSON value: %w", err)
	}
	return value, nil
}

// parseJSON decodes exactly one JSON value from data, rejecting trailing
// content.
func parseJSON(data string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(data))

	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, errors.New("trailing data after JSON value")
	}

	return value, nil
}

// validate checks value against schema at the given path, which is used to name
// the offending location in errors.
func validate(schema map[string]any, value any, path string) error {
	if len(schema) == 0 {
		return nil
	}

	if t, ok := schema["type"]; ok {
		if err := validateType(t, value, path); err != nil {
			return err
		}
	}
	if c, ok := schema["const"]; ok && !reflect.DeepEqual(c, value) {
		return fmt.Errorf("%s: value is not the required constant", path)
	}
	if allowed, ok := schema["enum"].([]any); ok && !inEnum(allowed, value) {
		return fmt.Errorf("%s: value is not one of the allowed values", path)
	}

	switch v := value.(type) {
	case map[string]any:
		return validateObject(schema, v, path)
	case []any:
		return validateArray(schema, v, path)
	default:
		return nil
	}
}

// validateType checks value against the schema's type keyword, which is either a
// single type name or a list of them.
func validateType(t, value any, path string) error {
	switch types := t.(type) {
	case string:
		if !typeMatches(types, value) {
			return fmt.Errorf("%s: want type %s", path, types)
		}
	case []any:
		for _, candidate := range types {
			name, ok := candidate.(string)
			if ok && typeMatches(name, value) {
				return nil
			}
		}
		return fmt.Errorf("%s: value does not match any allowed type", path)
	}
	return nil
}

// validateObject checks an object value against the required, properties and
// additionalProperties keywords.
func validateObject(schema, obj map[string]any, path string) error {
	props, _ := schema["properties"].(map[string]any)

	if required, ok := schema["required"].([]any); ok {
		for _, entry := range required {
			name, ok := entry.(string)
			if !ok {
				continue
			}
			if _, present := obj[name]; !present {
				return fmt.Errorf("%s: missing required property %q", path, name)
			}
		}
	}

	for name, subschema := range props {
		value, present := obj[name]
		if !present {
			continue
		}
		sub, ok := subschema.(map[string]any)
		if !ok {
			continue
		}
		if err := validate(sub, value, path+"."+name); err != nil {
			return err
		}
	}

	if additional, ok := schema["additionalProperties"].(bool); ok && !additional {
		for name := range obj {
			if _, defined := props[name]; !defined {
				return fmt.Errorf("%s: unexpected property %q", path, name)
			}
		}
	}

	return nil
}

// validateArray checks every element of arr against the items keyword.
func validateArray(schema map[string]any, arr []any, path string) error {
	items, ok := schema["items"].(map[string]any)
	if !ok {
		return nil
	}

	for i, value := range arr {
		if err := validate(items, value, fmt.Sprintf("%s[%d]", path, i)); err != nil {
			return err
		}
	}
	return nil
}

// inEnum reports whether value is deeply equal to one of the allowed values.
func inEnum(allowed []any, value any) bool {
	for _, candidate := range allowed {
		if reflect.DeepEqual(candidate, value) {
			return true
		}
	}
	return false
}

// typeMatches reports whether value is a JSON value of the named type.
func typeMatches(name string, value any) bool {
	switch name {
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "string":
		_, ok := value.(string)
		return ok
	case "number":
		_, ok := value.(float64)
		return ok
	case "integer":
		f, ok := value.(float64)
		return ok && f == math.Trunc(f)
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "null":
		return value == nil
	default:
		return false
	}
}

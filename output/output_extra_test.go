// This file extends the output component tests to the remaining branches of the
// JSON Schema subset validator: the nil-schema and zero-value Schema paths, the
// type-list and primitive-type keywords, and the lenient handling of malformed
// keywords (a non-string required entry, an absent declared property, a
// non-object subschema, and an items keyword that is not a schema).
package output_test

import (
	"encoding/json"
	"testing"

	"github.com/qi-lore/qi-prompt/output"
)

// TestValidateSchemaWithoutSchema pins that a FormatSchema spec with no schema
// cannot validate a response.
func TestValidateSchemaWithoutSchema(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatSchema}

	if err := spec.Validate(`{}`); err == nil {
		t.Error("Validate(schema format, nil schema) = nil, want an error")
	}
	if got := spec.StructDist(`{}`); got != 1 {
		t.Errorf("StructDist(schema format, nil schema) = %v, want 1.0", got)
	}
}

// TestNilSchemaValidateJSON pins that a nil *Schema reports an error rather than
// panicking.
func TestNilSchemaValidateJSON(t *testing.T) {
	var schema *output.Schema

	if err := schema.ValidateJSON(`{}`); err == nil {
		t.Error("(*Schema)(nil).ValidateJSON = nil, want an error")
	}
}

// TestSchemaZeroValueMarshalsNull pins that a Schema with no document (the zero
// value) marshals to JSON null.
func TestSchemaZeroValueMarshalsNull(t *testing.T) {
	schema := output.Schema{}

	data, err := json.Marshal(&schema)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if string(data) != "null" {
		t.Errorf("Marshal(&Schema{}) = %s, want null", data)
	}
}

// TestSchemaUnmarshalRejectsNonObject pins that unmarshalling a non-object into
// a Schema reports an error.
func TestSchemaUnmarshalRejectsNonObject(t *testing.T) {
	for _, doc := range []string{`[1,2]`, `42`, `"text"`} {
		var schema output.Schema
		if err := json.Unmarshal([]byte(doc), &schema); err == nil {
			t.Errorf("Unmarshal(%s) = nil, want an error", doc)
		}
	}
}

// TestEmptySchemaAcceptsEveryValue pins that the empty schema "{}" imposes no
// constraint and accepts every JSON value.
func TestEmptySchemaAcceptsEveryValue(t *testing.T) {
	schema := mustParse(t, `{}`)

	for _, response := range []string{`1`, `"x"`, `true`, `null`, `[1,2]`, `{"a":1}`} {
		if err := schema.ValidateJSON(response); err != nil {
			t.Errorf("empty schema rejected %q: %v", response, err)
		}
	}
}

// TestSchemaTypeList pins the "type" keyword when it is a list of type names:
// a value matching any listed type passes, and one matching none fails.
func TestSchemaTypeList(t *testing.T) {
	schema := mustParse(t, `{"type":["string","number"]}`)

	valid := []string{`"x"`, `3.5`, `0`}
	for _, response := range valid {
		if err := schema.ValidateJSON(response); err != nil {
			t.Errorf("type list rejected a matching value %q: %v", response, err)
		}
	}

	if err := schema.ValidateJSON(`true`); err == nil {
		t.Error("type list accepted a value matching no listed type")
	}
}

// TestSchemaPrimitiveTypes pins each primitive type keyword, including an
// unrecognised type name, which no value matches.
func TestSchemaPrimitiveTypes(t *testing.T) {
	tests := []struct {
		name     string
		schema   string
		response string
		wantErr  bool
	}{
		{"number matches", `{"type":"number"}`, `3.5`, false},
		{"number rejects string", `{"type":"number"}`, `"x"`, true},
		{"integer matches", `{"type":"integer"}`, `3`, false},
		{"integer rejects fraction", `{"type":"integer"}`, `3.5`, true},
		{"boolean matches", `{"type":"boolean"}`, `true`, false},
		{"boolean rejects number", `{"type":"boolean"}`, `1`, true},
		{"null matches", `{"type":"null"}`, `null`, false},
		{"null rejects zero", `{"type":"null"}`, `0`, true},
		{"unknown type name", `{"type":"widget"}`, `"x"`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := mustParse(t, tt.schema)
			err := schema.ValidateJSON(tt.response)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJSON(%q) error = %v, wantErr %v", tt.response, err, tt.wantErr)
			}
		})
	}
}

// TestSchemaObjectLenientKeywords pins validateObject's lenient handling of
// malformed keywords: a non-string required entry and a non-object subschema are
// ignored, and a declared but absent property is allowed when it is not required.
func TestSchemaObjectLenientKeywords(t *testing.T) {
	tests := []struct {
		name     string
		schema   string
		response string
	}{
		{"non-string required entry", `{"type":"object","required":[123]}`, `{}`},
		{"absent optional property", `{"type":"object","properties":{"a":{"type":"string"}}}`, `{}`},
		{"non-object subschema", `{"type":"object","properties":{"a":"not-a-schema"}}`, `{"a":1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := mustParse(t, tt.schema)
			if err := schema.ValidateJSON(tt.response); err != nil {
				t.Errorf("ValidateJSON(%q) = %v, want nil", tt.response, err)
			}
		})
	}
}

// TestSchemaArrayWithoutItemSchema pins that an array value with no object
// "items" schema is accepted element-wise unconditionally.
func TestSchemaArrayWithoutItemSchema(t *testing.T) {
	schema := mustParse(t, `{"type":"array","items":true}`)

	if err := schema.ValidateJSON(`[1,"x",null]`); err != nil {
		t.Errorf("ValidateJSON with a non-object items keyword = %v, want nil", err)
	}
}

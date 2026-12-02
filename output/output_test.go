// Package output_test verifies the output component: the OutputSpec record, the
// JSON Schema subset validator behind Schema, and the structural distance
// StructDist that implements acceptance scenario AS-2.
package output_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/qi-lore/qi-prompt/output"
)

// personSchema constrains an object with a required string "name" and a required
// integer "age", and forbids any other property.
const personSchema = `{
  "type": "object",
  "properties": {
    "name": {"type": "string"},
    "age": {"type": "integer"}
  },
  "required": ["name", "age"],
  "additionalProperties": false
}`

// reportSchema exercises nesting: an array of strings plus a closed enum, both
// required.
const reportSchema = `{
  "type": "object",
  "properties": {
    "tags": {"type": "array", "items": {"type": "string"}},
    "sentiment": {"type": "string", "enum": ["positive", "negative", "neutral"]}
  },
  "required": ["tags", "sentiment"]
}`

func mustParse(t *testing.T, doc string) *output.Schema {
	t.Helper()

	schema, err := output.ParseSchema([]byte(doc))
	if err != nil {
		t.Fatalf("ParseSchema(%s) returned error: %v", doc, err)
	}
	return schema
}

// AS-2: a response that violates the schema yields L_format == 1.0.
func TestStructDistSchemaViolationIsOne(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatSchema, Schema: mustParse(t, personSchema)}

	tests := []struct {
		name     string
		response string
	}{
		{"missing required property", `{"name":"Ada"}`},
		{"wrong property type", `{"name":"Ada","age":"old"}`},
		{"non-integer number", `{"name":"Ada","age":3.5}`},
		{"unexpected additional property", `{"name":"Ada","age":36,"extra":true}`},
		{"not an object", `["Ada",36]`},
		{"not JSON at all", `Ada is 36`},
		{"empty response", ``},
		{"trailing data", `{"name":"Ada","age":36} extra`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := spec.StructDist(tt.response); got != 1 {
				t.Errorf("StructDist(%q) = %v, want 1.0", tt.response, got)
			}
		})
	}
}

// AS-2: a response that satisfies the schema yields L_format == 0.0.
func TestStructDistSchemaValidIsZero(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatSchema, Schema: mustParse(t, personSchema)}

	valid := []string{
		`{"name":"Ada","age":36}`,
		`{ "age": 0, "name": "" }`,
	}

	for _, response := range valid {
		if got := spec.StructDist(response); got != 0 {
			t.Errorf("StructDist(%q) = %v, want 0.0", response, got)
		}
	}
}

func TestStructDistNestedSchema(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatSchema, Schema: mustParse(t, reportSchema)}

	valid := `{"tags":["a","b"],"sentiment":"positive"}`
	if got := spec.StructDist(valid); got != 0 {
		t.Errorf("StructDist(valid) = %v, want 0.0", got)
	}

	invalid := []string{
		`{"tags":[],"sentiment":"mixed"}`,
		`{"tags":[1,2],"sentiment":"positive"}`,
		`{"sentiment":"positive"}`,
		`{"tags":"a"}`,
	}
	for _, response := range invalid {
		if got := spec.StructDist(response); got != 1 {
			t.Errorf("StructDist(%q) = %v, want 1.0", response, got)
		}
	}
}

func TestStructDistAlwaysWithinUnitInterval(t *testing.T) {
	specs := map[string]output.OutputSpec{
		"schema":  {Format: output.FormatSchema, Schema: mustParse(t, personSchema)},
		"json":    {Format: output.FormatJSON},
		"text":    {Format: output.FormatText},
		"unknown": {},
	}
	responses := []string{``, `null`, `{}`, `{"name":"Ada","age":36}`, `not json`, `[1,2,3]`}

	for name, spec := range specs {
		for _, response := range responses {
			got := spec.StructDist(response)
			if got < 0 || got > 1 || math.IsNaN(got) {
				t.Errorf("%s StructDist(%q) = %v, want in [0,1]", name, response, got)
			}
		}
	}
}

func TestStructDistFormatJSON(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatJSON}

	if got := spec.StructDist(`{"any":"json","value":true}`); got != 0 {
		t.Errorf("StructDist(valid JSON) = %v, want 0.0", got)
	}
	if got := spec.StructDist(`{"unterminated":`); got != 1 {
		t.Errorf("StructDist(invalid JSON) = %v, want 1.0", got)
	}
}

func TestStructDistTextAndUnknownImposeNoStructure(t *testing.T) {
	for _, spec := range []output.OutputSpec{
		{Format: output.FormatText},
		{},
	} {
		if got := spec.StructDist("anything at all, not JSON"); got != 0 {
			t.Errorf("StructDist with Format=%v = %v, want 0.0", spec.Format, got)
		}
	}
}

func TestValidateReportsViolation(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatSchema, Schema: mustParse(t, personSchema)}

	err := spec.Validate(`{"name":"Ada"}`)
	if err == nil {
		t.Fatal("Validate(invalid) = nil, want error")
	}
	if !strings.Contains(err.Error(), "age") {
		t.Errorf("Validate error = %q, want it to name the missing property", err)
	}
}

func TestValidateAcceptsValidResponse(t *testing.T) {
	spec := output.OutputSpec{Format: output.FormatSchema, Schema: mustParse(t, personSchema)}

	if err := spec.Validate(`{"name":"Ada","age":36}`); err != nil {
		t.Errorf("Validate(valid) = %v, want nil", err)
	}
}

func TestSchemaConstKeyword(t *testing.T) {
	schema := mustParse(t, `{"type":"object","properties":{"kind":{"const":"final"}},"required":["kind"]}`)

	if err := schema.ValidateJSON(`{"kind":"final"}`); err != nil {
		t.Errorf("ValidateJSON(const match) = %v, want nil", err)
	}
	if err := schema.ValidateJSON(`{"kind":"draft"}`); err == nil {
		t.Error("ValidateJSON(const mismatch) = nil, want error")
	}
}

func TestParseSchemaRejectsNonObject(t *testing.T) {
	for _, doc := range []string{`[]`, `"text"`, `42`, `null`, `{`} {
		if _, err := output.ParseSchema([]byte(doc)); err == nil {
			t.Errorf("ParseSchema(%q) = nil error, want error", doc)
		}
	}
}

func TestSchemaJSONRoundTrip(t *testing.T) {
	want := `{"type":"object","required":["name"]}`
	schema := mustParse(t, want)

	data, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got output.Schema
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if err := got.ValidateJSON(`{"name":"Ada"}`); err != nil {
		t.Errorf("round-tripped schema rejected a valid response: %v", err)
	}
	if err := got.ValidateJSON(`{}`); err == nil {
		t.Error("round-tripped schema accepted a response missing a required property")
	}
}

func TestOutputSpecJSONRoundTrip(t *testing.T) {
	original := output.OutputSpec{
		Format:    output.FormatSchema,
		Schema:    mustParse(t, personSchema),
		Grammar:   "grammar-name",
		MaxTokens: 256,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got output.OutputSpec
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if got.Format != output.FormatSchema || got.Grammar != original.Grammar || got.MaxTokens != original.MaxTokens {
		t.Errorf("round-trip = %+v, want %+v", got, original)
	}
	if err := got.Schema.ValidateJSON(`{"name":"Ada","age":36}`); err != nil {
		t.Errorf("round-tripped spec schema rejected a valid response: %v", err)
	}
}

func TestOutputSpecJSONTags(t *testing.T) {
	data, err := json.Marshal(output.OutputSpec{})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if _, ok := fields["format"]; !ok {
		t.Errorf("marshalled OutputSpec is missing json key %q; got %s", "format", data)
	}
}

func TestFormatString(t *testing.T) {
	tests := map[output.Format]string{
		output.FormatUnknown: "unknown",
		output.FormatText:    "text",
		output.FormatJSON:    "json",
		output.FormatSchema:  "schema",
		output.FormatGrammar: "grammar",
	}

	for format, want := range tests {
		if got := format.String(); got != want {
			t.Errorf("Format(%d).String() = %q, want %q", int(format), got, want)
		}
	}
}

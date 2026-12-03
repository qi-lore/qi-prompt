// Package examples_test verifies the examples component: the Example and
// AntiExample value types, their JSON wire shape (FR-11), and the deterministic
// Coverage heuristic that the example and negative-example losses (L_E, L_N of
// spec §4.3) project.
package examples_test

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/examples"
)

// FR-11: a fully-populated Example round-trips unchanged, and its wire shape is
// the documented {in, out, tags} form.
func TestExampleJSONRoundTrip(t *testing.T) {
	original := examples.Example{
		In:   "Summarise the changelog.",
		Out:  "Three bullet points.",
		Tags: []string{"summarise", "short"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"in":"Summarise the changelog.","out":"Three bullet points.",` +
		`"tags":["summarise","short"]}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got examples.Example
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// An empty Example also round-trips.
func TestExampleJSONRoundTripEmpty(t *testing.T) {
	original := examples.Example{}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `{"in":"","out":"","tags":null}`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got examples.Example
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// FR-11: a fully-populated AntiExample round-trips unchanged, and its wire shape
// is the documented {text, why, tags} form.
func TestAntiExampleJSONRoundTrip(t *testing.T) {
	original := examples.AntiExample{
		Text: "It is perhaps the case that...",
		Why:  "hedging weakens the claim",
		Tags: []string{"hedging"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"text":"It is perhaps the case that...",` +
		`"why":"hedging weakens the claim","tags":["hedging"]}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got examples.AntiExample
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// FR-11: every public field carries a json tag.
func TestPublicTypesHaveJSONTags(t *testing.T) {
	assertTags(t, reflect.TypeOf(examples.Example{}), map[string]string{
		"In":   "in",
		"Out":  "out",
		"Tags": "tags",
	})
	assertTags(t, reflect.TypeOf(examples.AntiExample{}), map[string]string{
		"Text": "text",
		"Why":  "why",
		"Tags": "tags",
	})
}

func TestCoverage(t *testing.T) {
	tests := []struct {
		name      string
		candidate []string
		reference []string
		want      float64
	}{
		{"full coverage", []string{"a", "b", "c"}, []string{"a", "b"}, 1},
		{"partial coverage", []string{"a"}, []string{"a", "b"}, 0.5},
		{"no coverage", []string{"x", "y"}, []string{"a", "b"}, 0},
		{"superset candidate", []string{"a", "b", "c"}, []string{"a"}, 1},
		{"duplicates in candidate are ignored", []string{"a", "a", "a"}, []string{"a", "b"}, 0.5},
		{"duplicates in reference are ignored", []string{"a"}, []string{"a", "a", "b"}, 0.5},
		{"empty candidate, non-empty reference", nil, []string{"a"}, 0},
		{"empty reference is fully covered", []string{"a"}, nil, 1},
		{"both empty are fully covered", nil, nil, 1},
		{"order does not matter", []string{"b", "a"}, []string{"a", "b"}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := examples.Coverage(tt.candidate, tt.reference); got != tt.want {
				t.Errorf("Coverage(%v, %v) = %v, want %v", tt.candidate, tt.reference, got, tt.want)
			}
		})
	}
}

// Coverage never leaves [0, 1] and is symmetric in result to a permutation of
// its inputs.
func TestCoverageWithinUnitInterval(t *testing.T) {
	cases := [][2][]string{
		{{"a"}, {"a", "b", "c"}},
		{{"a", "b", "c", "d"}, {"a"}},
		{nil, {"a"}},
		{{"a"}, nil},
		{nil, nil},
	}

	for _, c := range cases {
		got := examples.Coverage(c[0], c[1])
		if math.IsNaN(got) || got < 0 || got > 1 {
			t.Errorf("Coverage(%v, %v) = %v, want in [0,1]", c[0], c[1], got)
		}
	}
}

// Coverage is a pure function: repeated calls return the same value.
func TestCoverageDeterministic(t *testing.T) {
	candidate := []string{"a", "b"}
	reference := []string{"a", "b", "c"}

	first := examples.Coverage(candidate, reference)
	for i := 0; i < 3; i++ {
		if got := examples.Coverage(candidate, reference); got != first {
			t.Fatalf("Coverage is not deterministic: got %v, want %v", got, first)
		}
	}
}

// assertTags checks that each named field exists and carries the wanted json
// tag name.
func assertTags(t *testing.T, typ reflect.Type, want map[string]string) {
	t.Helper()

	for name, tag := range want {
		field, ok := typ.FieldByName(name)
		if !ok {
			t.Errorf("%s has no %s field", typ, name)
			continue
		}
		if got := field.Tag.Get("json"); got != tag {
			t.Errorf("%s.%s json tag = %q, want %q", typ, name, got, tag)
		}
	}
}

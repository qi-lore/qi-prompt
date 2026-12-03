// Package audience_test verifies the audience component: the Audience value
// type, its JSON wire shape, and that a fully-populated Audience survives a
// JSON marshal/unmarshal round trip unchanged (FR-11).
package audience_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/audience"
)

// FR-11: a fully-populated Audience round-trips unchanged, and its wire shape
// is the documented {expertise, goals, language, constraints} form.
func TestAudienceJSONRoundTrip(t *testing.T) {
	original := audience.Audience{
		Expertise:   0.75,
		Goals:       []string{"learn the trade-offs", "ship a working prototype"},
		Language:    "en-GB",
		Constraints: []string{"no jargon", "assume no prior Go experience"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"expertise":0.75,` +
		`"goals":["learn the trade-offs","ship a working prototype"],` +
		`"language":"en-GB",` +
		`"constraints":["no jargon","assume no prior Go experience"]}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got audience.Audience
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// An empty Audience (zero expertise, no goals or constraints, no language) also
// round-trips.
func TestAudienceJSONRoundTripEmpty(t *testing.T) {
	original := audience.Audience{}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `{"expertise":0,"goals":null,"language":"","constraints":null}`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got audience.Audience
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// FR-11: every public field carries a json tag.
func TestPublicTypesHaveJSONTags(t *testing.T) {
	assertTags(t, reflect.TypeOf(audience.Audience{}), map[string]string{
		"Expertise":   "expertise",
		"Goals":       "goals",
		"Language":    "language",
		"Constraints": "constraints",
	})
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

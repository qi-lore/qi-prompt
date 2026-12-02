// Package fallback_test verifies the fallback component: the FallbackPolicy
// value type, its JSON wire shape, and that a fully-populated FallbackPolicy
// survives a JSON marshal/unmarshal round trip unchanged (FR-11).
package fallback_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/fallback"
)

// FR-11: a fully-populated FallbackPolicy round-trips unchanged, and its wire
// shape is the documented {on_missing, on_ambiguous, on_refuse} form.
func TestFallbackPolicyJSONRoundTrip(t *testing.T) {
	original := fallback.FallbackPolicy{
		OnMissing:   "ask for the missing field",
		OnAmbiguous: "pick the most likely reading and say so",
		OnRefuse:    "decline and explain why",
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"on_missing":"ask for the missing field",` +
		`"on_ambiguous":"pick the most likely reading and say so",` +
		`"on_refuse":"decline and explain why"}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got fallback.FallbackPolicy
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// An empty FallbackPolicy (no rules) also round-trips.
func TestFallbackPolicyJSONRoundTripEmpty(t *testing.T) {
	original := fallback.FallbackPolicy{}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `{"on_missing":"","on_ambiguous":"","on_refuse":""}`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got fallback.FallbackPolicy
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// FR-11: every public field carries a json tag.
func TestPublicTypesHaveJSONTags(t *testing.T) {
	assertTags(t, reflect.TypeOf(fallback.FallbackPolicy{}), map[string]string{
		"OnMissing":   "on_missing",
		"OnAmbiguous": "on_ambiguous",
		"OnRefuse":    "on_refuse",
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

// Package generation_test verifies the generation component: the
// GenerationParams value type, its JSON wire shape, and that a fully-populated
// GenerationParams survives a JSON marshal/unmarshal round trip unchanged
// (FR-11).
package generation_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/generation"
)

// FR-11: a fully-populated GenerationParams round-trips unchanged, and its wire
// shape is the documented {temperature, top_p, top_k, frequency_penalty,
// presence_penalty, max_tokens, stop} form.
func TestGenerationParamsJSONRoundTrip(t *testing.T) {
	original := generation.GenerationParams{
		Temperature:      0.7,
		TopP:             0.9,
		TopK:             40,
		FrequencyPenalty: 0.1,
		PresencePenalty:  0.2,
		MaxTokens:        1024,
		Stop:             []string{"\n", "###"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"temperature":0.7,"top_p":0.9,"top_k":40,` +
		`"frequency_penalty":0.1,"presence_penalty":0.2,` +
		`"max_tokens":1024,"stop":["\n","###"]}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got generation.GenerationParams
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// An empty GenerationParams (all zero values) also round-trips.
func TestGenerationParamsJSONRoundTripEmpty(t *testing.T) {
	original := generation.GenerationParams{}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	want := `{"temperature":0,"top_p":0,"top_k":0,` +
		`"frequency_penalty":0,"presence_penalty":0,` +
		`"max_tokens":0,"stop":null}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got generation.GenerationParams
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// FR-11: every public field carries a json tag.
func TestPublicTypesHaveJSONTags(t *testing.T) {
	assertTags(t, reflect.TypeOf(generation.GenerationParams{}), map[string]string{
		"Temperature":      "temperature",
		"TopP":             "top_p",
		"TopK":             "top_k",
		"FrequencyPenalty": "frequency_penalty",
		"PresencePenalty":  "presence_penalty",
		"MaxTokens":        "max_tokens",
		"Stop":             "stop",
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

// Package frame_test verifies the frame component: the inference-mode enum and
// its string form, the InferenceRule value type, and that a Frame survives a
// JSON marshal/unmarshal round trip unchanged (FR-11).
package frame_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/frame"
)

func TestFrameModeString(t *testing.T) {
	tests := []struct {
		name string
		mode frame.FrameMode
		want string
	}{
		{"unknown zero value", frame.FrameModeUnknown, "unknown"},
		{"analytic", frame.FrameModeAnalytic, "analytic"},
		{"creative", frame.FrameModeCreative, "creative"},
		{"normative", frame.FrameModeNormative, "normative"},
		{"empirical", frame.FrameModeEmpirical, "empirical"},
		{"adversarial", frame.FrameModeAdversarial, "adversarial"},
		{"neutral", frame.FrameModeNeutral, "neutral"},
		{"out of range", frame.FrameMode(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mode.String(); got != tt.want {
				t.Errorf("FrameMode(%d).String() = %q, want %q", int(tt.mode), got, tt.want)
			}
		})
	}
}

// FR-11: a fully-populated Frame round-trips unchanged, and its wire shape is
// the documented {mode, rules} form.
func TestFrameJSONRoundTrip(t *testing.T) {
	original := frame.Frame{
		Mode: frame.FrameModeAdversarial,
		Rules: []frame.InferenceRule{
			{Name: "steelman", Description: "state the strongest opposing case first"},
			{Name: "cite_evidence", Description: "ground every claim in a source"},
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"mode":5,"rules":[` +
		`{"name":"steelman","description":"state the strongest opposing case first"},` +
		`{"name":"cite_evidence","description":"ground every claim in a source"}]}`
	if got := string(data); got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got frame.Frame
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// An empty Frame (zero mode, no rules) also round-trips.
func TestFrameJSONRoundTripEmpty(t *testing.T) {
	original := frame.Frame{}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `{"mode":0,"rules":null}`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got frame.Frame
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

func TestInferenceRuleJSONRoundTrip(t *testing.T) {
	original := frame.InferenceRule{
		Name:        "falsify",
		Description: "attempt to disprove the leading hypothesis",
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got frame.InferenceRule
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if got != original {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

// FR-11: every public field carries a json tag.
func TestPublicTypesHaveJSONTags(t *testing.T) {
	assertTags(t, reflect.TypeOf(frame.Frame{}), map[string]string{
		"Mode":  "mode",
		"Rules": "rules",
	})
	assertTags(t, reflect.TypeOf(frame.InferenceRule{}), map[string]string{
		"Name":        "name",
		"Description": "description",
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

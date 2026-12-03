// Package reasoning_test verifies the reasoning component: the ordinal
// ReasoningLevel enum and its string form, and that a ReasoningLevel value
// survives a JSON marshal/unmarshal round trip unchanged (FR-11).
package reasoning_test

import (
	"encoding/json"
	"testing"

	"github.com/qi-lore/qi-prompt/reasoning"
)

func TestReasoningLevelString(t *testing.T) {
	tests := []struct {
		name  string
		level reasoning.ReasoningLevel
		want  string
	}{
		{"none zero value", reasoning.ReasoningNone, "none"},
		{"brief", reasoning.ReasoningBrief, "brief"},
		{"full", reasoning.ReasoningFull, "full"},
		{"tree", reasoning.ReasoningTree, "tree"},
		{"out of range", reasoning.ReasoningLevel(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.level.String(); got != tt.want {
				t.Errorf("ReasoningLevel(%d).String() = %q, want %q", int(tt.level), got, tt.want)
			}
		})
	}
}

// FR-11: a ReasoningLevel round-trips unchanged, both as a bare scalar and in
// the {reasoning} wire shape it takes as a field of prompt.Prompt (spec §3.1).
func TestReasoningLevelJSONRoundTrip(t *testing.T) {
	original := struct {
		Reasoning reasoning.ReasoningLevel `json:"reasoning"`
	}{Reasoning: reasoning.ReasoningTree}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `{"reasoning":3}`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got struct {
		Reasoning reasoning.ReasoningLevel `json:"reasoning"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if got.Reasoning != original.Reasoning {
		t.Errorf("round-trip = %d, want %d", got.Reasoning, original.Reasoning)
	}
}

func TestReasoningLevelScalarJSONRoundTrip(t *testing.T) {
	original := reasoning.ReasoningFull

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `2`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got reasoning.ReasoningLevel
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if got != original {
		t.Errorf("round-trip = %d, want %d", got, original)
	}
}

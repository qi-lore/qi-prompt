// Package prompt_test verifies the canonical typed prompt record: that a
// fully-populated Prompt survives a JSON marshal/unmarshal round trip unchanged
// (FR-11), and likewise for its Meta identifier.
package prompt_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

func TestPromptJSONRoundTrip(t *testing.T) {
	original := prompt.Prompt{
		Task: task.Task{
			Intent: task.IntentExtract,
			Verb:   "extract",
			Object: "invoice fields",
			Params: map[string]string{"lang": "en", "currency": "EUR"},
		},
		Context: ctxpkg.Context{
			{
				Text:      "the invoice was issued on 2026-01-02",
				Weight:    0.8,
				Source:    "ledger",
				Freshness: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
			},
			{
				Text:      "the customer is ACME GmbH",
				Weight:    0.5,
				Source:    "crm",
				Freshness: time.Date(2026, 1, 1, 12, 30, 0, 0, time.UTC),
			},
		},
		Style: style.Style(vector.Vector{
			Axes:  map[string]float64{"formality": 0.7, "technicality": 0.8},
			Range: vector.Unit01,
		}),
		Tone: tone.Tone(vector.Vector{
			Axes:  map[string]float64{"warmth": -0.2, "directness": 0.6},
			Range: vector.UnitPM1,
		}),
		Output: output.OutputSpec{
			Format:    output.FormatJSON,
			MaxTokens: 512,
		},
		Meta: prompt.Meta{
			ID:      "extract-invoice",
			Version: "1.0.0",
			Tags:    []string{"finance", "v1"},
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got prompt.Prompt
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

func TestMetaJSONRoundTrip(t *testing.T) {
	original := prompt.Meta{
		ID:      "summarise-report",
		Version: "2.1.0",
		Tags:    []string{"report", "summary"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got prompt.Meta
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

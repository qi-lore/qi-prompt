// Package prompt_test verifies the canonical typed prompt record: that a
// fully-populated Prompt — one value of every component of raw.md §3.1 —
// survives a JSON marshal/unmarshal round trip unchanged (FR-11), that the
// struct carries exactly the §3.1 fields in order, each with its JSON tag
// (FR-01), and likewise for its Meta identifier.
package prompt_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/qi-lore/qi-prompt/audience"
	"github.com/qi-lore/qi-prompt/constraints"
	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/examples"
	"github.com/qi-lore/qi-prompt/fallback"
	"github.com/qi-lore/qi-prompt/frame"
	"github.com/qi-lore/qi-prompt/generation"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/reasoning"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// mustPredicates resolves the named predicates from the constraint registry,
// failing the test when a name is unknown.
func mustPredicates(t *testing.T, names []string) []constraints.Predicate {
	t.Helper()

	preds, err := constraints.FromNames(names)
	if err != nil {
		t.Fatalf("FromNames(%v) returned error: %v", names, err)
	}
	return preds
}

// populatedPrompt returns a Prompt with every raw.md §3.1 component set to a
// non-zero value, so a round trip exercises each field.
func populatedPrompt(t *testing.T) prompt.Prompt {
	t.Helper()

	return prompt.Prompt{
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
		Frame: frame.Frame{
			Mode: frame.FrameModeAnalytic,
			Rules: []frame.InferenceRule{
				{Name: "steelman", Description: "state the strongest opposing case first"},
			},
		},
		Audience: audience.Audience{
			Expertise:   0.9,
			Goals:       []string{"reconcile the ledger", "flag anomalies"},
			Language:    "en-GB",
			Constraints: []string{"no jargon"},
		},
		Style: style.Style(vector.Vector{
			Axes:  map[string]float64{"formality": 0.7, "technicality": 0.8},
			Range: vector.Unit01,
		}),
		Tone: tone.Tone(vector.Vector{
			Axes:  map[string]float64{"warmth": -0.2, "directness": 0.6},
			Range: vector.UnitPM1,
		}),
		Constraints: mustPredicates(t, []string{"no_hedging", "must_cite"}),
		Output: output.OutputSpec{
			Format:    output.FormatJSON,
			MaxTokens: 512,
		},
		Examples: []examples.Example{
			{In: "what is the total?", Out: "€120.00", Tags: []string{"total", "currency"}},
		},
		Negative: []examples.AntiExample{
			{Text: "The total is probably about €120.", Why: "hedged and approximate", Tags: []string{"hedging"}},
		},
		Reasoning: reasoning.ReasoningBrief,
		Fallback: fallback.FallbackPolicy{
			OnMissing:   "ask for the missing field",
			OnAmbiguous: "choose the most likely reading and state the assumption",
			OnRefuse:    "decline explicitly and explain why",
		},
		Generation: generation.GenerationParams{
			Temperature:      0.2,
			TopP:             0.9,
			TopK:             40,
			FrequencyPenalty: 0.1,
			PresencePenalty:  0.1,
			MaxTokens:        512,
			Stop:             []string{"\n\n", "END"},
		},
		Meta: prompt.Meta{
			ID:      "extract-invoice",
			Version: "1.0.0",
			Tags:    []string{"finance", "v1"},
		},
	}
}

// withoutPredicateFuncs returns p with every Predicate reduced to its persisted
// identity (Name), so reflect.DeepEqual can compare two prompt values: a func
// is never deeply equal to a func, so the Eval field is excluded from the
// comparison and asserted separately.
func withoutPredicateFuncs(p prompt.Prompt) prompt.Prompt {
	preds := make([]constraints.Predicate, len(p.Constraints))
	for i, pred := range p.Constraints {
		preds[i] = constraints.Predicate{Name: pred.Name}
	}
	p.Constraints = preds
	return p
}

func TestPromptJSONRoundTrip(t *testing.T) {
	original := populatedPrompt(t)

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got prompt.Prompt
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if !reflect.DeepEqual(withoutPredicateFuncs(got), withoutPredicateFuncs(original)) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}

	// Every predicate must be restored from the registry by name, with a live
	// Eval function (FR-11).
	if len(got.Constraints) != len(original.Constraints) {
		t.Fatalf("len(got.Constraints) = %d, want %d", len(got.Constraints), len(original.Constraints))
	}
	for i := range got.Constraints {
		if got.Constraints[i].Name != original.Constraints[i].Name {
			t.Errorf("got.Constraints[%d].Name = %q, want %q",
				i, got.Constraints[i].Name, original.Constraints[i].Name)
		}
		if got.Constraints[i].Eval == nil {
			t.Errorf("got.Constraints[%d].Eval is nil after round-trip", i)
		}
	}
}

// TestPromptFields pins FR-01: Prompt carries exactly the raw.md §3.1 fields,
// in that order, each with its spec JSON tag (FR-11).
func TestPromptFields(t *testing.T) {
	want := []struct {
		name string
		tag  string
	}{
		{"Task", "task"},
		{"Context", "context"},
		{"Frame", "frame"},
		{"Audience", "audience"},
		{"Style", "style"},
		{"Tone", "tone"},
		{"Constraints", "constraints"},
		{"Output", "output"},
		{"Examples", "examples"},
		{"Negative", "negative"},
		{"Reasoning", "reasoning"},
		{"Fallback", "fallback"},
		{"Generation", "generation"},
		{"Meta", "meta"},
	}

	typ := reflect.TypeOf(prompt.Prompt{})
	if got := typ.NumField(); got != len(want) {
		t.Fatalf("Prompt has %d fields, want %d (raw.md §3.1)", got, len(want))
	}

	for i, w := range want {
		field := typ.Field(i)
		if field.Name != w.name {
			t.Errorf("Prompt field %d = %q, want %q", i, field.Name, w.name)
		}
		if got := field.Tag.Get("json"); got != w.tag {
			t.Errorf("Prompt.%s json tag = %q, want %q", field.Name, got, w.tag)
		}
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

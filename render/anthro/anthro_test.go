// Package anthro_test verifies the Anthropic-style renderer black-box:
// acceptance scenario AS-4 (a fully-populated prompt renders to a payload whose
// single system message carries every non-empty section, with an empty
// RenderReport Missing), the projection report (FR-09), the omission of empty
// sections, and the determinism the constitution requires of every evaluation
// (P7).
package anthro_test

import (
	"context"
	"slices"
	"strings"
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
	"github.com/qi-lore/qi-prompt/render"
	"github.com/qi-lore/qi-prompt/render/anthro"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// fullPrompt is a fully-populated prompt exercising every section at once. It is
// the fixture AS-4 is stated over.
func fullPrompt() prompt.Prompt {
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
			Expertise:   0.8,
			Goals:       []string{"clarity", "accuracy"},
			Language:    "en-GB",
			Constraints: []string{"no-jargon"},
		},
		Style: style.Style(vector.Vector{
			Axes:  map[string]float64{"formality": 0.7, "technicality": 0.8},
			Range: vector.Unit01,
		}),
		Tone: tone.Tone(vector.Vector{
			Axes:  map[string]float64{"warmth": -0.2, "directness": 0.6},
			Range: vector.UnitPM1,
		}),
		Constraints: []constraints.Predicate{
			{Name: "no_hedging"},
			{Name: "must_cite"},
		},
		Output: output.OutputSpec{
			Format:    output.FormatJSON,
			MaxTokens: 512,
		},
		Examples: []examples.Example{
			{In: "extract total from invoice 1", Out: "{total: 42}", Tags: []string{"extract"}},
		},
		Negative: []examples.AntiExample{
			{Text: "I think the total might be 42", Why: "hedges", Tags: []string{"no_hedging"}},
		},
		Reasoning: reasoning.ReasoningBrief,
		Fallback: fallback.FallbackPolicy{
			OnMissing:   "ask for the missing field",
			OnAmbiguous: "assume the most likely reading",
			OnRefuse:    "decline and explain",
		},
		Generation: generation.GenerationParams{
			Temperature: 0.2,
			TopP:        0.9,
			TopK:        40,
			MaxTokens:   256,
			Stop:        []string{"<|end|>"},
		},
		Meta: prompt.Meta{
			ID:      "extract-invoice",
			Version: "1.0.0",
			Tags:    []string{"finance", "v1"},
		},
	}
}

// canonicalProjected is the component set of a fully-populated prompt, in the
// render order the report documents.
var canonicalProjected = []string{
	render.NameTask,
	render.NameContext,
	render.NameFrame,
	render.NameAudience,
	render.NameStyle,
	render.NameTone,
	render.NameConstraints,
	render.NameOutput,
	render.NameExamples,
	render.NameNegative,
	render.NameReasoning,
	render.NameFallback,
	render.NameGeneration,
	render.NameMeta,
}

// TestRenderAS4 pins acceptance scenario AS-4: the system message content
// carries every non-empty section and the report records no missing component.
func TestRenderAS4(t *testing.T) {
	p := fullPrompt()
	payload, report, err := anthro.New().Render(context.Background(), p)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	if payload.Model != anthro.DefaultModel {
		t.Errorf("payload.Model = %q, want %q", payload.Model, anthro.DefaultModel)
	}
	if len(payload.Messages) != 1 {
		t.Fatalf("payload.Messages = %#v, want exactly one message", payload.Messages)
	}
	if payload.Messages[0].Role != anthro.RoleSystem {
		t.Errorf("messages[0].Role = %q, want %q", payload.Messages[0].Role, anthro.RoleSystem)
	}

	content := payload.Messages[0].Content
	if want := render.Join(render.Sections(p)); content != want {
		t.Errorf("content = %q, want the unchanged projection %q", content, want)
	}
	wants := []string{
		"Task: extract invoice fields (intent=extract)",
		"currency=EUR",
		"Context:",
		"the invoice was issued on 2026-01-02",
		"the customer is ACME GmbH",
		"Frame: mode=analytic",
		"steelman: state the strongest opposing case first",
		"Audience: expertise=0.8 goals=clarity,accuracy language=en-GB constraints=no-jargon",
		"Style: formality=0.70 technicality=0.80",
		"Tone: directness=0.60 warmth=-0.20",
		"Constraints: no_hedging, must_cite",
		"Output: format=json max_tokens=512",
		"Examples:",
		"in: extract total from invoice 1 -> out: {total: 42} (tags=extract)",
		"Negative:",
		"I think the total might be 42 (why: hedges; tags=no_hedging)",
		"Reasoning: brief",
		"Fallback: on_missing=ask for the missing field on_ambiguous=assume the most likely reading on_refuse=decline and explain",
		"Generation: temperature=0.2 top_p=0.9 top_k=40 max_tokens=256 stop=<|end|>",
		"Meta: id=extract-invoice version=1.0.0 tags=finance,v1",
	}
	for _, want := range wants {
		if !strings.Contains(content, want) {
			t.Errorf("content missing %q\n--- content ---\n%s", want, content)
		}
	}

	if !slices.Equal(report.Projected, canonicalProjected) {
		t.Errorf("report.Projected = %v, want %v", report.Projected, canonicalProjected)
	}
	if len(report.Missing) != 0 {
		t.Errorf("report.Missing = %v, want empty", report.Missing)
	}
}

// TestRenderOmitsEmptySections checks that empty components contribute nothing
// and are not reported as missing: only the populated task section appears.
func TestRenderOmitsEmptySections(t *testing.T) {
	p := prompt.Prompt{
		Task: task.Task{Intent: task.IntentClassify, Verb: "classify"},
	}

	payload, report, err := anthro.New().Render(context.Background(), p)
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	content := payload.Messages[0].Content
	for _, absent := range []string{
		"Context:", "Frame:", "Audience:", "Style:", "Tone:",
		"Constraints:", "Output:", "Examples:", "Negative:",
		"Reasoning:", "Fallback:", "Generation:", "Meta:",
	} {
		if strings.Contains(content, absent) {
			t.Errorf("content unexpectedly contains %q\n--- content ---\n%s", absent, content)
		}
	}
	if !strings.Contains(content, "Task: classify") {
		t.Errorf("content missing task section\n--- content ---\n%s", content)
	}

	if want := []string{render.NameTask}; !slices.Equal(report.Projected, want) {
		t.Errorf("report.Projected = %v, want %v", report.Projected, want)
	}
	if len(report.Missing) != 0 {
		t.Errorf("report.Missing = %v, want empty", report.Missing)
	}
}

// TestRenderEmptyPrompt checks that a zero Prompt renders without error to a
// single empty message and an empty report; nothing is missing.
func TestRenderEmptyPrompt(t *testing.T) {
	payload, report, err := anthro.New().Render(context.Background(), prompt.Prompt{})
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}

	if len(payload.Messages) != 1 || payload.Messages[0].Content != "" {
		t.Errorf("payload.Messages = %#v, want a single empty message", payload.Messages)
	}
	if len(report.Projected) != 0 {
		t.Errorf("report.Projected = %v, want empty", report.Projected)
	}
	if len(report.Missing) != 0 {
		t.Errorf("report.Missing = %v, want empty", report.Missing)
	}
}

// TestRenderDeterministic checks P7: rendering the same prompt twice yields
// byte-identical content, with the style and tone axes emitted in sorted order.
func TestRenderDeterministic(t *testing.T) {
	r := anthro.New()

	first, _, err := r.Render(context.Background(), fullPrompt())
	if err != nil {
		t.Fatalf("first Render returned error: %v", err)
	}
	second, _, err := r.Render(context.Background(), fullPrompt())
	if err != nil {
		t.Fatalf("second Render returned error: %v", err)
	}

	if first.Messages[0].Content != second.Messages[0].Content {
		t.Errorf("content is not deterministic:\nfirst:\n%s\nsecond:\n%s",
			first.Messages[0].Content, second.Messages[0].Content)
	}

	content := first.Messages[0].Content
	if strings.Index(content, "formality") > strings.Index(content, "technicality") {
		t.Errorf("style axes are not sorted in %q", content)
	}
	if strings.Index(content, "directness") > strings.Index(content, "warmth") {
		t.Errorf("tone axes are not sorted in %q", content)
	}
}

// TestNewWithModel checks the functional option that overrides the payload model.
func TestNewWithModel(t *testing.T) {
	payload, _, err := anthro.New(anthro.WithModel("claude-x")).Render(context.Background(), prompt.Prompt{})
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if payload.Model != "claude-x" {
		t.Errorf("payload.Model = %q, want %q", payload.Model, "claude-x")
	}
}

// TestNewWithModelEmptyIgnored checks that an empty model name leaves the
// default in place rather than clearing it.
func TestNewWithModelEmptyIgnored(t *testing.T) {
	payload, _, err := anthro.New(anthro.WithModel("")).Render(context.Background(), prompt.Prompt{})
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if payload.Model != anthro.DefaultModel {
		t.Errorf("payload.Model = %q, want %q", payload.Model, anthro.DefaultModel)
	}
}

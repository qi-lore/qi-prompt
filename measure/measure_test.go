// Package measure_test verifies the per-component Measure implementations and the
// component registry: that each measure projects a prompt onto the scalar defined
// for its component (spec §3.4, FR-03), that the reference-dependent measures
// reject a nil reference while the context measure ignores it, and that the
// registry advertises a complete, deterministically sorted set of names. It
// exercises the implementations through the public registry, black-box.
package measure_test

import (
	"context"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qi-lore/qi-prompt/audience"
	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/examples"
	"github.com/qi-lore/qi-prompt/fallback"
	"github.com/qi-lore/qi-prompt/frame"
	"github.com/qi-lore/qi-prompt/generation"
	"github.com/qi-lore/qi-prompt/measure"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/reasoning"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// testTime is the fixed Freshness used by context fixtures, so Sufficiency — and
// therefore the context measure — is deterministic and independent of the clock.
var testTime = time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

// mustLookup resolves a registered measure or fails the test.
func mustLookup(t *testing.T, name string) measure.Measure {
	t.Helper()

	m, ok := measure.Lookup(name)
	if !ok {
		t.Fatalf("Lookup(%q) = not found, want found", name)
	}
	return m
}

func TestTaskMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameTask)

	tests := []struct {
		name string
		cand task.Intent
		ref  task.Intent
		want float64
	}{
		{name: "same intent", cand: task.IntentExtract, ref: task.IntentExtract, want: 0},
		{name: "different intent", cand: task.IntentExtract, ref: task.IntentClassify, want: 1},
		{name: "unknown candidate", cand: task.IntentUnknown, ref: task.IntentReason, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Task: task.Task{Intent: tt.cand}}
			ref := &prompt.Prompt{Task: task.Task{Intent: tt.ref}}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Measure = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContextMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameContext)

	tests := []struct {
		name  string
		facts ctxpkg.Context
		want  float64
	}{
		{name: "empty context", facts: nil, want: 1},
		{
			name:  "single full-weight fact",
			facts: ctxpkg.Context{{Text: "one", Weight: 1, Source: "a", Freshness: testTime}},
			want:  0.5,
		},
		{
			name: "two distinct sources",
			facts: ctxpkg.Context{
				{Text: "one", Weight: 1, Source: "a", Freshness: testTime},
				{Text: "two", Weight: 1, Source: "b", Freshness: testTime},
			},
			want: 1.0 / 3.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Context: tt.facts}

			got, err := m.Measure(context.Background(), p, nil)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

// TestContextMeasureIgnoresReference pins that the context measure is defined
// with a nil reference and produces the same value whatever the reference is.
func TestContextMeasureIgnoresReference(t *testing.T) {
	m := mustLookup(t, measure.NameContext)
	p := prompt.Prompt{
		Context: ctxpkg.Context{{Text: "one", Weight: 1, Source: "a", Freshness: testTime}},
	}

	without, err := m.Measure(context.Background(), p, nil)
	if err != nil {
		t.Fatalf("Measure(nil ref) returned error: %v", err)
	}
	with, err := m.Measure(context.Background(), p, &prompt.Prompt{})
	if err != nil {
		t.Fatalf("Measure(with ref) returned error: %v", err)
	}
	if without != with {
		t.Errorf("Measure ignored ref: nil-ref = %v, with-ref = %v", without, with)
	}
}

func TestStyleMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameStyle)

	tests := []struct {
		name string
		cand style.Style
		ref  style.Style
		want float64
	}{
		{
			// AS-1: L2 distance between {formality:0.7, technicality:0.8} and
			// {formality:0.5, technicality:0.5} is sqrt(0.13) ≈ 0.36.
			name: "AS-1 L2 distance",
			cand: style.Style{Axes: map[string]float64{"formality": 0.7, "technicality": 0.8}, Range: vector.Unit01},
			ref:  style.Style{Axes: map[string]float64{"formality": 0.5, "technicality": 0.5}, Range: vector.Unit01},
			want: 0.36055512754639896,
		},
		{
			name: "identical styles",
			cand: style.Style{Axes: map[string]float64{"formality": 0.7}, Range: vector.Unit01},
			ref:  style.Style{Axes: map[string]float64{"formality": 0.7}, Range: vector.Unit01},
			want: 0,
		},
		{
			name: "opposite axes",
			cand: style.Style{Axes: map[string]float64{"formality": 1}, Range: vector.Unit01},
			ref:  style.Style{Axes: map[string]float64{"formality": 0}, Range: vector.Unit01},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Style: tt.cand}
			ref := &prompt.Prompt{Style: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

func TestToneMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameTone)

	tests := []struct {
		name string
		cand tone.Tone
		ref  tone.Tone
		want float64
	}{
		{
			name: "identical tones",
			cand: tone.Tone{Axes: map[string]float64{"warmth": 0.5}, Range: vector.UnitPM1},
			ref:  tone.Tone{Axes: map[string]float64{"warmth": 0.5}, Range: vector.UnitPM1},
			want: 0,
		},
		{
			name: "opposite valence",
			cand: tone.Tone{Axes: map[string]float64{"warmth": -1, "directness": 0}, Range: vector.UnitPM1},
			ref:  tone.Tone{Axes: map[string]float64{"warmth": 1, "directness": 0}, Range: vector.UnitPM1},
			want: 2,
		},
		{
			name: "axis present on one side only",
			cand: tone.Tone{Axes: map[string]float64{"warmth": 0.5}, Range: vector.UnitPM1},
			ref:  tone.Tone{Axes: map[string]float64{}, Range: vector.UnitPM1},
			want: 0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Tone: tt.cand}
			ref := &prompt.Prompt{Tone: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

func TestOutputMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameOutput)

	tests := []struct {
		name string
		cand output.OutputSpec
		ref  output.OutputSpec
		want float64
	}{
		{
			name: "identical specs",
			cand: output.OutputSpec{Format: output.FormatJSON, MaxTokens: 512},
			ref:  output.OutputSpec{Format: output.FormatJSON, MaxTokens: 512},
			want: 0,
		},
		{
			name: "different format",
			cand: output.OutputSpec{Format: output.FormatJSON},
			ref:  output.OutputSpec{Format: output.FormatText},
			want: 1,
		},
		{
			name: "different max tokens",
			cand: output.OutputSpec{Format: output.FormatJSON, MaxTokens: 512},
			ref:  output.OutputSpec{Format: output.FormatJSON, MaxTokens: 256},
			want: 1,
		},
		{
			name: "different grammar",
			cand: output.OutputSpec{Format: output.FormatGrammar, Grammar: "a"},
			ref:  output.OutputSpec{Format: output.FormatGrammar, Grammar: "b"},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Output: tt.cand}
			ref := &prompt.Prompt{Output: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Measure = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFrameMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameFrame)

	tests := []struct {
		name string
		cand frame.Frame
		ref  frame.Frame
		want float64
	}{
		{
			name: "identical modes",
			cand: frame.Frame{Mode: frame.FrameModeAnalytic},
			ref:  frame.Frame{Mode: frame.FrameModeAnalytic},
			want: 0,
		},
		{
			name: "different modes",
			cand: frame.Frame{Mode: frame.FrameModeCreative},
			ref:  frame.Frame{Mode: frame.FrameModeAnalytic},
			want: 1,
		},
		{
			name: "unknown vs real mode",
			cand: frame.Frame{Mode: frame.FrameModeUnknown},
			ref:  frame.Frame{Mode: frame.FrameModeNormative},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Frame: tt.cand}
			ref := &prompt.Prompt{Frame: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Measure = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAudienceMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameAudience)

	tests := []struct {
		name string
		cand audience.Audience
		ref  audience.Audience
		want float64
	}{
		{
			name: "identical expertise",
			cand: audience.Audience{Expertise: 0.5},
			ref:  audience.Audience{Expertise: 0.5},
			want: 0,
		},
		{
			name: "half difference",
			cand: audience.Audience{Expertise: 0.25},
			ref:  audience.Audience{Expertise: 0.75},
			want: 0.5,
		},
		{
			name: "opposite expertise",
			cand: audience.Audience{Expertise: 0},
			ref:  audience.Audience{Expertise: 1},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Audience: tt.cand}
			ref := &prompt.Prompt{Audience: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

func TestExamplesMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameExamples)

	tests := []struct {
		name string
		cand []examples.Example
		ref  []examples.Example
		want float64
	}{
		{
			name: "identical tag sets",
			cand: []examples.Example{{In: "a", Out: "b", Tags: []string{"x", "y"}}},
			ref:  []examples.Example{{In: "a", Out: "b", Tags: []string{"x", "y"}}},
			want: 0,
		},
		{
			name: "half the reference tags covered",
			cand: []examples.Example{{Tags: []string{"x"}}},
			ref:  []examples.Example{{Tags: []string{"x", "y"}}},
			want: 0.5,
		},
		{
			name: "empty candidate against non-empty reference",
			cand: nil,
			ref:  []examples.Example{{Tags: []string{"x"}}},
			want: 1,
		},
		{
			name: "empty reference yields no loss",
			cand: []examples.Example{{Tags: []string{"x"}}},
			ref:  nil,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Examples: tt.cand}
			ref := &prompt.Prompt{Examples: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

func TestNegativeMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameNegative)

	tests := []struct {
		name string
		cand []examples.AntiExample
		ref  []examples.AntiExample
		want float64
	}{
		{
			name: "identical tag sets",
			cand: []examples.AntiExample{{Text: "a", Why: "b", Tags: []string{"x", "y"}}},
			ref:  []examples.AntiExample{{Text: "a", Why: "b", Tags: []string{"x", "y"}}},
			want: 0,
		},
		{
			name: "half the reference tags covered",
			cand: []examples.AntiExample{{Tags: []string{"x"}}},
			ref:  []examples.AntiExample{{Tags: []string{"x", "y"}}},
			want: 0.5,
		},
		{
			name: "empty candidate against non-empty reference",
			cand: nil,
			ref:  []examples.AntiExample{{Tags: []string{"x"}}},
			want: 1,
		},
		{
			name: "empty reference yields no loss",
			cand: []examples.AntiExample{{Tags: []string{"x"}}},
			ref:  nil,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Negative: tt.cand}
			ref := &prompt.Prompt{Negative: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

func TestReasoningMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameReasoning)

	tests := []struct {
		name string
		cand reasoning.ReasoningLevel
		ref  reasoning.ReasoningLevel
		want float64
	}{
		{
			name: "identical level",
			cand: reasoning.ReasoningFull,
			ref:  reasoning.ReasoningFull,
			want: 0,
		},
		{
			name: "one step apart",
			cand: reasoning.ReasoningBrief,
			ref:  reasoning.ReasoningFull,
			want: 1.0 / 3.0,
		},
		{
			name: "none vs tree is the full range",
			cand: reasoning.ReasoningNone,
			ref:  reasoning.ReasoningTree,
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Reasoning: tt.cand}
			ref := &prompt.Prompt{Reasoning: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

func TestFallbackMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameFallback)

	tests := []struct {
		name string
		cand fallback.FallbackPolicy
		ref  fallback.FallbackPolicy
		want float64
	}{
		{
			name: "identical policies",
			cand: fallback.FallbackPolicy{OnMissing: "ask", OnAmbiguous: "assume", OnRefuse: "decline"},
			ref:  fallback.FallbackPolicy{OnMissing: "ask", OnAmbiguous: "assume", OnRefuse: "decline"},
			want: 0,
		},
		{
			name: "different on_missing",
			cand: fallback.FallbackPolicy{OnMissing: "guess"},
			ref:  fallback.FallbackPolicy{OnMissing: "ask"},
			want: 1,
		},
		{
			name: "zero value vs one rule set",
			cand: fallback.FallbackPolicy{},
			ref:  fallback.FallbackPolicy{OnRefuse: "decline"},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Fallback: tt.cand}
			ref := &prompt.Prompt{Fallback: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Measure = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerationMeasure(t *testing.T) {
	m := mustLookup(t, measure.NameGeneration)

	tests := []struct {
		name string
		cand generation.GenerationParams
		ref  generation.GenerationParams
		want float64
	}{
		{
			name: "identical parameters",
			cand: generation.GenerationParams{Temperature: 0.7, TopP: 0.9, TopK: 40, MaxTokens: 512},
			ref:  generation.GenerationParams{Temperature: 0.7, TopP: 0.9, TopK: 40, MaxTokens: 512},
			want: 0,
		},
		{
			// A single scalar delta of 0.6 over the six continuous fields is
			// 0.6 / 6 = 0.1.
			name: "single scalar delta",
			cand: generation.GenerationParams{Temperature: 0.8},
			ref:  generation.GenerationParams{Temperature: 0.2},
			want: 0.1,
		},
		{
			// All six fields differ: (1 + 1 + 6 + 2 + 2 + 6) / 6 = 3.
			name: "all fields differ",
			cand: generation.GenerationParams{
				Temperature:      1,
				TopP:             1,
				TopK:             6,
				FrequencyPenalty: 2,
				PresencePenalty:  2,
				MaxTokens:        6,
			},
			ref:  generation.GenerationParams{},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := prompt.Prompt{Generation: tt.cand}
			ref := &prompt.Prompt{Generation: tt.ref}

			got, err := m.Measure(context.Background(), p, ref)
			if err != nil {
				t.Fatalf("Measure returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Measure = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

// TestMeasuresRequireReference pins that every reference-dependent measure
// rejects a nil reference with a descriptive error.
func TestMeasuresRequireReference(t *testing.T) {
	names := []string{
		measure.NameTask,
		measure.NameFrame,
		measure.NameAudience,
		measure.NameStyle,
		measure.NameTone,
		measure.NameOutput,
		measure.NameExamples,
		measure.NameNegative,
		measure.NameReasoning,
		measure.NameFallback,
		measure.NameGeneration,
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			m := mustLookup(t, name)

			got, err := m.Measure(context.Background(), prompt.Prompt{}, nil)
			if err == nil {
				t.Fatalf("Measure(%s) with nil ref = %v, want error", name, got)
			}
			if !strings.Contains(err.Error(), name) {
				t.Errorf("Measure(%s) error = %q, want it to name the component", name, err)
			}
		})
	}
}

func TestNamesIsCompleteAndSorted(t *testing.T) {
	want := []string{
		measure.NameAudience,
		measure.NameContext,
		measure.NameExamples,
		measure.NameFallback,
		measure.NameFrame,
		measure.NameGeneration,
		measure.NameNegative,
		measure.NameOutput,
		measure.NameReasoning,
		measure.NameStyle,
		measure.NameTask,
		measure.NameTone,
	}

	got := measure.Names()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Names() = %v, want %v", got, want)
	}
	if !slices.IsSorted(got) {
		t.Errorf("Names() = %v, want sorted", got)
	}
}

func TestNamesIsDeterministic(t *testing.T) {
	if !reflect.DeepEqual(measure.Names(), measure.Names()) {
		t.Errorf("Names() is not deterministic: %v vs %v", measure.Names(), measure.Names())
	}
}

func TestLookup(t *testing.T) {
	for _, name := range measure.Names() {
		if _, ok := measure.Lookup(name); !ok {
			t.Errorf("Lookup(%q) = not found, want found", name)
		}
	}

	if _, ok := measure.Lookup("no_such_component"); ok {
		t.Errorf("Lookup(%q) = found, want not found", "no_such_component")
	}
}

// TestRegistryValuesImplementMeasure pins that every registered value is usable
// through the Measure interface.
func TestRegistryValuesImplementMeasure(t *testing.T) {
	for _, name := range measure.Names() {
		if m := mustLookup(t, name); m == nil {
			t.Errorf("Lookup(%q) = nil, want a Measure", name)
		}
	}
}

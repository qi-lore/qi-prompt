// Package loss_test verifies the composite objective L(P) = Σᵢ wᵢ·Lᵢ(P) + λ·Ω(P)
// black-box: that Weights validates non-negativity (wᵢ ≥ 0) for every component,
// that Regularizer evaluates the documented Ω(P) proxy from the prompt's own
// token, constraint and example counts, and that Composite.Eval sums the
// weighted component losses — aggregating acceptance scenarios AS-1, AS-2 and
// AS-3 — plus λ·Ω(P), deterministically (spec §4.4, FR-04; constitution P7).
package loss_test

import (
	"context"
	"errors"
	"math"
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
	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/reasoning"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// testTime is the fixed Freshness used by the context fixture, so the context
// measure — and therefore the composite — is deterministic and independent of
// the clock.
var testTime = time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

// styleDistanceAS1 is the AS-1 style component: the L2 distance between the
// candidate style {formality:0.7, technicality:0.8} and the reference
// {formality:0.5, technicality:0.5}, i.e. sqrt(0.13).
var styleDistanceAS1 = math.Sqrt(0.13)

// styleAxesAS1 and refStyleAxesAS1 are the AS-1 fixture axes.
var (
	styleAxesAS1    = map[string]float64{"formality": 0.7, "technicality": 0.8}
	refStyleAxesAS1 = map[string]float64{"formality": 0.5, "technicality": 0.5}
)

func mustStyle(t *testing.T, axes map[string]float64) style.Style {
	t.Helper()
	return style.Style{Axes: axes, Range: vector.Unit01}
}

func mustTone(t *testing.T, axes map[string]float64) tone.Tone {
	t.Helper()
	return tone.Tone{Axes: axes, Range: vector.UnitPM1}
}

func mustPredicates(t *testing.T, names ...string) []constraints.Predicate {
	t.Helper()

	preds, err := constraints.FromNames(names)
	if err != nil {
		t.Fatalf("FromNames(%v) returned error: %v", names, err)
	}
	return preds
}

func mustSchema(t *testing.T, doc string) *output.Schema {
	t.Helper()

	schema, err := output.ParseSchema([]byte(doc))
	if err != nil {
		t.Fatalf("ParseSchema(%q) returned error: %v", doc, err)
	}
	return schema
}

func TestWeightsValidate(t *testing.T) {
	tests := []struct {
		name      string
		weights   loss.Weights
		wantErr   bool
		component string
	}{
		{name: "zero value", weights: loss.Weights{}},
		{
			name: "all positive",
			weights: loss.Weights{
				Task: 1, Context: 2, Frame: 3, Audience: 4, Style: 5, Tone: 6,
				Output: 7, Examples: 8, Negative: 9, Reasoning: 10, Fallback: 11,
				Generation: 12, Format: 13, Constraints: 14,
			},
		},
		{name: "negative task", weights: loss.Weights{Task: -1}, wantErr: true, component: "task"},
		{name: "negative context", weights: loss.Weights{Context: -0.1}, wantErr: true, component: "context"},
		{name: "negative frame", weights: loss.Weights{Frame: -1}, wantErr: true, component: "frame"},
		{name: "negative audience", weights: loss.Weights{Audience: -1}, wantErr: true, component: "audience"},
		{name: "negative style", weights: loss.Weights{Style: -0.5}, wantErr: true, component: "style"},
		{name: "negative tone", weights: loss.Weights{Tone: -2}, wantErr: true, component: "tone"},
		{name: "negative output", weights: loss.Weights{Output: -1}, wantErr: true, component: "output"},
		{name: "negative examples", weights: loss.Weights{Examples: -1}, wantErr: true, component: "examples"},
		{name: "negative negative-examples", weights: loss.Weights{Negative: -1}, wantErr: true, component: "negative"},
		{name: "negative reasoning", weights: loss.Weights{Reasoning: -1}, wantErr: true, component: "reasoning"},
		{name: "negative fallback", weights: loss.Weights{Fallback: -1}, wantErr: true, component: "fallback"},
		{name: "negative generation", weights: loss.Weights{Generation: -1}, wantErr: true, component: "generation"},
		{name: "negative format", weights: loss.Weights{Format: -3}, wantErr: true, component: "format"},
		{name: "negative constraints", weights: loss.Weights{Constraints: -4}, wantErr: true, component: "constraints"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.weights.Validate()

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want an error naming %q", tt.component)
			}
			if quoted := `"` + tt.component + `"`; !strings.Contains(err.Error(), quoted) {
				t.Errorf("Validate() error = %q, want it to name %q", err, tt.component)
			}
		})
	}
}

func TestTokenCount(t *testing.T) {
	p := prompt.Prompt{
		Task: task.Task{
			Verb:   "Summarize",
			Object: "the quarterly report",
			Params: map[string]string{"lang": "en"},
		},
		Context: ctxpkg.Context{
			{Text: "revenue grew"},
			{Text: "costs fell"},
		},
	}

	// 1 (Summarize) + 3 (the quarterly report) + 1 (en) + 2 + 2 = 9.
	const want = 9
	if got := loss.TokenCount(p); got != want {
		t.Errorf("TokenCount = %d, want %d", got, want)
	}

	if got := loss.TokenCount(prompt.Prompt{}); got != 0 {
		t.Errorf("TokenCount(empty) = %d, want 0", got)
	}
}

func TestRegularizerEval(t *testing.T) {
	// textual carries 3 tokens (Summarize + the report), 2 constraints and 2
	// examples, so |K| and |E| are both 2.
	textual := prompt.Prompt{
		Task:        task.Task{Verb: "Summarize", Object: "the report"},
		Constraints: mustPredicates(t, "no_hedging", "must_cite"),
		Examples: []examples.Example{
			{Tags: []string{"a"}},
			{Tags: []string{"b"}},
		},
	}

	tests := []struct {
		name string
		r    loss.Regularizer
		p    prompt.Prompt
		want float64
	}{
		{name: "zero regularizer", r: loss.Regularizer{}, want: 0},
		{
			name: "tokens only",
			r:    loss.Regularizer{Alpha: 1},
			p:    prompt.Prompt{Task: task.Task{Verb: "Summarize", Object: "the report"}},
			want: 3,
		},
		{
			name: "counts only",
			r:    loss.Regularizer{Beta: 2, Gamma: 3},
			p:    textual,
			want: 2*2 + 3*2,
		},
		{
			name: "all terms",
			r:    loss.Regularizer{Alpha: 1, Beta: 10, Gamma: 100},
			p:    textual,
			want: 3 + 10*2 + 100*2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Eval(tt.p); got != tt.want {
				t.Errorf("Eval = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCompositeEvalAggregate pins the multi-component sum: with a distinct
// weight on every component — all twelve registry measures plus the
// response-conditioned format and constraints terms — Eval equals the
// hand-computed Σ wᵢ·Lᵢ + λ·Ω(P), where |K| = len(p.Constraints),
// |E| = len(p.Examples) and tokens = TokenCount(p).
func TestCompositeEvalAggregate(t *testing.T) {
	p := prompt.Prompt{
		Task:        task.Task{Intent: task.IntentExtract, Verb: "Summarize", Object: "the report"},
		Context:     ctxpkg.Context{{Text: "one", Weight: 1, Source: "a", Freshness: testTime}},
		Frame:       frame.Frame{Mode: frame.FrameModeAnalytic},
		Audience:    audience.Audience{Expertise: 0.8},
		Style:       mustStyle(t, styleAxesAS1),
		Tone:        mustTone(t, map[string]float64{"warmth": 0.2}),
		Constraints: mustPredicates(t, "no_hedging", "must_cite"),
		Output:      output.OutputSpec{Format: output.FormatSchema, Schema: mustSchema(t, `{"type":"object"}`)},
		Examples:    []examples.Example{{Tags: []string{"a", "b"}}},
		Negative:    []examples.AntiExample{{Tags: []string{"x"}}},
		Reasoning:   reasoning.ReasoningFull,
		Fallback:    fallback.FallbackPolicy{OnMissing: "ask"},
		Generation:  generation.GenerationParams{Temperature: 0.5},
	}
	ref := &prompt.Prompt{
		Task:       task.Task{Intent: task.IntentClassify},
		Frame:      frame.Frame{Mode: frame.FrameModeCreative},
		Audience:   audience.Audience{Expertise: 0.5},
		Style:      mustStyle(t, refStyleAxesAS1),
		Tone:       mustTone(t, map[string]float64{"warmth": 0.5}),
		Output:     output.OutputSpec{},
		Examples:   []examples.Example{{Tags: []string{"a", "b", "c"}}},
		Negative:   []examples.AntiExample{{Tags: []string{"x", "y"}}},
		Reasoning:  reasoning.ReasoningBrief,
		Fallback:   fallback.FallbackPolicy{OnMissing: "guess"},
		Generation: generation.GenerationParams{Temperature: 0.2},
	}

	weights := loss.Weights{
		Task: 1, Context: 2, Frame: 3, Audience: 4, Style: 5, Tone: 6,
		Output: 7, Examples: 8, Negative: 9, Reasoning: 10, Fallback: 11,
		Generation: 12, Format: 13, Constraints: 14,
	}
	const lambda = 0.5
	c := loss.Composite{
		Weights:     weights,
		Lambda:      lambda,
		Regularizer: loss.Regularizer{Alpha: 1, Beta: 2, Gamma: 3},
	}
	// "not json" violates the schema (format = 1) and must_cite (constraints =
	// 0.5: no_hedging is satisfied, must_cite is violated).
	response := "not json"

	got, err := c.Eval(context.Background(), p, ref, response)
	if err != nil {
		t.Fatalf("Eval returned error: %v", err)
	}

	// Per-component losses, computed by hand from spec §4.3.
	const (
		taskLoss       = 1.0       // intent differs: extract vs classify
		contextLoss    = 0.5       // 1 − Sufficiency = 1 − 0.5
		frameLoss      = 1.0       // analytic vs creative
		audienceLoss   = 0.3       // |0.8 − 0.5|
		toneLoss       = 0.3       // |0.2 − 0.5|
		outputLoss     = 1.0       // the two OutputSpecs differ
		examplesLoss   = 1.0 / 3.0 // Coverage 2/3: {a,b} covers {a,b,c}
		negativeLoss   = 0.5       // Coverage 1/2: {x} covers {x,y}
		reasoningLoss  = 1.0 / 3.0 // |2 − 1| / 3 (Full vs Brief)
		fallbackLoss   = 1.0       // OnMissing differs: ask vs guess
		generationLoss = 0.05      // |0.5 − 0.2| / 6
		formatLoss     = 1.0       // "not json" violates the schema
		consLoss       = 0.5       // no_hedging satisfied, must_cite violated
	)
	styleLoss := styleDistanceAS1

	// Ω(P) = α·tokens(P) + β·|K| + γ·|E| = 1·4 + 2·2 + 3·1.
	const omega = 1*4 + 2*2 + 3*1

	want := weights.Task*taskLoss +
		weights.Context*contextLoss +
		weights.Frame*frameLoss +
		weights.Audience*audienceLoss +
		weights.Style*styleLoss +
		weights.Tone*toneLoss +
		weights.Output*outputLoss +
		weights.Examples*examplesLoss +
		weights.Negative*negativeLoss +
		weights.Reasoning*reasoningLoss +
		weights.Fallback*fallbackLoss +
		weights.Generation*generationLoss +
		weights.Format*formatLoss +
		weights.Constraints*consLoss +
		lambda*omega

	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Eval = %v, want ≈ %v", got, want)
	}
}

// TestCompositeEvalComponents pins each weight to its component: a single
// non-zero weight selects exactly one term of the objective.
func TestCompositeEvalComponents(t *testing.T) {
	schemaSpec := output.OutputSpec{
		Format: output.FormatSchema,
		Schema: mustSchema(t, `{"type":"object"}`),
	}

	tests := []struct {
		name     string
		weights  loss.Weights
		p        prompt.Prompt
		ref      *prompt.Prompt
		response string
		want     float64
	}{
		{
			name:    "task differs",
			weights: loss.Weights{Task: 1},
			p:       prompt.Prompt{Task: task.Task{Intent: task.IntentExtract}},
			ref:     &prompt.Prompt{Task: task.Task{Intent: task.IntentClassify}},
			want:    1,
		},
		{
			name:    "context insufficiency",
			weights: loss.Weights{Context: 1},
			p:       prompt.Prompt{Context: ctxpkg.Context{{Text: "one", Weight: 1, Source: "a", Freshness: testTime}}},
			want:    0.5,
		},
		{
			name:    "style distance",
			weights: loss.Weights{Style: 1},
			p:       prompt.Prompt{Style: mustStyle(t, styleAxesAS1)},
			ref:     &prompt.Prompt{Style: mustStyle(t, refStyleAxesAS1)},
			want:    styleDistanceAS1,
		},
		{
			name:    "tone distance",
			weights: loss.Weights{Tone: 1},
			p:       prompt.Prompt{Tone: mustTone(t, map[string]float64{"warmth": 0.2})},
			ref:     &prompt.Prompt{Tone: mustTone(t, map[string]float64{"warmth": 0.5})},
			want:    0.3,
		},
		{
			name:    "output differs",
			weights: loss.Weights{Output: 1},
			p:       prompt.Prompt{Output: schemaSpec},
			ref:     &prompt.Prompt{Output: output.OutputSpec{}},
			want:    1,
		},
		{
			name:    "frame differs",
			weights: loss.Weights{Frame: 1},
			p:       prompt.Prompt{Frame: frame.Frame{Mode: frame.FrameModeAnalytic}},
			ref:     &prompt.Prompt{Frame: frame.Frame{Mode: frame.FrameModeCreative}},
			want:    1,
		},
		{
			name:    "audience expertise gap",
			weights: loss.Weights{Audience: 1},
			p:       prompt.Prompt{Audience: audience.Audience{Expertise: 0.8}},
			ref:     &prompt.Prompt{Audience: audience.Audience{Expertise: 0.3}},
			want:    0.5,
		},
		{
			name:    "examples coverage",
			weights: loss.Weights{Examples: 1},
			p:       prompt.Prompt{Examples: []examples.Example{{Tags: []string{"a", "b"}}}},
			ref:     &prompt.Prompt{Examples: []examples.Example{{Tags: []string{"a", "b", "c"}}}},
			want:    1.0 / 3.0,
		},
		{
			name:    "negative coverage",
			weights: loss.Weights{Negative: 1},
			p:       prompt.Prompt{Negative: []examples.AntiExample{{Tags: []string{"x"}}}},
			ref:     &prompt.Prompt{Negative: []examples.AntiExample{{Tags: []string{"x", "y"}}}},
			want:    0.5,
		},
		{
			name:    "reasoning gap",
			weights: loss.Weights{Reasoning: 1},
			p:       prompt.Prompt{Reasoning: reasoning.ReasoningFull},
			ref:     &prompt.Prompt{Reasoning: reasoning.ReasoningBrief},
			want:    1.0 / 3.0,
		},
		{
			name:    "fallback differs",
			weights: loss.Weights{Fallback: 1},
			p:       prompt.Prompt{Fallback: fallback.FallbackPolicy{OnMissing: "ask"}},
			ref:     &prompt.Prompt{Fallback: fallback.FallbackPolicy{OnMissing: "guess"}},
			want:    1,
		},
		{
			name:    "generation differs",
			weights: loss.Weights{Generation: 1},
			p:       prompt.Prompt{Generation: generation.GenerationParams{Temperature: 0.8}},
			ref:     &prompt.Prompt{Generation: generation.GenerationParams{Temperature: 0.2}},
			want:    0.1,
		},
		{
			name:     "format violated",
			weights:  loss.Weights{Format: 1},
			p:        prompt.Prompt{Output: schemaSpec},
			response: "not json",
			want:     1,
		},
		{
			name:     "format satisfied",
			weights:  loss.Weights{Format: 1},
			p:        prompt.Prompt{Output: schemaSpec},
			response: `{"a":1}`,
			want:     0,
		},
		{
			name:     "constraint loss",
			weights:  loss.Weights{Constraints: 1},
			p:        prompt.Prompt{Constraints: mustPredicates(t, "no_hedging", "must_cite")},
			response: "Perhaps the results are significant [1].",
			want:     0.5,
		},
		{
			name:     "unset weights contribute nothing",
			weights:  loss.Weights{},
			response: "anything at all",
			want:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := loss.Composite{Weights: tt.weights}

			got, err := c.Eval(context.Background(), tt.p, tt.ref, tt.response)
			if err != nil {
				t.Fatalf("Eval returned error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("Eval = %v, want ≈ %v", got, tt.want)
			}
		})
	}
}

// TestCompositeEvalDeterministic pins P7: repeated evaluation of the same inputs
// yields identical values.
func TestCompositeEvalDeterministic(t *testing.T) {
	p := prompt.Prompt{
		Task:        task.Task{Verb: "Summarize", Object: "the report"},
		Style:       mustStyle(t, styleAxesAS1),
		Constraints: mustPredicates(t, "no_hedging", "must_cite"),
		Examples:    []examples.Example{{Tags: []string{"a"}}},
		Output:      output.OutputSpec{Format: output.FormatSchema, Schema: mustSchema(t, `{"type":"object"}`)},
	}
	ref := &prompt.Prompt{Style: mustStyle(t, refStyleAxesAS1)}
	c := loss.Composite{
		Weights:     loss.Weights{Style: 1, Format: 1, Constraints: 1},
		Lambda:      1,
		Regularizer: loss.Regularizer{Alpha: 1, Beta: 1, Gamma: 1},
	}
	response := "Perhaps the results are significant [1]."

	first, err := c.Eval(context.Background(), p, ref, response)
	if err != nil {
		t.Fatalf("Eval returned error: %v", err)
	}
	second, err := c.Eval(context.Background(), p, ref, response)
	if err != nil {
		t.Fatalf("Eval returned error: %v", err)
	}
	if first != second {
		t.Errorf("Eval is not deterministic: %v vs %v", first, second)
	}
}

func TestCompositeEvalRejectsNegativeWeight(t *testing.T) {
	c := loss.Composite{Weights: loss.Weights{Style: -1}}

	_, err := c.Eval(context.Background(), prompt.Prompt{}, nil, "")
	if err == nil {
		t.Fatal("Eval = nil error, want an error for a negative weight")
	}
	if !strings.Contains(err.Error(), "style") {
		t.Errorf("Eval error = %q, want it to name the offending component", err)
	}
}

// TestCompositeEvalRequiresReference pins that a weighted reference-dependent
// measure fails fast with a descriptive error when no reference is supplied.
func TestCompositeEvalRequiresReference(t *testing.T) {
	c := loss.Composite{Weights: loss.Weights{Style: 1}}

	_, err := c.Eval(context.Background(), prompt.Prompt{}, nil, "")
	if err == nil {
		t.Fatal("Eval = nil error, want an error for a nil reference")
	}
	if !strings.Contains(err.Error(), "style") {
		t.Errorf("Eval error = %q, want it to name the component", err)
	}
}

// customMeasure is a caller-defined measure, declared here — outside the measure
// package — to exercise the custom-term extension point of the composite
// objective (US-5). It projects the prompt onto its example count scaled by
// scale, so a test can observe that the term was invoked with the prompt itself.
type customMeasure struct {
	scale float64
}

func (m customMeasure) Measure(_ context.Context, p prompt.Prompt, _ *prompt.Prompt) (float64, error) {
	return m.scale * float64(len(p.Examples)), nil
}

// refMeasure is a caller-defined reference-dependent measure: it fails without a
// reference, so it pins that a zero-weight term is never invoked.
type refMeasure struct{}

func (refMeasure) Measure(_ context.Context, _ prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, errors.New("refMeasure: requires a reference prompt")
	}
	return 1, nil
}

// failingMeasure is a caller-defined measure that always fails, so it pins that
// an error from a custom term propagates out of Eval.
type failingMeasure struct{}

func (failingMeasure) Measure(_ context.Context, _ prompt.Prompt, _ *prompt.Prompt) (float64, error) {
	return 0, errors.New("boom")
}

// TestCompositeEvalCustomTerm pins the US-5 extension point: a caller-defined
// measure, supplied through Composite.Terms, is weighted into L(P) alongside the
// built-in components and its contribution flows through Eval.
func TestCompositeEvalCustomTerm(t *testing.T) {
	prompt3Examples := prompt.Prompt{Examples: []examples.Example{
		{Tags: []string{"a"}},
		{Tags: []string{"b"}},
		{Tags: []string{"c"}},
	}}

	t.Run("weighted into L(P)", func(t *testing.T) {
		c := loss.Composite{Terms: []loss.Term{
			{Name: "example_count", Weight: 2, Measure: customMeasure{scale: 1}},
		}}

		got, err := c.Eval(context.Background(), prompt3Examples, nil, "")
		if err != nil {
			t.Fatalf("Eval returned error: %v", err)
		}
		// 2 · (1 · |Examples|) = 2 · 3.
		if want := 6.0; math.Abs(got-want) > 1e-9 {
			t.Errorf("Eval = %v, want %v", got, want)
		}
	})

	t.Run("sums with built-in terms", func(t *testing.T) {
		p := prompt.Prompt{
			Task:     task.Task{Intent: task.IntentExtract},
			Examples: []examples.Example{{Tags: []string{"a"}}},
		}
		ref := &prompt.Prompt{Task: task.Task{Intent: task.IntentClassify}}
		c := loss.Composite{
			Weights: loss.Weights{Task: 1}, // intent differs → 1
			Terms:   []loss.Term{{Name: "example_count", Weight: 3, Measure: customMeasure{scale: 1}}},
		}

		got, err := c.Eval(context.Background(), p, ref, "")
		if err != nil {
			t.Fatalf("Eval returned error: %v", err)
		}
		// task 1·1 + custom 3·1 = 4.
		if want := 4.0; math.Abs(got-want) > 1e-9 {
			t.Errorf("Eval = %v, want %v", got, want)
		}
	})

	t.Run("zero weight is skipped", func(t *testing.T) {
		c := loss.Composite{Terms: []loss.Term{
			{Name: "ref", Weight: 0, Measure: refMeasure{}},
		}}

		got, err := c.Eval(context.Background(), prompt.Prompt{}, nil, "")
		if err != nil {
			t.Fatalf("Eval returned error for a zero-weight term: %v", err)
		}
		if got != 0 {
			t.Errorf("Eval = %v, want 0", got)
		}
	})
}

// TestCompositeEvalCustomTermDeterministic pins P7 for the extension point:
// repeated evaluation of the same inputs yields identical values.
func TestCompositeEvalCustomTermDeterministic(t *testing.T) {
	p := prompt.Prompt{Examples: []examples.Example{{Tags: []string{"a"}}}}
	c := loss.Composite{Terms: []loss.Term{
		{Name: "example_count", Weight: 2.5, Measure: customMeasure{scale: 3}},
	}}

	first, err := c.Eval(context.Background(), p, nil, "")
	if err != nil {
		t.Fatalf("Eval returned error: %v", err)
	}
	second, err := c.Eval(context.Background(), p, nil, "")
	if err != nil {
		t.Fatalf("Eval returned error: %v", err)
	}
	if first != second {
		t.Errorf("Eval is not deterministic: %v vs %v", first, second)
	}
}

// TestCompositeEvalCustomTermRejectsInvalid pins that an illegal custom term
// fails fast: a negative weight or a nil measure is rejected with a descriptive
// error naming the term, so it cannot silently distort the objective.
func TestCompositeEvalCustomTermRejectsInvalid(t *testing.T) {
	tests := []struct {
		name     string
		term     loss.Term
		contains string
	}{
		{
			name:     "negative weight",
			term:     loss.Term{Name: "bad", Weight: -1, Measure: customMeasure{scale: 1}},
			contains: "bad",
		},
		{
			name:     "nil measure",
			term:     loss.Term{Name: "nil", Weight: 1},
			contains: "nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := loss.Composite{Terms: []loss.Term{tt.term}}

			_, err := c.Eval(context.Background(), prompt.Prompt{}, nil, "")
			if err == nil {
				t.Fatal("Eval = nil error, want an error for an invalid term")
			}
			if !strings.Contains(err.Error(), tt.contains) {
				t.Errorf("Eval error = %q, want it to mention %q", err, tt.contains)
			}
		})
	}
}

// TestCompositeEvalCustomTermPropagatesError pins that a measure error surfaces
// unchanged out of Eval.
func TestCompositeEvalCustomTermPropagatesError(t *testing.T) {
	c := loss.Composite{Terms: []loss.Term{
		{Name: "failing", Weight: 1, Measure: failingMeasure{}},
	}}

	_, err := c.Eval(context.Background(), prompt.Prompt{}, nil, "")
	if err == nil {
		t.Fatal("Eval = nil error, want the measure error")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("Eval error = %q, want it to wrap the measure error", err)
	}
}

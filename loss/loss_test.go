// Package loss_test verifies the composite objective L(P) = Σᵢ wᵢ·Lᵢ(P) + λ·Ω(P)
// black-box: that Weights validates non-negativity (wᵢ ≥ 0), that Regularizer
// evaluates the documented Ω(P) proxy, and that Composite.Eval sums the weighted
// component losses — aggregating acceptance scenarios AS-1, AS-2 and AS-3 — plus
// λ·Ω(P), deterministically (spec §4.4, FR-04; constitution P7).
package loss_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/qi-lore/qi-prompt/constraints"
	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/vector"
)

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
			name:    "all positive",
			weights: loss.Weights{Task: 1, Context: 2, Style: 3, Tone: 4, Format: 5, Constraints: 6},
		},
		{name: "negative task", weights: loss.Weights{Task: -1}, wantErr: true, component: "task"},
		{name: "negative context", weights: loss.Weights{Context: -0.1}, wantErr: true, component: "context"},
		{name: "negative style", weights: loss.Weights{Style: -0.5}, wantErr: true, component: "style"},
		{name: "negative tone", weights: loss.Weights{Tone: -2}, wantErr: true, component: "tone"},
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
			if !strings.Contains(err.Error(), tt.component) {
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
	textual := prompt.Prompt{Task: task.Task{Verb: "Summarize", Object: "the report"}}

	tests := []struct {
		name   string
		r      loss.Regularizer
		p      prompt.Prompt
		counts loss.Counts
		want   float64
	}{
		{name: "zero regularizer", r: loss.Regularizer{}, want: 0},
		{
			name: "tokens only",
			r:    loss.Regularizer{Alpha: 1},
			p:    textual,
			want: 3,
		},
		{
			name:   "counts only",
			r:      loss.Regularizer{Beta: 2, Gamma: 3},
			counts: loss.Counts{Constraints: 2, Examples: 4},
			want:   2*2 + 3*4,
		},
		{
			name:   "all terms",
			r:      loss.Regularizer{Alpha: 1, Beta: 10, Gamma: 100},
			p:      textual,
			counts: loss.Counts{Constraints: 2, Examples: 4},
			want:   3 + 10*2 + 100*4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Eval(tt.p, tt.counts); got != tt.want {
				t.Errorf("Eval = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCompositeEvalAggregate pins the AS-1..AS-3 aggregate: with per-component
// weights {style:a, format:b, constraints:c}, regularizer weight λ and
// regularizer Ω, Eval equals a·√0.13 + b·1.0 + c·0.5 + λ·Ω(P).
func TestCompositeEvalAggregate(t *testing.T) {
	p := prompt.Prompt{
		Task:   task.Task{Verb: "Summarize", Object: "the report"},
		Style:  mustStyle(t, styleAxesAS1),
		Output: output.OutputSpec{Format: output.FormatSchema, Schema: mustSchema(t, `{"type":"object"}`)},
	}
	ref := &prompt.Prompt{Style: mustStyle(t, refStyleAxesAS1)}

	const (
		aStyle       = 2.0
		bFormat      = 3.0
		cConstraints = 4.0
		lambda       = 0.5
	)
	c := loss.Composite{
		Weights:     loss.Weights{Style: aStyle, Format: bFormat, Constraints: cConstraints},
		Lambda:      lambda,
		Regularizer: loss.Regularizer{Alpha: 1, Beta: 1, Gamma: 1},
		Constraints: mustPredicates(t, "no_hedging", "must_cite"),
	}
	response := "Perhaps the results are significant [1]."

	got, err := c.Eval(context.Background(), p, ref, response)
	if err != nil {
		t.Fatalf("Eval returned error: %v", err)
	}

	// Ω(P) = α·tokens(P) + β·|K| + γ·|E| = 1·3 + 1·2 + 1·0 = 5.
	const omega = 5
	want := aStyle*styleDistanceAS1 + bFormat*1.0 + cConstraints*0.5 + lambda*omega
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Eval = %v, want ≈ %v", got, want)
	}
}

func TestCompositeEvalComponents(t *testing.T) {
	schemaSpec := output.OutputSpec{
		Format: output.FormatSchema,
		Schema: mustSchema(t, `{"type":"object"}`),
	}

	tests := []struct {
		name     string
		weights  loss.Weights
		styleP   prompt.Prompt
		output   output.OutputSpec
		preds    []constraints.Predicate
		response string
		want     float64
	}{
		{
			name:    "AS-1 style",
			weights: loss.Weights{Style: 1},
			styleP:  prompt.Prompt{Style: mustStyle(t, styleAxesAS1)},
			want:    styleDistanceAS1,
		},
		{
			name:     "AS-2 format violated",
			weights:  loss.Weights{Format: 1},
			output:   schemaSpec,
			response: "not json",
			want:     1,
		},
		{
			name:     "AS-2 format satisfied",
			weights:  loss.Weights{Format: 1},
			output:   schemaSpec,
			response: `{"a":1}`,
			want:     0,
		},
		{
			name:     "AS-3 constraints",
			weights:  loss.Weights{Constraints: 1},
			preds:    mustPredicates(t, "no_hedging", "must_cite"),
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

	ref := &prompt.Prompt{Style: mustStyle(t, refStyleAxesAS1)}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := tt.styleP
			p.Output = tt.output

			c := loss.Composite{Weights: tt.weights, Constraints: tt.preds}

			got, err := c.Eval(context.Background(), p, ref, tt.response)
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
		Task:   task.Task{Verb: "Summarize", Object: "the report"},
		Style:  mustStyle(t, styleAxesAS1),
		Output: output.OutputSpec{Format: output.FormatSchema, Schema: mustSchema(t, `{"type":"object"}`)},
	}
	ref := &prompt.Prompt{Style: mustStyle(t, refStyleAxesAS1)}
	c := loss.Composite{
		Weights:     loss.Weights{Style: 1, Format: 1, Constraints: 1},
		Lambda:      1,
		Regularizer: loss.Regularizer{Alpha: 1, Beta: 1, Gamma: 1},
		Constraints: mustPredicates(t, "no_hedging", "must_cite"),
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

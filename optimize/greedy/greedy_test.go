// Package greedy_test verifies the deterministic greedy hill-climb reference
// optimizer black-box: that Run strictly lowers the dataset loss on a toy
// dataset (AS-5), that it varies each of the prompt's numeric coordinates, that
// it is deterministic and preserves Meta, and that its options are validated at
// construction.
package greedy_test

import (
	"context"
	"math"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/audience"
	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/optimize"
	"github.com/qi-lore/qi-prompt/optimize/greedy"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/reasoning"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// styleOf builds a unit-range style vector.
func styleOf(axes map[string]float64) style.Style {
	return style.Style{Axes: axes, Range: vector.Unit01}
}

// toneOf builds a signed-range tone vector.
func toneOf(axes map[string]float64) tone.Tone {
	return tone.Tone{Axes: axes, Range: vector.UnitPM1}
}

// toyFixture is the AS-5 toy dataset: a single reference prompt the candidate
// starts away from on both style and tone, scored by a composite weighting only
// those two components.
func toyFixture() (prompt.Prompt, loss.Composite, optimize.Dataset) {
	ref := &prompt.Prompt{
		Style: styleOf(map[string]float64{"formality": 0.5, "technicality": 0.5}),
		Tone:  toneOf(map[string]float64{"warmth": 0.4}),
	}
	d := optimize.Dataset{Samples: []optimize.Sample{{Ref: ref}}}
	p := prompt.Prompt{
		Style: styleOf(map[string]float64{"formality": 0.0, "technicality": 0.0}),
		Tone:  toneOf(map[string]float64{"warmth": 0.0}),
		Meta:  prompt.Meta{ID: "seed", Version: "1", Tags: []string{"toy"}},
	}
	l := loss.Composite{Weights: loss.Weights{Style: 1, Tone: 1}}
	return p, l, d
}

// TestRunImprovesLoss pins AS-5: Run returns a prompt whose dataset loss is
// strictly lower than the initial loss, and the returned snapshot agrees.
func TestRunImprovesLoss(t *testing.T) {
	ctx := context.Background()
	p, l, d := toyFixture()

	initial, err := d.Loss(ctx, l, p)
	if err != nil {
		t.Fatalf("initial Loss returned error: %v", err)
	}

	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	got, snap, err := opt.Run(ctx, p, l, d)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if !(snap.Final < snap.Initial) {
		t.Fatalf("AS-5: final loss %v is not < initial loss %v", snap.Final, snap.Initial)
	}
	if snap.Initial != initial {
		t.Errorf("snapshot initial = %v, want %v", snap.Initial, initial)
	}

	recomputed, err := d.Loss(ctx, l, got)
	if err != nil {
		t.Fatalf("recomputed Loss returned error: %v", err)
	}
	if math.Abs(recomputed-snap.Final) > 1e-12 {
		t.Errorf("snapshot final = %v, but the returned prompt scores %v", snap.Final, recomputed)
	}
}

// TestRunPreservesMetaAndInput pins the Meta-immutability decision and that Run
// never mutates the caller's prompt (its shared maps are cloned).
func TestRunPreservesMetaAndInput(t *testing.T) {
	ctx := context.Background()
	p, l, d := toyFixture()

	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	got, _, err := opt.Run(ctx, p, l, d)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if !reflect.DeepEqual(got.Meta, p.Meta) {
		t.Errorf("Meta = %+v, want it unchanged as %+v", got.Meta, p.Meta)
	}
	// The returned prompt is expected to have moved toward the reference; the
	// caller's prompt must not have been mutated through a shared map.
	if p.Style.Axes["formality"] != 0.0 {
		t.Errorf("the caller's prompt was mutated: formality = %v, want 0", p.Style.Axes["formality"])
	}
	if p.Tone.Axes["warmth"] != 0.0 {
		t.Errorf("the caller's prompt was mutated: warmth = %v, want 0", p.Tone.Axes["warmth"])
	}
}

// TestRunDeterministic pins P7: two runs on the same inputs produce identical
// prompts and snapshots.
func TestRunDeterministic(t *testing.T) {
	ctx := context.Background()
	p, l, d := toyFixture()

	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	first, snap1, err := opt.Run(ctx, p, l, d)
	if err != nil {
		t.Fatalf("first Run returned error: %v", err)
	}
	second, snap2, err := opt.Run(ctx, p, l, d)
	if err != nil {
		t.Fatalf("second Run returned error: %v", err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Errorf("Run is not deterministic:\nfirst  = %+v\nsecond = %+v", first, second)
	}
	if snap1 != snap2 {
		t.Errorf("snapshots differ: %+v vs %+v", snap1, snap2)
	}
}

// TestRunVariesEveryCoordinate pins that each numeric coordinate the optimizer
// may vary can actually lower a loss that depends on it.
func TestRunVariesEveryCoordinate(t *testing.T) {
	tests := []struct {
		name string
		p    prompt.Prompt
		ref  *prompt.Prompt
		w    loss.Weights
	}{
		{
			name: "style axis",
			p:    prompt.Prompt{Style: styleOf(map[string]float64{"formality": 0})},
			ref:  &prompt.Prompt{Style: styleOf(map[string]float64{"formality": 0.5})},
			w:    loss.Weights{Style: 1},
		},
		{
			name: "tone axis",
			p:    prompt.Prompt{Tone: toneOf(map[string]float64{"warmth": 0})},
			ref:  &prompt.Prompt{Tone: toneOf(map[string]float64{"warmth": -0.5})},
			w:    loss.Weights{Tone: 1},
		},
		{
			name: "audience expertise",
			p:    prompt.Prompt{Audience: audience.Audience{Expertise: 0}},
			ref:  &prompt.Prompt{Audience: audience.Audience{Expertise: 0.7}},
			w:    loss.Weights{Audience: 1},
		},
		{
			name: "reasoning level",
			p:    prompt.Prompt{Reasoning: reasoning.ReasoningNone},
			ref:  &prompt.Prompt{Reasoning: reasoning.ReasoningFull},
			w:    loss.Weights{Reasoning: 1},
		},
	}

	ctx := context.Background()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := optimize.Dataset{Samples: []optimize.Sample{{Ref: tt.ref}}}
			l := loss.Composite{Weights: tt.w}

			opt, err := greedy.New()
			if err != nil {
				t.Fatalf("New returned error: %v", err)
			}

			_, snap, err := opt.Run(ctx, tt.p, l, d)
			if err != nil {
				t.Fatalf("Run returned error: %v", err)
			}
			if !(snap.Final < snap.Initial) {
				t.Errorf("final loss %v is not < initial loss %v", snap.Final, snap.Initial)
			}
			if snap.Steps == 0 {
				t.Errorf("Steps = 0, want at least one accepted improvement")
			}
		})
	}
}

// TestRunNoSamples checks that an empty dataset leaves the prompt unchanged:
// there is nothing to score against.
func TestRunNoSamples(t *testing.T) {
	ctx := context.Background()
	p := prompt.Prompt{
		Style: styleOf(map[string]float64{"formality": 0.25}),
		Meta:  prompt.Meta{ID: "empty"},
	}
	l := loss.Composite{Weights: loss.Weights{Style: 1}}

	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	got, snap, err := opt.Run(ctx, p, l, optimize.Dataset{})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !reflect.DeepEqual(got, p) {
		t.Errorf("Run changed the prompt: %+v, want %+v", got, p)
	}
	if snap != (optimize.LossSnapshot{}) {
		t.Errorf("snapshot = %+v, want the zero value", snap)
	}
}

// TestRunAlreadyOptimal checks that a prompt that already matches the reference
// is returned unchanged with no accepted steps.
func TestRunAlreadyOptimal(t *testing.T) {
	ctx := context.Background()
	ref := &prompt.Prompt{Style: styleOf(map[string]float64{"formality": 0.5})}
	d := optimize.Dataset{Samples: []optimize.Sample{{Ref: ref}}}
	p := prompt.Prompt{Style: styleOf(map[string]float64{"formality": 0.5})}
	l := loss.Composite{Weights: loss.Weights{Style: 1}}

	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	got, snap, err := opt.Run(ctx, p, l, d)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if snap.Steps != 0 {
		t.Errorf("Steps = %d, want 0", snap.Steps)
	}
	if snap.Final != snap.Initial {
		t.Errorf("final %v != initial %v, want equal", snap.Final, snap.Initial)
	}
	if !reflect.DeepEqual(got, p) {
		t.Errorf("Run changed an already-optimal prompt: %+v, want %+v", got, p)
	}
}

// TestRunRespectsMaxSteps pins that the step budget bounds the accepted steps.
func TestRunRespectsMaxSteps(t *testing.T) {
	ctx := context.Background()
	p, l, d := toyFixture()

	opt, err := greedy.New(greedy.WithMaxSteps(1))
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	_, snap, err := opt.Run(ctx, p, l, d)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if snap.Steps > 1 {
		t.Errorf("Steps = %d, want <= 1", snap.Steps)
	}
	if !(snap.Final < snap.Initial) {
		t.Errorf("one step should still improve: final %v, initial %v", snap.Final, snap.Initial)
	}
}

// TestRunCanceledContext pins that a canceled context stops the search and is
// reported as an error.
func TestRunCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	p, l, d := toyFixture()
	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if _, _, err := opt.Run(ctx, p, l, d); err == nil {
		t.Fatal("Run = nil error, want a cancellation error")
	}
}

// TestNewValidatesOptions pins that invalid configuration fails at construction.
func TestNewValidatesOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  greedy.Option
	}{
		{name: "zero step", opt: greedy.WithStep(0)},
		{name: "negative step", opt: greedy.WithStep(-0.1)},
		{name: "negative max steps", opt: greedy.WithMaxSteps(-1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := greedy.New(tt.opt); err == nil {
				t.Fatal("New = nil error, want a validation error")
			}
		})
	}

	if _, err := greedy.New(greedy.WithStep(0.25), greedy.WithMaxSteps(10)); err != nil {
		t.Errorf("New with valid options returned error: %v", err)
	}
}

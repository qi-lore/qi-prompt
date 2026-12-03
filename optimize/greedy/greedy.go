// Package greedy implements the deterministic greedy hill-climb reference
// optimizer for a prompt.Prompt: given a candidate prompt, a composite loss and
// a dataset, it repeatedly applies the single local edit that lowers the dataset
// loss the most, until no edit improves or a step budget is reached.
//
// The optimizer varies the prompt's numeric coordinates — the style and tone
// axes, the audience expertise and the reasoning level — and leaves the rest of
// the record, including Meta, untouched (Meta is immutable during optimization,
// spec §7). Every move is a pure function of its inputs (P7): the search
// consults neither the wall clock nor randomness, so two runs on the same inputs
// return the identical prompt and snapshot. It imports no provider SDK (FR-12).
package greedy

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/optimize"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/reasoning"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/tone"
)

// The default configuration of an Optimizer: a step of 0.1 per coordinate and a
// budget of 100 accepted improvements, enough for the reference optimizer to
// converge on a small toy dataset.
const (
	defaultStep     = 0.1
	defaultMaxSteps = 100
)

// Optimizer is the deterministic greedy hill-climb reference optimizer. It
// satisfies optimize.Optimizer.
//
// An Optimizer is immutable after construction and therefore safe for concurrent
// use: New validates its configuration and Run keeps all state on the stack.
type Optimizer struct {
	step     float64
	maxSteps int
}

// Compile-time assurance that Optimizer satisfies the optimization boundary.
var _ optimize.Optimizer = (*Optimizer)(nil)

// Option configures an Optimizer. An option returns an error when its argument
// is invalid, so a bad configuration fails at construction (New) rather than
// mid-search.
type Option func(*Optimizer) error

// WithStep sets the distance a single coordinate is moved per proposal. The step
// must be positive; a non-positive value is rejected by New.
func WithStep(step float64) Option {
	return func(o *Optimizer) error {
		if !(step > 0) {
			return fmt.Errorf("greedy: step must be positive, got %v", step)
		}
		o.step = step
		return nil
	}
}

// WithMaxSteps sets the step budget: the maximum number of improvements Run may
// accept before stopping. The budget must be non-negative; a negative value is
// rejected by New. A budget of 0 accepts no improvement.
func WithMaxSteps(maxSteps int) Option {
	return func(o *Optimizer) error {
		if maxSteps < 0 {
			return fmt.Errorf("greedy: max steps must be non-negative, got %d", maxSteps)
		}
		o.maxSteps = maxSteps
		return nil
	}
}

// New returns an Optimizer configured by opts, defaulting to a step of 0.1 and a
// budget of 100 accepted improvements. It returns an error when an option's
// argument is invalid, so an illegal configuration never reaches Run.
func New(opts ...Option) (*Optimizer, error) {
	o := &Optimizer{step: defaultStep, maxSteps: defaultMaxSteps}
	for _, opt := range opts {
		if err := opt(o); err != nil {
			return nil, err
		}
	}
	return o, nil
}

// Run implements optimize.Optimizer: it hill-climbs p against the dataset loss
// and returns the best prompt found together with a LossSnapshot of the initial
// and final loss and the number of accepted steps.
//
// On each step it proposes one local edit per coordinate in a deterministic
// order, evaluates every proposal, and adopts the single proposal that most
// lowers the loss; it stops when no proposal lowers it or the budget is
// exhausted. Because the accepted loss strictly decreases each step, the search
// always terminates. Run preserves p's Meta and never mutates p (its shared maps
// are cloned before a move). An empty dataset yields no loss to lower, so p is
// returned unchanged. It checks ctx between steps and returns a wrapped
// cancellation error when ctx is done.
func (o *Optimizer) Run(ctx context.Context, p prompt.Prompt, l loss.Composite, d optimize.Dataset) (prompt.Prompt, optimize.LossSnapshot, error) {
	initial, err := d.Loss(ctx, l, p)
	if err != nil {
		return p, optimize.LossSnapshot{}, err
	}

	best := p
	bestLoss := initial
	steps := 0

	for steps < o.maxSteps {
		if err := ctx.Err(); err != nil {
			return best, optimize.LossSnapshot{Initial: initial, Final: bestLoss, Steps: steps}, fmt.Errorf("greedy: run canceled: %w", err)
		}

		candidate, candidateLoss, ok, err := o.bestProposal(ctx, best, bestLoss, l, d)
		if err != nil {
			return best, optimize.LossSnapshot{Initial: initial, Final: bestLoss, Steps: steps}, err
		}
		if !ok {
			break
		}

		best = candidate
		bestLoss = candidateLoss
		steps++
	}

	return best, optimize.LossSnapshot{Initial: initial, Final: bestLoss, Steps: steps}, nil
}

// bestProposal evaluates every one-step move from p and returns the one that
// most lowers the loss relative to current. The fourth result is false when no
// move strictly improves on current, in which case the other results are p,
// current and nil. Ties are broken by the deterministic order of moves.
func (o *Optimizer) bestProposal(ctx context.Context, p prompt.Prompt, current float64, l loss.Composite, d optimize.Dataset) (prompt.Prompt, float64, bool, error) {
	best := p
	bestLoss := current
	found := false

	for _, candidate := range o.moves(p, d) {
		value, err := d.Loss(ctx, l, candidate)
		if err != nil {
			return p, current, false, err
		}
		if value < bestLoss {
			best = candidate
			bestLoss = value
			found = true
		}
	}
	return best, bestLoss, found, nil
}

// moves returns every one-step local edit of p, in a deterministic order: for
// each coordinate (the union of the style axes, the union of the tone axes, the
// audience expertise and the reasoning level) an increase and a decrease by the
// optimizer's step. A move that the coordinate's bound clamps back to the
// current value is dropped, so a coordinate already at its bound contributes no
// move in the blocked direction. The candidate maps are cloned, so no move
// aliases p's maps.
func (o *Optimizer) moves(p prompt.Prompt, d optimize.Dataset) []prompt.Prompt {
	var out []prompt.Prompt

	// keep records a move's candidate only when the move changed the prompt.
	keep := func(candidate prompt.Prompt, changed bool) {
		if changed {
			out = append(out, candidate)
		}
	}

	for _, axis := range unionAxes(p.Style.Axes, refStyleAxes(d)) {
		keep(moveStyle(p, axis, o.step))
		keep(moveStyle(p, axis, -o.step))
	}
	for _, axis := range unionAxes(p.Tone.Axes, refToneAxes(d)) {
		keep(moveTone(p, axis, o.step))
		keep(moveTone(p, axis, -o.step))
	}
	keep(moveAudience(p, o.step))
	keep(moveAudience(p, -o.step))
	keep(moveReasoning(p, 1))
	keep(moveReasoning(p, -1))

	return out
}

// moveStyle returns p with the named style axis moved by delta and clamped to
// the unit interval [0, 1]. The second result is false, and p is returned
// unchanged, when the clamped value does not differ from the current one (an
// absent axis is read as 0). The Style axes map is cloned, so p is not mutated.
func moveStyle(p prompt.Prompt, axis string, delta float64) (prompt.Prompt, bool) {
	current := p.Style.Axes[axis]
	next := clamp(current+delta, 0, 1)
	if next == current {
		return p, false
	}

	axes := maps.Clone(p.Style.Axes)
	if axes == nil {
		axes = make(map[string]float64, 1)
	}
	axes[axis] = next
	p.Style = style.Style{Axes: axes, Range: p.Style.Range}
	return p, true
}

// moveTone returns p with the named tone axis moved by delta and clamped to the
// signed interval [-1, 1]. The second result is false, and p is returned
// unchanged, when the clamped value does not differ from the current one (an
// absent axis is read as 0). The Tone axes map is cloned, so p is not mutated.
func moveTone(p prompt.Prompt, axis string, delta float64) (prompt.Prompt, bool) {
	current := p.Tone.Axes[axis]
	next := clamp(current+delta, -1, 1)
	if next == current {
		return p, false
	}

	axes := maps.Clone(p.Tone.Axes)
	if axes == nil {
		axes = make(map[string]float64, 1)
	}
	axes[axis] = next
	p.Tone = tone.Tone{Axes: axes, Range: p.Tone.Range}
	return p, true
}

// moveAudience returns p with its audience expertise moved by delta and clamped
// to [0, 1]. The second result is false, and p is returned unchanged, when the
// clamped value does not differ from the current one. Audience holds only value
// fields, so p is not mutated.
func moveAudience(p prompt.Prompt, delta float64) (prompt.Prompt, bool) {
	next := clamp(p.Audience.Expertise+delta, 0, 1)
	if next == p.Audience.Expertise {
		return p, false
	}
	p.Audience.Expertise = next
	return p, true
}

// moveReasoning returns p with its reasoning level moved by delta ordinal steps,
// or p unchanged (with a false second result) when the move would leave the
// ReasoningNone..ReasoningTree range.
func moveReasoning(p prompt.Prompt, delta int) (prompt.Prompt, bool) {
	next := p.Reasoning + reasoning.ReasoningLevel(delta)
	if next < reasoning.ReasoningNone || next > reasoning.ReasoningTree {
		return p, false
	}
	p.Reasoning = next
	return p, true
}

// unionAxes returns the sorted set of axis names present in either axes or any
// of refs. A nil result is an empty set. The order is deterministic so the
// proposal sequence, and therefore the optimizer, is reproducible.
func unionAxes(axes map[string]float64, refs []map[string]float64) []string {
	set := make(map[string]struct{}, len(axes))
	for name := range axes {
		set[name] = struct{}{}
	}
	for _, ref := range refs {
		for name := range ref {
			set[name] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(set))
}

// refStyleAxes returns the style axes of every non-nil reference in d.
func refStyleAxes(d optimize.Dataset) []map[string]float64 {
	var axes []map[string]float64
	for _, sample := range d.Samples {
		if sample.Ref != nil {
			axes = append(axes, sample.Ref.Style.Axes)
		}
	}
	return axes
}

// refToneAxes returns the tone axes of every non-nil reference in d.
func refToneAxes(d optimize.Dataset) []map[string]float64 {
	var axes []map[string]float64
	for _, sample := range d.Samples {
		if sample.Ref != nil {
			axes = append(axes, sample.Ref.Tone.Axes)
		}
	}
	return axes
}

// clamp returns v constrained to the closed interval [lo, hi].
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Package loss composes the per-component losses of a prompt into the single
// weighted objective of spec §4.4:
//
//	L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P)
//
// Composite holds the per-component weights (Weights), the regularizer weight
// (Lambda), the regularizer itself (Regularizer), and the constraint predicate
// set its L_K term evaluates. Its Eval sums the weighted component losses and
// adds λ·Ω(P). Regularizer is the complexity penalty
// Ω(P) = α·tokens(P) + β·|K| + γ·|E|.
//
// The three terms of §4.3 wired here are the style loss L_S (via the measure
// registry, AS-1), the response-conditioned format loss L_O (OutputSpec.StructDist,
// AS-2) and the constraint loss L_K (constraints.Loss, AS-3); the other
// registered measures (task, context, tone) are wired as well when their weight
// is set.
//
// Every value in this package is a pure, deterministic function of its inputs
// (P7): Eval never consults the wall clock, randomness or I/O, so it is
// reproducible run to run and safe for concurrent use.
package loss

import (
	"context"
	"fmt"
	"strings"

	"github.com/qi-lore/qi-prompt/constraints"
	"github.com/qi-lore/qi-prompt/measure"
	"github.com/qi-lore/qi-prompt/prompt"
)

// The Weights JSON keys for the components that have no measure-registry name.
// The remaining keys (task, context, style, tone) are the measure registry names
// and are referenced through the measure package's constants.
const (
	// nameFormat keys the response-conditioned format loss L_O = StructDist
	// (spec §4.3, AS-2). It is deliberately distinct from the measure
	// registry's "output" key, whose measure is the prompt-versus-reference
	// analog of L_O rather than the response-conditioned loss.
	nameFormat = "format"
	// nameConstraints keys the constraint loss L_K = constraints.Loss
	// (spec §4.3, AS-3).
	nameConstraints = "constraints"
)

// Weights holds the non-negative weight of each component in the composite
// objective L(P) = Σᵢ wᵢ·Lᵢ(P) + λ·Ω(P) (spec §4.4, FR-04). The zero value
// weights every component at 0, so a Composite built from it contributes no
// component loss.
//
// The task, context, style and tone keys are the measure registry names
// (measure.NameTask and friends); the format and constraints keys name the
// response-conditioned terms the registry does not cover. Values are
// non-negative; Validate rejects a negative weight.
type Weights struct {
	Task        float64 `json:"task"`
	Context     float64 `json:"context"`
	Style       float64 `json:"style"`
	Tone        float64 `json:"tone"`
	Format      float64 `json:"format"`
	Constraints float64 `json:"constraints"`
}

// Validate reports whether every weight is non-negative (wᵢ ≥ 0, spec §4.4). It
// returns a descriptive error naming the first offending component, so an
// illegal weighting fails fast rather than distorting the objective.
func (w Weights) Validate() error {
	checks := []struct {
		name  string
		value float64
	}{
		{measure.NameTask, w.Task},
		{measure.NameContext, w.Context},
		{measure.NameStyle, w.Style},
		{measure.NameTone, w.Tone},
		{nameFormat, w.Format},
		{nameConstraints, w.Constraints},
	}

	for _, c := range checks {
		if c.value < 0 {
			return fmt.Errorf("loss: weight %q must be non-negative, got %v", c.name, c.value)
		}
	}
	return nil
}

// Counts holds the complexity counts of Ω(P) = α·tokens(P) + β·|K| + γ·|E|
// (spec §4.4) that prompt.Prompt cannot supply today.
//
// prompt.Prompt has no Constraints or Examples fields (they were deferred), so
// |K| and |E| are explicit inputs here; the zero value is valid and contributes
// nothing. The token count is derived from the prompt itself by TokenCount, so
// it is not a field of Counts.
type Counts struct {
	Constraints int `json:"constraints"`
	Examples    int `json:"examples"`
}

// Regularizer is the complexity penalty Ω(P) = α·tokens(P) + β·|K| + γ·|E|
// (spec §4.4), regularizing a prompt by length, constraint count and example
// count. Alpha, Beta and Gamma are the per-term coefficients; the zero value
// penalizes nothing.
type Regularizer struct {
	Alpha float64 `json:"alpha"`
	Beta  float64 `json:"beta"`
	Gamma float64 `json:"gamma"`
}

// Eval returns Ω(P) = α·TokenCount(p) + β·counts.Constraints + γ·counts.Examples.
//
// tokens(P) is the deterministic proxy in TokenCount; real BPE tokenization is
// out of scope (NG3) and deferred. |K| and |E| are supplied by the caller
// because prompt.Prompt carries neither a constraint nor an example set today.
// Eval is a pure function; it never consults the wall clock, randomness or I/O.
func (r Regularizer) Eval(p prompt.Prompt, counts Counts) float64 {
	return r.Alpha*float64(TokenCount(p)) +
		r.Beta*float64(counts.Constraints) +
		r.Gamma*float64(counts.Examples)
}

// TokenCount approximates tokens(P), the token length the regularizer penalizes.
//
// Real BPE tokenization is a non-goal (NG3) and deferred to the provider, so
// this is a documented proxy: the number of whitespace-separated words in the
// prompt's textual content — the task verb and object, the task parameter
// values, and every context fact's text. It is a sum of independent word counts,
// so it does not depend on map iteration order, and it never consults the wall
// clock, randomness or I/O. Non-textual components (style, tone, output schema,
// metadata) contribute nothing.
func TokenCount(p prompt.Prompt) int {
	count := len(strings.Fields(p.Task.Verb)) + len(strings.Fields(p.Task.Object))
	for _, value := range p.Task.Params {
		count += len(strings.Fields(value))
	}
	for _, fact := range p.Context {
		count += len(strings.Fields(fact.Text))
	}
	return count
}

// Composite is the weighted objective L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P) of
// spec §4.4. It carries the per-component Weights, the regularizer weight
// Lambda, the Regularizer, and the constraint predicate set the L_K term
// evaluates.
//
// Constraints lives on the Composite rather than on prompt.Prompt because
// prompt.Prompt has no Constraints field yet (deferred by an earlier task); this
// is an accepted deviation recorded for the loss package.
type Composite struct {
	Weights     Weights                 `json:"weights"`
	Lambda      float64                 `json:"lambda"`
	Regularizer Regularizer             `json:"regularizer"`
	Constraints []constraints.Predicate `json:"constraints,omitempty"`
}

// Eval computes L(P) for the candidate prompt p against the reference ref and a
// candidate response. It sums the weighted component losses
//
//   - task, context, style and tone through the measure registry (L_S carries
//     AS-1),
//   - format through p.Output.StructDist (L_O, AS-2),
//   - constraints through constraints.Loss over c.Constraints (L_K, AS-3),
//
// and then adds λ·Ω(P) via the Regularizer.
//
// A component whose weight is 0 is skipped, so a measure is invoked only when
// its term is present; a weighted reference-dependent measure with a nil ref
// returns that measure's error. Eval first validates the weights and returns a
// descriptive error for any negative weight. It is a pure function of its
// inputs (P7): no wall clock, randomness or I/O.
func (c Composite) Eval(ctx context.Context, p prompt.Prompt, ref *prompt.Prompt, response string) (float64, error) {
	if err := c.Weights.Validate(); err != nil {
		return 0, err
	}

	total := 0.0

	weightedMeasures := []struct {
		name   string
		weight float64
	}{
		{measure.NameTask, c.Weights.Task},
		{measure.NameContext, c.Weights.Context},
		{measure.NameStyle, c.Weights.Style},
		{measure.NameTone, c.Weights.Tone},
	}
	for _, wm := range weightedMeasures {
		contribution, err := c.evalMeasure(ctx, wm.name, wm.weight, p, ref)
		if err != nil {
			return 0, err
		}
		total += contribution
	}

	total += c.Weights.Format * p.Output.StructDist(response)

	if c.Weights.Constraints != 0 {
		total += c.Weights.Constraints * constraints.Loss(c.Constraints, response)
	}

	total += c.Lambda * c.Regularizer.Eval(p, Counts{Constraints: len(c.Constraints)})

	return total, nil
}

// evalMeasure returns weight·Measure(ctx, p, ref) for the named registered
// measure. It returns 0 without invoking the measure when weight is 0, so a
// reference-dependent measure is never called with a nil reference unless its
// term is actually present.
func (c Composite) evalMeasure(ctx context.Context, name string, weight float64, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if weight == 0 {
		return 0, nil
	}

	m, ok := measure.Lookup(name)
	if !ok {
		return 0, fmt.Errorf("loss: unknown measure %q", name)
	}

	value, err := m.Measure(ctx, p, ref)
	if err != nil {
		return 0, err
	}
	return weight * value, nil
}

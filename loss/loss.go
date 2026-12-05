// Package loss composes the per-component losses of a prompt into the single
// weighted objective of spec §4.4:
//
//	L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P)
//
// Composite holds the per-component weights (Weights), a list of caller-defined
// weighted terms (Terms), the regularizer weight (Lambda) and the regularizer
// itself (Regularizer). Its Eval sums the weighted losses of every measure in
// the measure registry, folds in the caller-defined Terms, and adds λ·Ω(P).
// Regularizer is the complexity penalty Ω(P) = α·tokens(P) + β·|K| + γ·|E|,
// whose |K| and |E| are read from the prompt's own constraint and example sets.
//
// The measure registry covers the built-in prompt-versus-reference components;
// the Terms slice is the extension point (US-5) through which a caller weights
// its own measure.Measure into L(P) without modifying the library.
//
// The registry measures cover the twelve prompt-versus-reference components
// (task, context, frame, audience, style, tone, output, examples, negative,
// reasoning, fallback, generation); two response-conditioned terms are wired
// alongside them: the format loss L_O (OutputSpec.StructDist, AS-2) and the
// constraint loss L_K (constraints.Loss, AS-3). The style loss L_S carries AS-1.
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

// The Weights JSON keys for the two response-conditioned terms that have no
// measure-registry name. The other keys are the measure registry names and are
// referenced through the measure package's constants.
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
// The twelve task..generation fields mirror the measure registry: each field
// name is a registry key (measure.NameTask and friends) and carries the same
// JSON tag. The format and constraints fields name the two
// response-conditioned terms the registry does not cover. Values are
// non-negative; Validate rejects a negative weight.
type Weights struct {
	Task        float64 `json:"task"`
	Context     float64 `json:"context"`
	Frame       float64 `json:"frame"`
	Audience    float64 `json:"audience"`
	Style       float64 `json:"style"`
	Tone        float64 `json:"tone"`
	Output      float64 `json:"output"`
	Examples    float64 `json:"examples"`
	Negative    float64 `json:"negative"`
	Reasoning   float64 `json:"reasoning"`
	Fallback    float64 `json:"fallback"`
	Generation  float64 `json:"generation"`
	Format      float64 `json:"format"`
	Constraints float64 `json:"constraints"`
}

// Validate reports whether every weight is non-negative (wᵢ ≥ 0, spec §4.4) and
// whether the weights cover every registered measure. It returns a descriptive
// error naming the first offending component, so an illegal weighting fails
// fast rather than distorting the objective. A registered measure with no
// corresponding weight is a programming error and is reported as well, so the
// Weights struct and the registry cannot drift apart.
func (w *Weights) Validate() error {
	for _, name := range measure.Names() {
		weight, ok := w.weightFor(name)
		if !ok {
			return fmt.Errorf("loss: no weight for registered measure %q", name)
		}
		if weight < 0 {
			return fmt.Errorf("loss: weight %q must be non-negative, got %v", name, weight)
		}
	}

	for _, c := range []struct {
		name  string
		value float64
	}{
		{nameFormat, w.Format},
		{nameConstraints, w.Constraints},
	} {
		if c.value < 0 {
			return fmt.Errorf("loss: weight %q must be non-negative, got %v", c.name, c.value)
		}
	}
	return nil
}

// weightFor returns the weight of the measure registered under name. The second
// result is false when name is not one of the registry keys the weights cover.
// It is the single mapping from the measure registry to the Weights fields, so
// the two cannot drift apart.
func (w *Weights) weightFor(name string) (weight float64, ok bool) {
	switch name {
	case measure.NameTask:
		return w.Task, true
	case measure.NameContext:
		return w.Context, true
	case measure.NameFrame:
		return w.Frame, true
	case measure.NameAudience:
		return w.Audience, true
	case measure.NameStyle:
		return w.Style, true
	case measure.NameTone:
		return w.Tone, true
	case measure.NameOutput:
		return w.Output, true
	case measure.NameExamples:
		return w.Examples, true
	case measure.NameNegative:
		return w.Negative, true
	case measure.NameReasoning:
		return w.Reasoning, true
	case measure.NameFallback:
		return w.Fallback, true
	case measure.NameGeneration:
		return w.Generation, true
	default:
		return 0, false
	}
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

// Eval returns Ω(P) = α·TokenCount(p) + β·len(p.Constraints) + γ·len(p.Examples).
//
// tokens(P) is the deterministic proxy in TokenCount; real BPE tokenization is
// out of scope (NG3) and deferred. |K| and |E| are the sizes of the prompt's own
// constraint and example sets. Eval is a pure function; it never consults the
// wall clock, randomness or I/O.
func (r *Regularizer) Eval(p prompt.Prompt) float64 {
	return r.Alpha*float64(TokenCount(p)) +
		r.Beta*float64(len(p.Constraints)) +
		r.Gamma*float64(len(p.Examples))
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

// Term is a caller-defined weighted component loss folded into the composite
// objective L(P) (spec §4.4, US-5). It pairs a non-negative Weight with a
// caller-supplied measure.Measure, so a program can plug its own projection —
// for example a domain-specific "format validity" or "constraint violations"
// beyond the built-in components — into the objective without changing this
// library.
//
// A Term is a value type; a Measure must be a pure, deterministic function of
// its prompt and reference (P7) and safe for concurrent use. Because a Measure
// is code rather than data, it is deliberately not serialised: a persisted Term
// round-trips only its Name and Weight, and resolving the Measure again is the
// caller's responsibility.
type Term struct {
	// Name labels the term in validation errors. It is informational and need
	// not be unique.
	Name string `json:"name"`
	// Weight is the term's coefficient. It must be non-negative; Eval rejects a
	// negative weight, naming the term.
	Weight float64 `json:"weight"`
	// Measure projects the prompt and its reference onto the term's scalar. It
	// must be non-nil; Eval rejects a nil Measure, naming the term.
	Measure measure.Measure `json:"-"`
}

// Composite is the weighted objective L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P) of
// spec §4.4. It carries the built-in per-component Weights, the caller-defined
// Terms, the regularizer weight Lambda and the Regularizer.
type Composite struct {
	Weights     Weights     `json:"weights"`
	Lambda      float64     `json:"lambda"`
	Regularizer Regularizer `json:"regularizer"`
	// Terms are caller-defined weighted component losses added to L(P) alongside
	// the built-in Weights (US-5). They are summed in slice order, so evaluation
	// stays deterministic; a Term with a zero Weight is skipped without invoking
	// its Measure. The zero value (no terms) leaves the objective unchanged.
	Terms []Term `json:"terms,omitempty"`
}

// Eval computes L(P) for the candidate prompt p against the reference ref and a
// candidate response. It sums the weighted component losses —
//
//   - every weighted measure in the measure registry (task, context, frame,
//     audience, style, tone, output, examples, negative, reasoning, fallback
//     and generation), resolved through weightFor so a new registry entry is
//     wired by the single mapping (L_S carries AS-1),
//   - every caller-defined Term, in slice order (US-5),
//   - format through p.Output.StructDist (L_O, AS-2),
//   - constraints through constraints.Loss over p.Constraints (L_K, AS-3),
//
// and then adds λ·Ω(P) via the Regularizer.
//
// A component whose weight is 0 is skipped, so a measure is invoked only when
// its term is present; a weighted reference-dependent measure with a nil ref
// returns that measure's error. Eval first validates the weights and the Terms,
// returning a descriptive error for any negative weight or nil Term measure. It
// is a pure function of its inputs (P7): no wall clock, randomness or I/O.
func (c *Composite) Eval(ctx context.Context, p prompt.Prompt, ref *prompt.Prompt, response string) (float64, error) {
	if err := c.Weights.Validate(); err != nil {
		return 0, err
	}
	if err := c.validateTerms(); err != nil {
		return 0, err
	}

	total := 0.0

	for _, name := range measure.Names() {
		weight, ok := c.Weights.weightFor(name)
		if !ok {
			// Unreachable: Validate rejects a Weights that does not cover the
			// registry.
			return 0, fmt.Errorf("loss: no weight for registered measure %q", name)
		}
		contribution, err := evalMeasure(ctx, name, weight, p, ref)
		if err != nil {
			return 0, err
		}
		total += contribution
	}

	for _, term := range c.Terms {
		contribution, err := evalTerm(ctx, term, p, ref)
		if err != nil {
			return 0, err
		}
		total += contribution
	}

	total += c.Weights.Format * p.Output.StructDist(response)

	if c.Weights.Constraints != 0 {
		total += c.Weights.Constraints * constraints.Loss(p.Constraints, response)
	}

	total += c.Lambda * c.Regularizer.Eval(p)

	return total, nil
}

// evalMeasure returns weight·Measure(ctx, p, ref) for the named registered
// measure. It returns 0 without invoking the measure when weight is 0, so a
// reference-dependent measure is never called with a nil reference unless its
// term is actually present.
func evalMeasure(ctx context.Context, name string, weight float64, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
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

// validateTerms reports whether every caller-defined Term is well-formed: a
// non-nil Measure and a non-negative Weight. It names the first offending term,
// so an illegal term fails fast rather than silently distorting the objective.
func (c *Composite) validateTerms() error {
	for _, term := range c.Terms {
		if term.Measure == nil {
			return fmt.Errorf("loss: term %q has a nil measure", term.Name)
		}
		if term.Weight < 0 {
			return fmt.Errorf("loss: term %q must be non-negative, got %v", term.Name, term.Weight)
		}
	}
	return nil
}

// evalTerm returns term.Weight·term.Measure(ctx, p, ref) for a caller-defined
// Term. It returns 0 without invoking the measure when weight is 0, mirroring
// evalMeasure, so a reference-dependent custom measure is never called with a
// nil reference unless its term is actually present.
func evalTerm(ctx context.Context, term Term, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if term.Weight == 0 {
		return 0, nil
	}

	value, err := term.Measure.Measure(ctx, p, ref)
	if err != nil {
		return 0, err
	}
	return term.Weight * value, nil
}

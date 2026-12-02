// Package measure defines the Measure interface and a registry of default
// per-component measures for a prompt.Prompt (spec §3.4, FR-03).
//
// A Measure projects one component of a prompt onto a scalar relative to a
// reference prompt, so two prompts can be compared component by component and
// the projections composed into a loss. The registry keys each default measure
// by the component's JSON tag name ("task", "context", "style", "tone",
// "output"); Lookup resolves a name and Names enumerates the registered ones.
//
// Measures live here rather than on the components so the components stay pure
// data and this package alone depends on prompt.Prompt (the registry keys off
// prompt.Prompt values; it is not a method on Prompt). Each measure is a pure,
// deterministic function of its prompt and reference: it never consults its
// context argument, the wall clock, randomness or I/O, so a Measure is safe for
// concurrent use.
package measure

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/vector"
)

// The registry keys, one per measurable component of prompt.Prompt. Each equals
// the component's JSON tag name so the registry and the persisted record agree.
const (
	// NameTask keys the task measure (prompt.Prompt.Task).
	NameTask = "task"
	// NameContext keys the context measure (prompt.Prompt.Context).
	NameContext = "context"
	// NameStyle keys the style measure (prompt.Prompt.Style).
	NameStyle = "style"
	// NameTone keys the tone measure (prompt.Prompt.Tone).
	NameTone = "tone"
	// NameOutput keys the output measure (prompt.Prompt.Output).
	NameOutput = "output"
)

// Measure projects one component of a prompt onto a scalar, relative to a
// reference prompt. It returns an error when the component cannot be projected,
// including when a reference-dependent measure is called with a nil reference.
//
// ctx exists only for interface compatibility with the wider library (renderer,
// optimizer, judge); a Measure never consults it. Every built-in measure is a
// pure, deterministic function of p and ref. Implementations are safe for
// concurrent use.
type Measure interface {
	Measure(ctx context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error)
}

// measureFunc adapts a plain function to the Measure interface.
type measureFunc func(ctx context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error)

// Measure implements Measure by calling f. The context is forwarded but, like
// every built-in measure, f ignores it.
func (f measureFunc) Measure(ctx context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	return f(ctx, p, ref)
}

// Compile-time assurance that measureFunc satisfies the interface.
var _ Measure = measureFunc(nil)

// registry is the immutable registry of default measures, keyed by component
// name. It is populated once at package load and never mutated afterwards, so
// Lookup is safe for concurrent reads.
var registry = map[string]Measure{
	NameTask:    measureFunc(measureTask),
	NameContext: measureFunc(measureContext),
	NameStyle:   measureFunc(measureStyle),
	NameTone:    measureFunc(measureTone),
	NameOutput:  measureFunc(measureOutput),
}

// Lookup returns the default measure registered for the named component. The
// second result is false when no such component is registered. The returned
// Measure is safe for concurrent use.
func Lookup(name string) (Measure, bool) {
	m, ok := registry[name]
	return m, ok
}

// Names returns the names of every registered measure, sorted ascending so the
// result is deterministic. The returned slice is a fresh copy the caller owns.
func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// measureTask projects the task component onto {0, 1}: 1.0 when the candidate's
// intent differs from the reference's, else 0.0. It requires a reference.
//
// The spec's L_T is response-conditioned (§4.3, intent(y)); with no response in
// the interface this is the prompt-vs-reference analog. Response-conditioned
// wiring is deferred.
func measureTask(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameTask)
	}
	if p.Task.Intent != ref.Task.Intent {
		return 1, nil
	}
	return 0, nil
}

// measureContext projects the context component onto [0, 1] as 1 minus the
// context's Sufficiency. It is defined without a reference and ignores ref.
func measureContext(_ context.Context, p prompt.Prompt, _ *prompt.Prompt) (float64, error) {
	return 1 - p.Context.Sufficiency(), nil
}

// measureStyle projects the style component onto [0, +inf) as the Euclidean
// (L2) distance between the candidate and the reference style vectors. It
// requires a reference and propagates the distance error.
//
// The spec illustrates this with cosine distance as an example (§3.4), but
// AS-1 pins the L2 distance and the reference profile uses vector distance
// (§4.3, §4.6); L2 is therefore used deliberately here.
func measureStyle(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameStyle)
	}
	return p.Style.Distance(ref.Style, vector.Euclidean)
}

// measureTone projects the tone component onto [0, +inf) as the Euclidean (L2)
// distance between the candidate and the reference tone vectors. It requires a
// reference and propagates the distance error. As with style, L2 is used
// deliberately (see measureStyle).
func measureTone(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameTone)
	}
	return p.Tone.Distance(ref.Tone, vector.Euclidean)
}

// measureOutput projects the output component onto {0, 1}: 1.0 when the
// candidate's OutputSpec differs from the reference's, else 0.0. It requires a
// reference.
//
// The spec's L_O is response-conditioned (§4.3, struct_dist(O, y)); with no
// response in the interface this is the prompt-vs-reference analog.
// Response-conditioned wiring is deferred.
func measureOutput(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameOutput)
	}
	if !reflect.DeepEqual(p.Output, ref.Output) {
		return 1, nil
	}
	return 0, nil
}

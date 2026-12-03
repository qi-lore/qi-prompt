// Package measure defines the Measure interface and a registry of default
// per-component measures for a prompt.Prompt (spec §3.4, FR-03).
//
// A Measure projects one component of a prompt onto a scalar relative to a
// reference prompt, so two prompts can be compared component by component and
// the projections composed into a loss. The registry keys each default measure
// by the component's JSON tag name ("task", "context", "frame", "audience",
// "style", "tone", "output", "examples", "negative", "reasoning", "fallback",
// "generation"); Lookup resolves a name and Names enumerates the registered
// ones.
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
	"math"
	"reflect"
	"slices"

	"github.com/qi-lore/qi-prompt/examples"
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
	// NameFrame keys the frame measure (prompt.Prompt.Frame).
	NameFrame = "frame"
	// NameAudience keys the audience measure (prompt.Prompt.Audience).
	NameAudience = "audience"
	// NameExamples keys the examples measure (prompt.Prompt.Examples).
	NameExamples = "examples"
	// NameNegative keys the negative-example measure (prompt.Prompt.Negative).
	NameNegative = "negative"
	// NameReasoning keys the reasoning measure (prompt.Prompt.Reasoning).
	NameReasoning = "reasoning"
	// NameFallback keys the fallback measure (prompt.Prompt.Fallback).
	NameFallback = "fallback"
	// NameGeneration keys the generation measure (prompt.Prompt.Generation).
	NameGeneration = "generation"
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
	NameTask:       measureFunc(measureTask),
	NameContext:    measureFunc(measureContext),
	NameStyle:      measureFunc(measureStyle),
	NameTone:       measureFunc(measureTone),
	NameOutput:     measureFunc(measureOutput),
	NameFrame:      measureFunc(measureFrame),
	NameAudience:   measureFunc(measureAudience),
	NameExamples:   measureFunc(measureExamples),
	NameNegative:   measureFunc(measureNegative),
	NameReasoning:  measureFunc(measureReasoning),
	NameFallback:   measureFunc(measureFallback),
	NameGeneration: measureFunc(measureGeneration),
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

// measureFrame projects the frame component onto {0, 1}: 1.0 when the
// candidate's Mode differs from the reference's, else 0.0. It requires a
// reference. This is the §4.3 frame loss L_F = 1[F.mode ≠ F*.mode].
func measureFrame(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameFrame)
	}
	if p.Frame.Mode != ref.Frame.Mode {
		return 1, nil
	}
	return 0, nil
}

// measureAudience projects the audience component onto [0, 1] as the absolute
// difference of the readers' Expertise levels, |A.Expertise − A*.Expertise|. It
// requires a reference.
//
// The §4.3 audience loss L_A = ‖A − A*‖₂ is defined "on shared axes". In v0.1
// the audience profile has exactly one continuous axis, Expertise ∈ [0,1], so
// the L2 norm on the shared continuous axis is just the absolute difference
// above. The categorical Goals, Language and Constraints are deferred to a
// later version and are not folded into the scalar.
func measureAudience(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameAudience)
	}
	return math.Abs(p.Audience.Expertise - ref.Audience.Expertise), nil
}

// measureExamples projects the examples component onto [0, 1] as 1 −
// Coverage(E, E*), where the tag sets are the concatenation of the Tags of the
// candidate's and reference's examples. It requires a reference and is the
// §4.3 example loss L_E = 1 − Coverage(E, E*).
func measureExamples(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameExamples)
	}
	return 1 - examples.Coverage(exampleTags(p.Examples), exampleTags(ref.Examples)), nil
}

// exampleTags concatenates the Tags of every example into one slice. A nil or
// empty slice yields nil.
func exampleTags(exs []examples.Example) []string {
	var tags []string
	for _, ex := range exs {
		tags = append(tags, ex.Tags...)
	}
	return tags
}

// measureNegative projects the negative-example component onto [0, 1] as 1 −
// Coverage(N, N*), where the tag sets are the concatenation of the Tags of the
// candidate's and reference's anti-examples. It requires a reference and is the
// §4.3 negative-example loss L_N = 1 − Coverage(N, N*).
func measureNegative(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameNegative)
	}
	return 1 - examples.Coverage(antiExampleTags(p.Negative), antiExampleTags(ref.Negative)), nil
}

// antiExampleTags concatenates the Tags of every anti-example into one slice. A
// nil or empty slice yields nil.
func antiExampleTags(antis []examples.AntiExample) []string {
	var tags []string
	for _, a := range antis {
		tags = append(tags, a.Tags...)
	}
	return tags
}

// measureReasoning projects the reasoning component onto [0, 1] as the absolute
// difference of the two ordinal levels divided by 3 — the span of the
// ReasoningNone..ReasoningTree range — so |R − R*| / 3. It requires a reference.
// ReasoningNone is the zero value and a real level, so a zero-value candidate is
// a valid "none". This is the §4.3 reasoning loss L_R = |R − R*| / 3.
func measureReasoning(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameReasoning)
	}
	return math.Abs(float64(p.Reasoning)-float64(ref.Reasoning)) / 3, nil
}

// measureFallback projects the fallback component onto {0, 1}: 1.0 when the
// candidate's FallbackPolicy differs structurally from the reference's, else
// 0.0. It requires a reference. This is the §4.3 fallback loss L_B = 1[B ≠ B*];
// the policy has only string fields, so a structural comparison is exact.
func measureFallback(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameFallback)
	}
	if !reflect.DeepEqual(p.Fallback, ref.Fallback) {
		return 1, nil
	}
	return 0, nil
}

// measureGeneration projects the generation component onto [0, +inf) as the mean
// absolute difference over its six continuous scalar fields — Temperature, TopP,
// TopK, FrequencyPenalty, PresencePenalty and MaxTokens. It requires a
// reference.
//
// The spec gives only "e.g. |τ − τ*|" for the §4.3 generation loss L_Θ and does
// not fix an aggregate, so this is a deliberate, deterministic choice: the six
// scalars are treated as equally weighted axes and the result is
// (Σ|g_i − g*_i|) / 6. Identical parameters score 0. The Stop sequences are
// categorical and not folded into the scalar. Recorded as a deviation from the
// under-specified §4.3 formula.
func measureGeneration(_ context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error) {
	if ref == nil {
		return 0, fmt.Errorf("measure: %s requires a reference prompt", NameGeneration)
	}
	g, gr := p.Generation, ref.Generation
	total := math.Abs(g.Temperature-gr.Temperature) +
		math.Abs(g.TopP-gr.TopP) +
		math.Abs(g.TopK-gr.TopK) +
		math.Abs(g.FrequencyPenalty-gr.FrequencyPenalty) +
		math.Abs(g.PresencePenalty-gr.PresencePenalty) +
		math.Abs(float64(g.MaxTokens)-float64(gr.MaxTokens))
	return total / 6, nil
}

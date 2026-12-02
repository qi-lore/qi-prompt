// Package examples models the example and negative-example components of a
// prompt: the input/output pairs that demonstrate the wanted behaviour, and the
// anti-patterns that demonstrate the unwanted one. Together with a coverage
// heuristic it provides the numeric projections the example loss L_E and the
// negative-example loss L_N consume (spec §4.3).
//
// An Example is a pair (In, Out) — a demonstrative input and its desired output
// — annotated with coverage Tags; an AntiExample is a Text labelled with Why it
// is wrong and the coverage Tags it belongs to. Every field carries a JSON tag,
// so both persist and reload without loss (FR-11). Coverage projects a candidate
// tag set against a reference tag set onto a scalar in [0, 1] — the fraction of
// the reference tags the candidate covers — from which L_E = 1 − Coverage(E, E*)
// and L_N = 1 − Coverage(N, N*) follow (spec §4.3).
//
// Example and AntiExample are value types. They are safe for concurrent reads as
// long as their Tags slices are not mutated after construction. Coverage is a
// pure, deterministic function: it never consults the wall clock, randomness or
// I/O.
package examples

// Example is a single demonstrative pair of a prompt: an input In and the
// desired output Out, annotated with the coverage Tags the pair exercises.
//
// Tags are the dimension Coverage measures; they are plain strings and are
// compared exactly (case-sensitively) in v0.1.
type Example struct {
	// In is the demonstrative input shown to the model.
	In string `json:"in"`
	// Out is the desired output for In.
	Out string `json:"out"`
	// Tags are the coverage dimensions this example exercises. The slice must
	// not be mutated after the Example is shared.
	Tags []string `json:"tags"`
}

// AntiExample is a single anti-pattern of a prompt: a Text the model should
// avoid, Why it is wrong, and the coverage Tags the anti-pattern belongs to.
type AntiExample struct {
	// Text is the undesired example the model should not imitate.
	Text string `json:"text"`
	// Why states, in prose, why Text is an anti-pattern.
	Why string `json:"why"`
	// Tags are the coverage dimensions this anti-pattern belongs to. The slice
	// must not be mutated after the AntiExample is shared.
	Tags []string `json:"tags"`
}

// Coverage reports the fraction of the reference tag set covered by the
// candidate tag set, in [0, 1]: the number of distinct reference tags that also
// appear among the candidate tags, divided by the number of distinct reference
// tags.
//
// It is the v0.1 heuristic behind the example and negative-example losses:
// L_E = 1 − Coverage(E, E*) and L_N = 1 − Coverage(N, N*) (spec §4.3). The
// candidate's extra tags beyond the reference are not penalised — only missing
// reference tags lower the score — so a superset of the reference tags scores
// 1.0. Tags are compared exactly (case-sensitively) and duplicates on either
// side are collapsed, so order and repetition never affect the result.
//
// The empty-reference case is defined to yield exactly 1.0: with no reference
// tags there is nothing to cover, so the component contributes no loss
// (L_E = L_N = 0). (The m = 0 case of the §4.3 formula is otherwise undefined,
// as with the constraint loss.) An empty candidate against a non-empty reference
// yields 0.0. Coverage is a pure, deterministic function.
func Coverage(candidate, reference []string) float64 {
	ref := distinct(reference)
	if len(ref) == 0 {
		return 1
	}

	cand := distinct(candidate)

	covered := 0
	for tag := range ref {
		if _, ok := cand[tag]; ok {
			covered++
		}
	}
	return float64(covered) / float64(len(ref))
}

// distinct returns the set of unique values in tags as a map. A nil or empty
// slice yields an empty set.
func distinct(tags []string) map[string]struct{} {
	set := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		set[tag] = struct{}{}
	}
	return set
}

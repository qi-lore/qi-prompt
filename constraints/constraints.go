// Package constraints models the constraint component of a prompt: a set of
// named boolean predicates evaluated against a candidate response, and the
// component loss L_K that projects the set and a response onto a scalar.
//
// A Predicate pairs a Name with an Eval function reporting whether a candidate
// response satisfies it; a false result is a violation. Predicates are drawn
// from a fixed, built-in registry keyed by name (Lookup, FromNames). Because a
// function value cannot be encoded in JSON, the registry is the source of truth
// for persistence: a Predicate marshals to its name (for example "no_hedging")
// and unmarshals by looking that name up in the registry.
//
// Loss returns the component loss L_K in [0, 1]: the fraction of the given
// predicates the response violates. Evaluation is a pure, deterministic
// function (P7); it never consults the wall clock, randomness or I/O, so a
// Predicate and Loss are safe for concurrent use.
package constraints

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// Compile-time guarantees that a Predicate persists through the registry.
var (
	_ json.Marshaler   = Predicate{}
	_ json.Unmarshaler = (*Predicate)(nil)
)

// Predicate is a named boolean test over a candidate response. Eval reports
// whether the response satisfies the predicate; a false result counts as a
// violation. A Predicate is a value type and is safe for concurrent use as long
// as its Eval is; every built-in predicate is a pure function.
type Predicate struct {
	// Name is the registry key of the predicate, such as "no_hedging". It is
	// the persisted identity of the predicate (FR-11).
	Name string `json:"name"`
	// Eval reports whether response satisfies the predicate. It is not
	// serialised; UnmarshalJSON restores it from the registry by Name.
	Eval func(response string) bool `json:"-"`
}

// MarshalJSON encodes the predicate as its registry name, so a set of
// predicates round-trips as ["no_hedging","must_cite"].
func (p Predicate) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.Name)
}

// UnmarshalJSON decodes a predicate name and restores the predicate from the
// registry. It returns an error when the name is not registered, so an unknown
// predicate can never be reconstructed silently.
func (p *Predicate) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("constraints: unmarshal predicate: %w", err)
	}
	pred, ok := Lookup(name)
	if !ok {
		return fmt.Errorf("constraints: unknown predicate %q", name)
	}
	*p = pred
	return nil
}

// builtins is the immutable registry of named predicates. It is populated once
// at package load and never mutated afterwards; Lookup returns copies, so the
// registry is safe for concurrent reads.
var builtins = map[string]func(response string) bool{
	"no_hedging": noHedging,
	"must_cite":  mustCite,
}

// Lookup returns the registered predicate with the given name. The second
// result is false when no such predicate is registered. The returned Predicate
// is a copy and is safe for concurrent use.
func Lookup(name string) (Predicate, bool) {
	eval, ok := builtins[name]
	if !ok {
		return Predicate{}, false
	}
	return Predicate{Name: name, Eval: eval}, true
}

// FromNames resolves names into predicates, preserving their order. It returns
// an error naming the first unknown predicate, so a constraint set can be built
// from the names a specification uses (for example AS-3's
// ["no_hedging","must_cite"]).
func FromNames(names []string) ([]Predicate, error) {
	preds := make([]Predicate, 0, len(names))
	for _, name := range names {
		pred, ok := Lookup(name)
		if !ok {
			return nil, fmt.Errorf("constraints: unknown predicate %q", name)
		}
		preds = append(preds, pred)
	}
	return preds, nil
}

// Loss returns the constraint-component loss L_K of preds against response: the
// fraction of predicates the response violates, in [0, 1]. A predicate whose
// Eval is nil is treated as violated, because its satisfaction cannot be
// confirmed.
//
// The empty set is defined to yield 0.0: with no predicates there is nothing to
// violate, so the constraint component contributes no loss. (The m = 0 case of
// the §4.3 formula is otherwise undefined.) Loss is a pure function.
func Loss(preds []Predicate, response string) float64 {
	if len(preds) == 0 {
		return 0
	}

	violated := 0
	for _, pred := range preds {
		if pred.Eval == nil || !pred.Eval(response) {
			violated++
		}
	}
	return float64(violated) / float64(len(preds))
}

// hedgingRe matches hedging words and phrases, case-insensitively, at word
// boundaries. It is compiled once at package level.
var hedgingRe = regexp.MustCompile(`(?i)\b(?:perhaps|maybe|possibly|probably|might|i think|it seems)\b`)

// noHedging is the "no_hedging" predicate: it is satisfied when the response
// contains no hedging word. See hedgingRe for the matched set.
func noHedging(response string) bool {
	return !hedgingRe.MatchString(response)
}

// citationRe matches a citation-like marker: a bracketed reference such as
// "[1]" or "[Smith 2020]", or an http(s) URL. It is compiled once at package
// level.
var citationRe = regexp.MustCompile(`\[[^\]\n]+\]|https?://\S+`)

// mustCite is the "must_cite" predicate: it is satisfied when the response
// carries at least one citation-like marker. See citationRe for the matched set.
func mustCite(response string) bool {
	return citationRe.MatchString(response)
}

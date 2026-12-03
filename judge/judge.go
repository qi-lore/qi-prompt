// Package judge defines the provider-agnostic evaluation boundary of a prompt:
// the Judge interface a scoring backend implements and a deterministic Stub for
// tests and examples.
//
// A Judge maps a prompt and a candidate response to a set of named numeric
// scores, so an evaluation pipeline can fold an LLM-as-judge signal into the
// per-component measures the rest of the library already computes. The library
// never hosts or proxies a model call (NG1) and imports no provider SDK (FR-12):
// a Judge is a caller-supplied adapter, and the Stub here lets code that depends
// on one run with no model at all.
package judge

import (
	"context"
	"maps"

	"github.com/qi-lore/qi-prompt/prompt"
)

// Judge scores a candidate response to a prompt, returning one named float64 per
// criterion the backend evaluates (for example "style" or "tone"). The scores
// are the judge's own scale; the caller decides how to combine them.
//
// ctx carries cancellation and deadline propagation to a backend that performs
// I/O. Unlike the deterministic components of the library, a Judge may consult a
// model and is therefore not guaranteed pure (P7: evaluation is pure modulo the
// judge); an implementation should still be safe for concurrent use.
//
// Score returns an error when the backend cannot produce scores; on success the
// returned map is owned by the caller and may be mutated freely.
type Judge interface {
	// Score evaluates response against p and returns the named scores.
	Score(ctx context.Context, p prompt.Prompt, response string) (map[string]float64, error)
}

// Stub is a deterministic, dependency-free Judge for tests and examples. It
// reports the same configured scores for every prompt and response, so code that
// depends on a Judge can be exercised without a model call (NG1). It is a pure
// function of its configuration and never consults its context argument.
//
// A Stub is immutable after construction and therefore safe for concurrent use.
type Stub struct {
	scores map[string]float64
}

// Compile-time assurance that Stub satisfies the Judge boundary.
var _ Judge = (*Stub)(nil)

// NewStub returns a Stub that reports scores for every call. The scores map is
// copied, so later mutation of the caller's map does not affect the Stub; a nil
// map yields a Stub that reports no scores. The returned Stub is safe for
// concurrent use.
func NewStub(scores map[string]float64) *Stub {
	return &Stub{scores: maps.Clone(scores)}
}

// Score returns a copy of the Stub's configured scores. It never returns an
// error and ignores p, response and ctx.
func (s *Stub) Score(_ context.Context, _ prompt.Prompt, _ string) (map[string]float64, error) {
	return maps.Clone(s.scores), nil
}

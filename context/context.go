// Package context models the supporting context of a prompt as a set of
// weighted facts, together with a deterministic heuristic that scores how
// sufficient that context is for a task.
//
// Note: the package is intentionally named context; it is unrelated to the
// standard library's context package and never shadows it for callers, because
// callers name the import explicitly (for example `ctxpkg
// "github.com/qi-lore/qi-prompt/context"`). The collision is therefore
// acceptable at this level and is left unresolved here.
package context

import (
	"math"
	"time"
)

// Fact is a single piece of supporting context: its text, a non-negative
// relevance weight, the source it came from, and when it was last refreshed.
// Facts are compared and their weights summed, so Weight is expected to be in
// [0, 1] by convention although the type does not enforce it.
type Fact struct {
	Text      string    `json:"text"`
	Weight    float64   `json:"weight"`
	Source    string    `json:"source"`
	Freshness time.Time `json:"freshness"`
}

// Context is the set of facts supporting a prompt. It is a named slice so the
// Sufficiency projection reads naturally on the set itself.
type Context []Fact

// freshnessTau is the decay constant of the freshness term: a fact exactly
// one tau older than the newest fact contributes exp(-1) weight.
const freshnessTau = 30 * 24 * time.Hour

// Sufficiency reports a deterministic heuristic in [0, 1] estimating how
// adequate the context is for a task. It combines three independent terms,
// each non-decreasing in the facts present, with fixed weights:
//
//   - coverage (weight 0.5): the total non-negative fact weight, saturated as
//     sum / (sum + 1). Negative weights are ignored.
//   - diversity (weight 0.3): the number of distinct Source values, saturated
//     as count / (count + 1).
//   - freshness (weight 0.2): each fact is scored by exp(-(newest - Freshness)
//     / tau) relative to the newest Freshness in the set (tau = 30 days), and
//     the scores are saturated as sum / (sum + 1). Because the reference is the
//     newest fact rather than time.Now, the result depends only on the facts
//     themselves and never on the wall clock.
//
// The weighted sum is clamped to [0, 1]. An empty or nil Context returns
// exactly 0. Appending a fact whose Freshness is not newer than the current
// newest never lowers the result.
func (c *Context) Sufficiency() float64 {
	facts := *c
	if len(facts) == 0 {
		return 0
	}

	totalWeight := 0.0
	sources := make(map[string]struct{}, len(facts))
	newest := facts[0].Freshness

	for _, f := range facts {
		if f.Weight > 0 {
			totalWeight += f.Weight
		}
		sources[f.Source] = struct{}{}
		if f.Freshness.After(newest) {
			newest = f.Freshness
		}
	}

	recency := 0.0
	for _, f := range facts {
		recency += math.Exp(-newest.Sub(f.Freshness).Hours() / freshnessTau.Hours())
	}

	coverage := saturate(totalWeight)
	diversity := saturate(float64(len(sources)))
	freshness := saturate(recency)

	score := 0.5*coverage + 0.3*diversity + 0.2*freshness
	return math.Min(math.Max(score, 0), 1)
}

// saturate maps a non-negative quantity in [0, +inf) into [0, 1) via x/(x+1).
func saturate(x float64) float64 {
	return x / (x + 1)
}

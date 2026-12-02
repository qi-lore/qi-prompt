// Package reasoning models the reasoning component of a prompt: how much
// explicit reasoning the model is asked to surface before its answer.
//
// ReasoningLevel is an ordinal with four values — None, Brief, Full and Tree —
// ordered from no surfaced reasoning to a fully branched reasoning tree
// (spec §3.2, §4.1). As a plain int enum it needs no JSON tags of its own; it
// persists as a bare number, so a prompt's Reasoning field round-trips without
// loss (FR-11). ReasoningLevel is a value type and safe for concurrent use.
package reasoning

// ReasoningLevel is the ordinal reasoning depth a prompt asks the model to
// surface. The values are ordered from least to most explicit reasoning.
type ReasoningLevel int

const (
	// ReasoningNone asks for no surfaced reasoning; the answer stands alone.
	ReasoningNone ReasoningLevel = iota
	// ReasoningBrief asks for a short, high-level trace of the reasoning.
	ReasoningBrief
	// ReasoningFull asks for the complete chain of reasoning, step by step.
	ReasoningFull
	// ReasoningTree asks for a branched reasoning tree exploring alternatives.
	ReasoningTree
)

// String returns the canonical lower-case name of the level. Any out-of-range
// value returns "unknown".
func (r ReasoningLevel) String() string {
	switch r {
	case ReasoningNone:
		return "none"
	case ReasoningBrief:
		return "brief"
	case ReasoningFull:
		return "full"
	case ReasoningTree:
		return "tree"
	default:
		return "unknown"
	}
}

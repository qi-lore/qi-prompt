// Package fallback models the fallback component of a prompt: the categorical
// policy that tells the model how to behave when it cannot answer cleanly.
//
// A FallbackPolicy is a set of free-form categorical rules — OnMissing,
// OnAmbiguous and OnRefuse — describing what to do when a required input is
// missing, when the request is ambiguous, and when the model would otherwise
// refuse (spec §3.2). Every field carries a JSON tag, so a FallbackPolicy
// persists and reloads without loss (FR-11). The policy is the component the
// fallback loss L_B projects (spec §4.3).
//
// FallbackPolicy is a value type. Its fields are immutable strings, so it is
// safe for concurrent use.
package fallback

// FallbackPolicy is the fallback component of a prompt: the categorical rules
// the model follows when it cannot answer cleanly.
type FallbackPolicy struct {
	// OnMissing is the rule applied when a required input is missing, such as
	// asking for the missing field rather than guessing.
	OnMissing string `json:"on_missing"`
	// OnAmbiguous is the rule applied when the request admits more than one
	// reading, such as choosing the most likely one and stating the assumption.
	OnAmbiguous string `json:"on_ambiguous"`
	// OnRefuse is the rule applied when the model would otherwise refuse, such
	// as declining explicitly and explaining why.
	OnRefuse string `json:"on_refuse"`
}

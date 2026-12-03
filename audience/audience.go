// Package audience models the audience component of a prompt: who the prompt is
// written for. It captures the reader as a profile vector plus categorical
// facts, so the prompt can be tailored rather than addressed to an anonymous
// reader.
//
// An Audience pairs a continuous Expertise level — a scalar in [0,1] where 0 is
// a novice and 1 is an expert — with the categorical Goals, Language and
// Constraints that shape the answer. Every field carries a JSON tag, so an
// Audience persists and reloads without loss (FR-11). The Audience is the
// component the audience loss L_A projects (spec §4.3, §4.5).
//
// Audience is a value type. It is safe for concurrent reads as long as its
// Goals and Constraints slices are not mutated after construction.
package audience

// Audience is the audience component of a prompt: the reader's Expertise plus
// the categorical Goals, Language and Constraints that shape the answer.
type Audience struct {
	// Expertise is the reader's proficiency as a scalar in [0,1], where 0 is a
	// novice and 1 is an expert.
	Expertise float64 `json:"expertise"`
	// Goals are the reader's ordered objectives for the answer. The slice must
	// not be mutated after the Audience is shared.
	Goals []string `json:"goals"`
	// Language is the natural language the answer should be written in, such as
	// "en-GB".
	Language string `json:"language"`
	// Constraints are the ordered conditions the answer must respect. The slice
	// must not be mutated after the Audience is shared.
	Constraints []string `json:"constraints"`
}

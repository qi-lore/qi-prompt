// Package frame models the frame component of a prompt: the inference mode the
// model is asked to reason within, together with the optional inference rules
// that specialise it.
//
// A Frame pairs a FrameMode — the category of reasoning (analytic, creative,
// normative, empirical, adversarial or neutral) — with an ordered set of
// InferenceRule values. Both Mode and Rules carry JSON tags, so a Frame persists
// and reloads without loss (FR-11). The Frame is the component the frame loss
// L_F projects (spec §4.3, §4.5).
//
// Frame, FrameMode and InferenceRule are value types. A Frame is safe for
// concurrent reads as long as its Rules slice is not mutated after construction.
package frame

// FrameMode identifies the category of inference a prompt asks the model to
// reason within. The zero value FrameModeUnknown is not a real mode; it marks an
// unset or unrecognised value.
type FrameMode int

const (
	// FrameModeUnknown is the zero value; it is not a valid mode.
	FrameModeUnknown FrameMode = iota
	// FrameModeAnalytic asks for decomposition, definition and deduction.
	FrameModeAnalytic
	// FrameModeCreative asks for divergent, generative thinking.
	FrameModeCreative
	// FrameModeNormative asks for judgement against norms, rules or values.
	FrameModeNormative
	// FrameModeEmpirical asks for claims grounded in observation or evidence.
	FrameModeEmpirical
	// FrameModeAdversarial asks for challenge, counter-argument and red-teaming.
	FrameModeAdversarial
	// FrameModeNeutral asks for an even-handed, non-committal treatment.
	FrameModeNeutral
)

// String returns the canonical lower-case name of the mode. FrameModeUnknown and
// any out-of-range value return "unknown".
func (m FrameMode) String() string {
	switch m {
	case FrameModeAnalytic:
		return "analytic"
	case FrameModeCreative:
		return "creative"
	case FrameModeNormative:
		return "normative"
	case FrameModeEmpirical:
		return "empirical"
	case FrameModeAdversarial:
		return "adversarial"
	case FrameModeNeutral:
		return "neutral"
	default:
		return "unknown"
	}
}

// InferenceRule is a single named rule the model should follow while reasoning
// within a frame's mode. Name is the rule's stable identity; Description states
// the rule in prose.
type InferenceRule struct {
	// Name is the short identifier of the rule, such as "steelman".
	Name string `json:"name"`
	// Description states the rule in prose, for example "state the strongest
	// opposing case first".
	Description string `json:"description"`
}

// Frame is the frame component of a prompt: an inference Mode plus the ordered
// Rules that specialise it. An empty Rules slice means the mode stands alone.
type Frame struct {
	// Mode is the inference category the model should reason within.
	Mode FrameMode `json:"mode"`
	// Rules are the ordered inference rules that specialise Mode. The slice
	// must not be mutated after the Frame is shared.
	Rules []InferenceRule `json:"rules"`
}

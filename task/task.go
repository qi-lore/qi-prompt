// Package task models the task component of a prompt as a typed record: the
// intent category the prompt asks the model to perform, together with the verb,
// object and any string parameters that specialise it.
package task

// Intent identifies the category of work a prompt asks for. The zero value
// IntentUnknown is not a real intent; it marks an unset or unrecognised value.
type Intent int

const (
	// IntentUnknown is the zero value; it is not a valid intent.
	IntentUnknown Intent = iota
	// IntentExtract asks the model to pull structured data out of its input.
	IntentExtract
	// IntentClassify asks the model to assign its input to a category.
	IntentClassify
	// IntentGenerate asks the model to produce new content.
	IntentGenerate
	// IntentCompare asks the model to contrast two or more inputs.
	IntentCompare
	// IntentTransform asks the model to rewrite or restructure its input.
	IntentTransform
	// IntentReason asks the model to draw inferences or explain.
	IntentReason
	// IntentPlan asks the model to lay out a sequence of steps.
	IntentPlan
	// IntentEvaluate asks the model to judge quality or correctness.
	IntentEvaluate
)

// String returns the canonical lower-case name of the intent. IntentUnknown and
// any out-of-range value return "unknown".
func (i Intent) String() string {
	switch i {
	case IntentExtract:
		return "extract"
	case IntentClassify:
		return "classify"
	case IntentGenerate:
		return "generate"
	case IntentCompare:
		return "compare"
	case IntentTransform:
		return "transform"
	case IntentReason:
		return "reason"
	case IntentPlan:
		return "plan"
	case IntentEvaluate:
		return "evaluate"
	default:
		return "unknown"
	}
}

// Task is the intent category plus the verb, object and parameters that
// specialise it. Params is free-form string metadata; it must not be mutated
// after construction if the Task is shared.
type Task struct {
	Intent Intent            `json:"intent"`
	Verb   string            `json:"verb"`
	Object string            `json:"object"`
	Params map[string]string `json:"params"`
}

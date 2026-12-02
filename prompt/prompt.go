// Package prompt defines the canonical typed representation of a prompt.
//
// A prompt is not a string: it is a value of Prompt whose fields are
// individually typed and independently measurable (P1, P2). The record composes
// the per-component types that model the prompt's parts, and every public field
// carries a JSON tag so a Prompt can be persisted and reloaded without loss
// (FR-11).
//
// This package currently composes the components that exist as their own
// packages: Task, Context, Style, Tone, Output and Meta. The remaining
// components of the ideal prompt (Frame, Audience, Constraints, Examples,
// Negative, Reasoning, Fallback and Generation) are intentionally deferred until
// their component packages land; they are added here as further fields at that
// point.
//
// Prompt and Meta are value types. A Prompt is safe for concurrent reads as
// long as no field is mutated after construction; in particular, the maps inside
// Style, Tone and Task.Params, and the slice inside Context, must not be mutated
// after the Prompt is shared.
package prompt

import (
	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
)

// Meta is the identifying metadata of a prompt: a stable ID, a version string
// and free-form tags. Meta is immutable during optimization.
type Meta struct {
	ID      string   `json:"id"`
	Version string   `json:"version"`
	Tags    []string `json:"tags"`
}

// Prompt is the canonical typed prompt record. Each field models one component
// of the ideal prompt as its own Go type, so components can be built, compared
// and overridden independently rather than through string surgery (P4).
type Prompt struct {
	Task    task.Task         `json:"task"`
	Context ctxpkg.Context    `json:"context"`
	Style   style.Style       `json:"style"`
	Tone    tone.Tone         `json:"tone"`
	Output  output.OutputSpec `json:"output"`
	Meta    Meta              `json:"meta"`
}

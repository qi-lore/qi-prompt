// Package prompt defines the canonical typed representation of a prompt.
//
// A prompt is not a string: it is a value of Prompt whose fields are
// individually typed and independently measurable (P1, P2). The record composes
// the per-component types that model the prompt's parts — Task, Context, Frame,
// Audience, Style, Tone, Constraints, Output, Examples, Negative, Reasoning,
// Fallback, Generation and Meta — and every public field carries a JSON tag so a
// Prompt can be persisted and reloaded without loss (FR-11).
//
// Prompt and Meta are value types. A Prompt is safe for concurrent reads as
// long as no field is mutated after construction; in particular, the maps inside
// Style, Tone and Task.Params, and the slices inside Context, Frame, Audience,
// Constraints, Examples, Negative and Generation, must not be mutated after the
// Prompt is shared.
package prompt

import (
	"github.com/qi-lore/qi-prompt/audience"
	"github.com/qi-lore/qi-prompt/constraints"
	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/examples"
	"github.com/qi-lore/qi-prompt/fallback"
	"github.com/qi-lore/qi-prompt/frame"
	"github.com/qi-lore/qi-prompt/generation"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/reasoning"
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
// and overridden independently rather than through string surgery (P4). The
// fields follow the component order of spec.md §3.1.
type Prompt struct {
	Task        task.Task                   `json:"task"`
	Context     ctxpkg.Context              `json:"context"`
	Frame       frame.Frame                 `json:"frame"`
	Audience    audience.Audience           `json:"audience"`
	Style       style.Style                 `json:"style"`
	Tone        tone.Tone                   `json:"tone"`
	Constraints []constraints.Predicate     `json:"constraints"`
	Output      output.OutputSpec           `json:"output"`
	Examples    []examples.Example          `json:"examples"`
	Negative    []examples.AntiExample      `json:"negative"`
	Reasoning   reasoning.ReasoningLevel    `json:"reasoning"`
	Fallback    fallback.FallbackPolicy     `json:"fallback"`
	Generation  generation.GenerationParams `json:"generation"`
	Meta        Meta                        `json:"meta"`
}

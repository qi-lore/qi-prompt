// Package render defines the provider-agnostic rendering boundary of a prompt:
// the Renderer interface a provider adapter implements, the Payload it produces
// and the RenderReport it returns alongside it.
//
// Rendering is a projection of the typed prompt record, never its source of
// truth (P2): a Renderer compiles a prompt.Prompt into the message-shaped
// Payload a concrete provider expects, and reports which components it
// projected so a caller can detect any silently dropped section (FR-09, US-4).
// Adapters live in sub-packages (for example render/openai) and import prompt;
// this package imports prompt too and never the reverse, so there is no import
// cycle. The library imports no provider SDK (FR-12).
package render

import (
	"context"

	"github.com/qi-lore/qi-prompt/prompt"
)

// The canonical names of the prompt components a RenderReport accounts for. Each
// equals the component's JSON tag name, so the report, the persisted record and
// the measure registry all agree on the same vocabulary.
const (
	// NameTask names the task component (prompt.Prompt.Task).
	NameTask = "task"
	// NameContext names the context component (prompt.Prompt.Context).
	NameContext = "context"
	// NameFrame names the frame component (prompt.Prompt.Frame).
	NameFrame = "frame"
	// NameAudience names the audience component (prompt.Prompt.Audience).
	NameAudience = "audience"
	// NameStyle names the style component (prompt.Prompt.Style).
	NameStyle = "style"
	// NameTone names the tone component (prompt.Prompt.Tone).
	NameTone = "tone"
	// NameConstraints names the constraint component (prompt.Prompt.Constraints).
	NameConstraints = "constraints"
	// NameOutput names the output component (prompt.Prompt.Output).
	NameOutput = "output"
	// NameExamples names the example component (prompt.Prompt.Examples).
	NameExamples = "examples"
	// NameNegative names the negative-example component (prompt.Prompt.Negative).
	NameNegative = "negative"
	// NameReasoning names the reasoning component (prompt.Prompt.Reasoning).
	NameReasoning = "reasoning"
	// NameFallback names the fallback component (prompt.Prompt.Fallback).
	NameFallback = "fallback"
	// NameGeneration names the generation component (prompt.Prompt.Generation).
	NameGeneration = "generation"
	// NameMeta names the prompt metadata (prompt.Prompt.Meta).
	NameMeta = "meta"
)

// Renderer compiles a typed prompt into a provider-specific payload and reports
// how the prompt was projected. Implementations are provided by adapters such as
// render/openai; they are pure and deterministic functions of the prompt (P7),
// never consulting the wall clock, randomness or I/O, and are safe for
// concurrent use. ctx is accepted for cancellation and deadline propagation in
// adapters that may perform I/O; a local adapter typically ignores it.
//
// Render returns an error only when it cannot project the prompt; a successfully
// rendered payload always carries a RenderReport.
type Renderer interface {
	// Render compiles p into a Payload and reports the components it projected.
	Render(ctx context.Context, p prompt.Prompt) (Payload, RenderReport, error)
}

// Message is one message of a chat-style payload: the conversational role
// (typically "system", "user" or "assistant") and its textual content.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Payload is the provider-shaped projection of a prompt: the model to invoke and
// the ordered messages to send. A renderer fills Messages[0] with the compiled
// prompt; its Content carries a fragment for every non-empty component.
//
// Payload is a value type and is safe for concurrent reads.
type Payload struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// RenderReport records how a Renderer projected a prompt (FR-09). Projected
// lists, in the renderer's canonical component order, the components that were
// non-empty and whose fragment was included in the payload. Missing lists the
// components that were non-empty but whose fragment did not reach the payload; a
// correct renderer leaves it empty, so a caller can treat a non-empty Missing as
// a dropped-section defect (US-4). An empty component is neither projected nor
// missing.
//
// RenderReport is a value type; the returned slices are owned by the caller and
// may be mutated freely.
type RenderReport struct {
	Projected []string `json:"projected"`
	Missing   []string `json:"missing"`
}

// Package openai implements an OpenAI-style renderer for the provider-agnostic
// render.Renderer boundary: it projects a prompt.Prompt onto a chat-style
// render.Payload and reports which components it projected (FR-09).
//
// The projection is intentionally dependency-free — it imports no provider SDK
// (FR-12) and no third-party package — and deterministic (P7): the shared
// composition in the parent render package emits the style and tone axes in
// sorted order and preserves the context fact order, so the same prompt always
// renders to the same content. A Renderer is safe for concurrent use.
package openai

import (
	"context"

	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/render"
)

// DefaultModel is the model name emitted when New is called without WithModel.
const DefaultModel = "gpt-4o-mini"

// RoleUser is the chat role that carries the compiled prompt.
const RoleUser = "user"

// Renderer is an OpenAI-style renderer. It compiles a prompt.Prompt into a chat
// render.Payload whose first message carries a fragment for every non-empty
// component of the prompt.
//
// A Renderer is immutable after construction and therefore safe for concurrent
// use.
type Renderer struct {
	model string
}

// Option configures a Renderer.
type Option func(*Renderer)

// WithModel sets the model name emitted in the payload. An empty name is
// ignored, leaving any previously configured model in place.
func WithModel(model string) Option {
	return func(r *Renderer) {
		if model != "" {
			r.model = model
		}
	}
}

// New returns an OpenAI-style Renderer. It emits DefaultModel unless WithModel
// overrides it. The returned Renderer is safe for concurrent use.
func New(opts ...Option) *Renderer {
	r := &Renderer{model: DefaultModel}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Compile-time assurance that Renderer satisfies the render.Renderer boundary.
var _ render.Renderer = (*Renderer)(nil)

// Render compiles p into a chat payload and reports the projected components.
// Messages[0].Content carries one fragment per non-empty component, joined by
// newlines in canonical order: task, context, frame, audience, style, tone,
// constraints, output, examples, negative, reasoning, fallback, generation,
// meta. Empty components contribute nothing. The report is computed against the
// emitted message content, so it reflects the payload actually returned; for
// this adapter, which emits every fragment, RenderReport.Missing is empty for
// every correctly rendered prompt (AS-4).
func (r *Renderer) Render(_ context.Context, p prompt.Prompt) (render.Payload, render.RenderReport, error) {
	payload := render.Payload{
		Model:    r.model,
		Messages: []render.Message{{Role: RoleUser, Content: render.Join(render.Sections(p))}},
	}
	return payload, render.Report(p, payload.Messages[0].Content), nil
}

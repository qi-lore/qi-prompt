// Package openai implements an OpenAI-style renderer for the provider-agnostic
// render.Renderer boundary: it projects a prompt.Prompt onto a chat-style
// render.Payload and reports which components it projected (FR-09).
//
// The projection is intentionally dependency-free — it imports no provider SDK
// (FR-12) and no third-party package — and deterministic (P7): it emits the
// style and tone axes in sorted order and preserves the context fact order, so
// the same prompt always renders to the same content. A Renderer is safe for
// concurrent use.
package openai

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/render"
	"github.com/qi-lore/qi-prompt/task"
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
// newlines in canonical order: task, context, style, tone, output, meta. Empty
// components contribute nothing. The returned RenderReport.Missing is empty for
// every correctly rendered prompt (AS-4).
func (r *Renderer) Render(_ context.Context, p prompt.Prompt) (render.Payload, render.RenderReport, error) {
	sections := collectSections(p)
	content := joinSections(sections)

	report := render.RenderReport{Missing: []string{}}
	for _, s := range sections {
		if !strings.Contains(content, s.fragment) {
			report.Missing = append(report.Missing, s.name)
			continue
		}
		report.Projected = append(report.Projected, s.name)
	}

	payload := render.Payload{
		Model:    r.model,
		Messages: []render.Message{{Role: RoleUser, Content: content}},
	}
	return payload, report, nil
}

// section is one projected component: its canonical report name and the payload
// fragment compiled for it.
type section struct {
	name     string
	fragment string
}

// collectSections returns the non-empty components of p as sections, in
// canonical order. Empty components are omitted.
func collectSections(p prompt.Prompt) []section {
	sections := make([]section, 0, 6)

	if fragment, ok := taskSection(p.Task); ok {
		sections = append(sections, section{name: render.NameTask, fragment: fragment})
	}
	if fragment, ok := contextSection(p.Context); ok {
		sections = append(sections, section{name: render.NameContext, fragment: fragment})
	}
	if fragment, ok := axisSection("Style", p.Style.Axes); ok {
		sections = append(sections, section{name: render.NameStyle, fragment: fragment})
	}
	if fragment, ok := axisSection("Tone", p.Tone.Axes); ok {
		sections = append(sections, section{name: render.NameTone, fragment: fragment})
	}
	if fragment, ok := outputSection(p.Output); ok {
		sections = append(sections, section{name: render.NameOutput, fragment: fragment})
	}
	if fragment, ok := metaSection(p.Meta); ok {
		sections = append(sections, section{name: render.NameMeta, fragment: fragment})
	}

	return sections
}

// joinSections concatenates the fragments of sections with newlines, in order.
func joinSections(sections []section) string {
	fragments := make([]string, len(sections))
	for i, s := range sections {
		fragments[i] = s.fragment
	}
	return strings.Join(fragments, "\n")
}

// taskSection renders the task component, or reports false when it is empty.
func taskSection(t task.Task) (string, bool) {
	if t.Intent == task.IntentUnknown && t.Verb == "" && t.Object == "" && len(t.Params) == 0 {
		return "", false
	}

	line := "Task:"
	if desc := strings.TrimSpace(t.Verb + " " + t.Object); desc != "" {
		line += " " + desc
	}
	if t.Intent != task.IntentUnknown {
		line += " (intent=" + t.Intent.String() + ")"
	}
	if len(t.Params) > 0 {
		line += "\n  params: " + formatParams(t.Params)
	}
	return line, true
}

// formatParams renders a task parameter map as space-separated key=value pairs
// in sorted key order, so the output is deterministic.
func formatParams(params map[string]string) string {
	keys := slices.Sorted(maps.Keys(params))
	pairs := make([]string, len(keys))
	for i, key := range keys {
		pairs[i] = key + "=" + params[key]
	}
	return strings.Join(pairs, " ")
}

// contextSection renders the context component as a bulleted fact list, or
// reports false when there are no facts. Fact order is preserved.
func contextSection(c ctxpkg.Context) (string, bool) {
	if len(c) == 0 {
		return "", false
	}

	lines := make([]string, 0, len(c)+1)
	lines = append(lines, "Context:")
	for _, fact := range c {
		lines = append(lines, fmt.Sprintf("- %s (source=%s, weight=%s)",
			fact.Text, fact.Source, strconv.FormatFloat(fact.Weight, 'g', -1, 64)))
	}
	return strings.Join(lines, "\n"), true
}

// axisSection renders a named-axis vector as "label: key=value ..." with the
// axes in sorted key order, or reports false when there are no axes.
func axisSection(label string, axes map[string]float64) (string, bool) {
	if len(axes) == 0 {
		return "", false
	}

	keys := slices.Sorted(maps.Keys(axes))
	pairs := make([]string, len(keys))
	for i, key := range keys {
		pairs[i] = fmt.Sprintf("%s=%.2f", key, axes[key])
	}
	return label + ": " + strings.Join(pairs, " "), true
}

// outputSection renders the output specification, or reports false when it
// constrains nothing.
func outputSection(o output.OutputSpec) (string, bool) {
	parts := make([]string, 0, 4)
	if o.Format != output.FormatUnknown {
		parts = append(parts, "format="+o.Format.String())
	}
	if o.Grammar != "" {
		parts = append(parts, "grammar="+o.Grammar)
	}
	if o.MaxTokens != 0 {
		parts = append(parts, "max_tokens="+strconv.Itoa(o.MaxTokens))
	}
	if o.Schema != nil {
		parts = append(parts, "schema")
	}
	if len(parts) == 0 {
		return "", false
	}
	return "Output: " + strings.Join(parts, " "), true
}

// metaSection renders the prompt metadata, or reports false when it carries
// nothing.
func metaSection(m prompt.Meta) (string, bool) {
	parts := make([]string, 0, 3)
	if m.ID != "" {
		parts = append(parts, "id="+m.ID)
	}
	if m.Version != "" {
		parts = append(parts, "version="+m.Version)
	}
	if len(m.Tags) > 0 {
		parts = append(parts, "tags="+strings.Join(m.Tags, ","))
	}
	if len(parts) == 0 {
		return "", false
	}
	return "Meta: " + strings.Join(parts, " "), true
}

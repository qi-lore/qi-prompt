// This file holds the shared prompt-section composition used by the provider
// adapters. It projects a prompt.Prompt into the ordered fragments every
// chat-style payload is built from: Sections compiles the non-empty components,
// Join concatenates them and BuildReport (and its convenience Report) accounts
// for what reached the emitted content. The per-component builders below are
// deliberately dependency-free and deterministic (FR-12, P7), emitting a fixed
// order (canonical component order, with the style and tone axes sorted by key),
// so the same prompt always renders to the same content.

package render

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/qi-lore/qi-prompt/audience"
	"github.com/qi-lore/qi-prompt/constraints"
	ctxpkg "github.com/qi-lore/qi-prompt/context"
	"github.com/qi-lore/qi-prompt/examples"
	"github.com/qi-lore/qi-prompt/fallback"
	"github.com/qi-lore/qi-prompt/frame"
	"github.com/qi-lore/qi-prompt/generation"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/reasoning"
	"github.com/qi-lore/qi-prompt/task"
)

// Section is one projected component of a prompt: the canonical report name of
// the component (one of the Name* constants) and the payload fragment compiled
// for it. Sections returns them in canonical component order.
//
// Section is a value type and is safe for concurrent reads.
type Section struct {
	Name     string `json:"name"`
	Fragment string `json:"fragment"`
}

// Sections returns the non-empty components of p as Sections in canonical order
// (task, context, frame, audience, style, tone, constraints, output, examples,
// negative, reasoning, fallback, generation, meta). Empty components are
// omitted, so the returned slice contains one entry per component that
// contributes a fragment.
//
// Sections is a pure function of p (P7); the returned slice is owned by the
// caller and may be mutated freely.
func Sections(p prompt.Prompt) []Section {
	sections := make([]Section, 0, 14)

	if fragment, ok := taskSection(p.Task); ok {
		sections = append(sections, Section{Name: NameTask, Fragment: fragment})
	}
	if fragment, ok := contextSection(p.Context); ok {
		sections = append(sections, Section{Name: NameContext, Fragment: fragment})
	}
	if fragment, ok := frameSection(p.Frame); ok {
		sections = append(sections, Section{Name: NameFrame, Fragment: fragment})
	}
	if fragment, ok := audienceSection(p.Audience); ok {
		sections = append(sections, Section{Name: NameAudience, Fragment: fragment})
	}
	if fragment, ok := axisSection("Style", p.Style.Axes); ok {
		sections = append(sections, Section{Name: NameStyle, Fragment: fragment})
	}
	if fragment, ok := axisSection("Tone", p.Tone.Axes); ok {
		sections = append(sections, Section{Name: NameTone, Fragment: fragment})
	}
	if fragment, ok := constraintsSection(p.Constraints); ok {
		sections = append(sections, Section{Name: NameConstraints, Fragment: fragment})
	}
	if fragment, ok := outputSection(p.Output); ok {
		sections = append(sections, Section{Name: NameOutput, Fragment: fragment})
	}
	if fragment, ok := examplesSection(p.Examples); ok {
		sections = append(sections, Section{Name: NameExamples, Fragment: fragment})
	}
	if fragment, ok := negativeSection(p.Negative); ok {
		sections = append(sections, Section{Name: NameNegative, Fragment: fragment})
	}
	if fragment, ok := reasoningSection(p.Reasoning); ok {
		sections = append(sections, Section{Name: NameReasoning, Fragment: fragment})
	}
	if fragment, ok := fallbackSection(p.Fallback); ok {
		sections = append(sections, Section{Name: NameFallback, Fragment: fragment})
	}
	if fragment, ok := generationSection(p.Generation); ok {
		sections = append(sections, Section{Name: NameGeneration, Fragment: fragment})
	}
	if fragment, ok := metaSection(p.Meta); ok {
		sections = append(sections, Section{Name: NameMeta, Fragment: fragment})
	}

	return sections
}

// Join concatenates the fragments of sections with newlines, in order.
func Join(sections []Section) string {
	fragments := make([]string, len(sections))
	for i, s := range sections {
		fragments[i] = s.Fragment
	}
	return strings.Join(fragments, "\n")
}

// BuildReport produces the RenderReport for a projection of sections into
// content, the exact text a renderer emits in its payload message. Every section
// whose fragment is present in content is recorded in Projected, in the order
// the sections were given; a section whose fragment did not reach content is
// recorded in Missing. Missing is always non-nil, so a caller may treat a
// populated Missing as a dropped-section defect (FR-09, US-4).
//
// Because the report is computed from content as emitted, a renderer must pass
// the final message content — after any post-processing such as truncation to a
// token budget — so that Missing reflects what truly reached the wire and is not
// silently empty (T030).
//
// BuildReport is a pure function of its arguments; the returned report owns its
// slices.
func BuildReport(sections []Section, content string) RenderReport {
	report := RenderReport{Missing: []string{}}
	for _, s := range sections {
		if !strings.Contains(content, s.Fragment) {
			report.Missing = append(report.Missing, s.Name)
			continue
		}
		report.Projected = append(report.Projected, s.Name)
	}
	return report
}

// Report builds the RenderReport for p against content, the exact text a
// renderer emits in its payload message. It is the convenience entry point the
// adapters share: a renderer composes the payload, then reports against the
// final message content it placed in it, so the report reflects the emitted
// payload rather than an intermediate the renderer might have built and then
// truncated (FR-09, US-4, T030). Passing the content unchanged from
// Join(Sections(p)) yields an empty Missing for a complete prompt.
//
// Report is a pure function of its arguments (P7); the returned report owns its
// slices.
func Report(p prompt.Prompt, content string) RenderReport {
	return BuildReport(Sections(p), content)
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

// frameSection renders the frame component as "Frame: mode=<mode>" followed by
// one indented bullet per inference rule ("  - <name>: <description>", the
// description omitted when empty). Rules keep their preserved order and the mode
// is omitted when it is FrameModeUnknown, so the output is deterministic (P7).
// It reports false when the frame has neither a mode nor rules.
func frameSection(f frame.Frame) (string, bool) {
	if f.Mode == frame.FrameModeUnknown && len(f.Rules) == 0 {
		return "", false
	}

	line := "Frame:"
	if f.Mode != frame.FrameModeUnknown {
		line += " mode=" + f.Mode.String()
	}
	for _, rule := range f.Rules {
		line += "\n  - " + rule.Name
		if rule.Description != "" {
			line += ": " + rule.Description
		}
	}
	return line, true
}

// audienceSection renders the audience component as
// "Audience: expertise=<e> goals=<g> language=<l> constraints=<c>", including a
// part only when it is set: expertise when non-zero, goals and constraints when
// non-empty (joined by commas in their preserved order), language when
// non-empty. It reports false when every field is empty.
func audienceSection(a audience.Audience) (string, bool) {
	parts := make([]string, 0, 4)
	if a.Expertise != 0 {
		parts = append(parts, "expertise="+formatFloat(a.Expertise))
	}
	if len(a.Goals) > 0 {
		parts = append(parts, "goals="+strings.Join(a.Goals, ","))
	}
	if a.Language != "" {
		parts = append(parts, "language="+a.Language)
	}
	if len(a.Constraints) > 0 {
		parts = append(parts, "constraints="+strings.Join(a.Constraints, ","))
	}
	if len(parts) == 0 {
		return "", false
	}
	return "Audience: " + strings.Join(parts, " "), true
}

// constraintsSection renders the constraint component as "Constraints: <name>,
// <name>", the predicate names in their preserved order. Only a predicate's Name
// is projected — its Eval function is never rendered. It reports false when
// there are no predicates.
func constraintsSection(preds []constraints.Predicate) (string, bool) {
	if len(preds) == 0 {
		return "", false
	}

	names := make([]string, len(preds))
	for i, pred := range preds {
		names[i] = pred.Name
	}
	return "Constraints: " + strings.Join(names, ", "), true
}

// examplesSection renders the example component as a bulleted list, one
// "  - in: <in> -> out: <out> (tags=<a,b>)" line per example in preserved order;
// the tags suffix is omitted when there are none. It reports false when there
// are no examples.
func examplesSection(exs []examples.Example) (string, bool) {
	if len(exs) == 0 {
		return "", false
	}

	lines := make([]string, 0, len(exs)+1)
	lines = append(lines, "Examples:")
	for _, ex := range exs {
		line := "  - in: " + ex.In + " -> out: " + ex.Out
		if len(ex.Tags) > 0 {
			line += " (tags=" + strings.Join(ex.Tags, ",") + ")"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), true
}

// negativeSection renders the negative-example component as a bulleted list, one
// "  - text: <text> (why: <why>; tags=<a,b>)" line per anti-example in preserved
// order; the why and tags parts are omitted when empty. It reports false when
// there are no anti-examples.
func negativeSection(antis []examples.AntiExample) (string, bool) {
	if len(antis) == 0 {
		return "", false
	}

	lines := make([]string, 0, len(antis)+1)
	lines = append(lines, "Negative:")
	for _, a := range antis {
		line := "  - text: " + a.Text
		meta := make([]string, 0, 2)
		if a.Why != "" {
			meta = append(meta, "why: "+a.Why)
		}
		if len(a.Tags) > 0 {
			meta = append(meta, "tags="+strings.Join(a.Tags, ","))
		}
		if len(meta) > 0 {
			line += " (" + strings.Join(meta, "; ") + ")"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), true
}

// reasoningSection renders the reasoning component as "Reasoning: <level>" using
// ReasoningLevel.String(). It reports false when the level is ReasoningNone, the
// zero value that asks for no surfaced reasoning.
func reasoningSection(r reasoning.ReasoningLevel) (string, bool) {
	if r == reasoning.ReasoningNone {
		return "", false
	}
	return "Reasoning: " + r.String(), true
}

// fallbackSection renders the fallback component as
// "Fallback: on_missing=<..> on_ambiguous=<..> on_refuse=<..>", including a part
// only when it is a non-empty rule. It reports false when every rule is empty.
func fallbackSection(f fallback.FallbackPolicy) (string, bool) {
	parts := make([]string, 0, 3)
	if f.OnMissing != "" {
		parts = append(parts, "on_missing="+f.OnMissing)
	}
	if f.OnAmbiguous != "" {
		parts = append(parts, "on_ambiguous="+f.OnAmbiguous)
	}
	if f.OnRefuse != "" {
		parts = append(parts, "on_refuse="+f.OnRefuse)
	}
	if len(parts) == 0 {
		return "", false
	}
	return "Fallback: " + strings.Join(parts, " "), true
}

// generationSection renders the generation component as "Generation: <params>",
// including the six scalar parameters only when non-zero (temperature, top_p,
// top_k, frequency_penalty, presence_penalty, max_tokens) and the stop sequences
// when non-empty (joined by commas in preserved order). It reports false when
// every parameter is at its zero value.
func generationSection(g generation.GenerationParams) (string, bool) {
	parts := make([]string, 0, 7)
	if g.Temperature != 0 {
		parts = append(parts, "temperature="+formatFloat(g.Temperature))
	}
	if g.TopP != 0 {
		parts = append(parts, "top_p="+formatFloat(g.TopP))
	}
	if g.TopK != 0 {
		parts = append(parts, "top_k="+formatFloat(g.TopK))
	}
	if g.FrequencyPenalty != 0 {
		parts = append(parts, "frequency_penalty="+formatFloat(g.FrequencyPenalty))
	}
	if g.PresencePenalty != 0 {
		parts = append(parts, "presence_penalty="+formatFloat(g.PresencePenalty))
	}
	if g.MaxTokens != 0 {
		parts = append(parts, "max_tokens="+strconv.Itoa(g.MaxTokens))
	}
	if len(g.Stop) > 0 {
		parts = append(parts, "stop="+strings.Join(g.Stop, ","))
	}
	if len(parts) == 0 {
		return "", false
	}
	return "Generation: " + strings.Join(parts, " "), true
}

// formatFloat renders a float64 with the shortest round-tripping representation
// (strconv's 'g' verb), so a given value always renders identically (P7).
func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

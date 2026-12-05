// Package render_test verifies the provider-agnostic renderer boundary
// black-box: that Payload, Message and RenderReport carry the JSON tags the
// library persists them under (FR-11), that the component-name vocabulary is
// complete and stable, and that the Renderer interface can be implemented by an
// adapter outside the package.
package render_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/render"
	"github.com/qi-lore/qi-prompt/task"
)

// stubRenderer is a minimal render.Renderer. Its only purpose is to prove the
// interface is implementable by a type outside the render package.
type stubRenderer struct{}

// Render implements render.Renderer.
func (stubRenderer) Render(_ context.Context, _ prompt.Prompt) (render.Payload, render.RenderReport, error) {
	return render.Payload{
			Model:    "stub",
			Messages: []render.Message{{Role: "user", Content: "ok"}},
		},
		render.RenderReport{Projected: []string{render.NameTask}},
		nil
}

// Compile-time assurance that the interface is implementable.
var _ render.Renderer = stubRenderer{}

func TestRendererImplementable(t *testing.T) {
	payload, report, err := stubRenderer{}.Render(context.Background(), prompt.Prompt{})
	if err != nil {
		t.Fatalf("Render returned error: %v", err)
	}
	if len(payload.Messages) != 1 || payload.Messages[0].Content != "ok" {
		t.Errorf("payload.Messages = %#v, want a single \"ok\" message", payload.Messages)
	}
	if !slices.Equal(report.Projected, []string{render.NameTask}) {
		t.Errorf("report.Projected = %v, want [%s]", report.Projected, render.NameTask)
	}
}

// truncatingRenderer is a render.Renderer that compiles a prompt like the
// shipped adapters but cuts the message content to a byte budget — modelling a
// renderer that enforces a token limit — and reports against the content it
// actually emits. It pins T030's guarantee: a RenderReport's Missing reflects
// the emitted payload, so a truncating renderer no longer silently reports
// success (FR-09, US-4).
type truncatingRenderer struct {
	maxLen int
}

// Compile-time assurance that truncatingRenderer satisfies render.Renderer.
var _ render.Renderer = truncatingRenderer{}

// Render implements render.Renderer.
func (r truncatingRenderer) Render(_ context.Context, p prompt.Prompt) (render.Payload, render.RenderReport, error) {
	content := render.Join(render.Sections(p))
	if len(content) > r.maxLen {
		content = content[:r.maxLen]
	}

	payload := render.Payload{
		Model:    "truncating",
		Messages: []render.Message{{Role: "user", Content: content}},
	}
	return payload, render.Report(p, payload.Messages[0].Content), nil
}

// TestTruncatingRendererReportsAgainstEmittedPayload pins the contract that a
// Renderer's RenderReport is computed against the message it emits: a full
// budget drops nothing (and leaves the emitted content untouched), while a
// truncating budget reports the sections that did not reach the payload.
func TestTruncatingRendererReportsAgainstEmittedPayload(t *testing.T) {
	p := prompt.Prompt{
		Task: task.Task{Intent: task.IntentExtract, Verb: "extract", Object: "the totals"},
		Meta: prompt.Meta{ID: "p1", Version: "2.0.0"},
	}
	sections := render.Sections(p)
	emitted := render.Join(sections)

	t.Run("full budget keeps every section and the content intact", func(t *testing.T) {
		payload, report, err := truncatingRenderer{maxLen: len(emitted)}.Render(context.Background(), p)
		if err != nil {
			t.Fatalf("Render returned error: %v", err)
		}
		if got := payload.Messages[0].Content; got != emitted {
			t.Errorf("emitted content = %q, want unchanged %q", got, emitted)
		}
		if len(report.Missing) != 0 {
			t.Errorf("Missing = %v, want empty for the full payload", report.Missing)
		}
		if !slices.Equal(report.Projected, []string{render.NameTask, render.NameMeta}) {
			t.Errorf("Projected = %v, want every section in order", report.Projected)
		}
	})

	t.Run("truncating budget reports the dropped sections", func(t *testing.T) {
		// Budget exactly the first fragment, so every later section is cut.
		budget := len(sections[0].Fragment)
		payload, report, err := truncatingRenderer{maxLen: budget}.Render(context.Background(), p)
		if err != nil {
			t.Fatalf("Render returned error: %v", err)
		}
		if got := payload.Messages[0].Content; got != emitted[:budget] {
			t.Errorf("emitted content = %q, want the truncated %q", got, emitted[:budget])
		}
		if len(report.Missing) == 0 {
			t.Fatalf("Missing = %v, want non-empty for a truncated payload", report.Missing)
		}
		if !slices.Contains(report.Missing, render.NameMeta) {
			t.Errorf("Missing = %v, want it to include the dropped %q", report.Missing, render.NameMeta)
		}
	})
}

func TestPayloadJSONTags(t *testing.T) {
	got, err := json.Marshal(render.Payload{
		Model:    "gpt-4o-mini",
		Messages: []render.Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"model":"gpt-4o-mini","messages":[{"role":"user","content":"hi"}]}`
	if string(got) != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}
}

func TestRenderReportJSONTags(t *testing.T) {
	got, err := json.Marshal(render.RenderReport{
		Projected: []string{render.NameTask, render.NameStyle},
		Missing:   []string{},
	})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	want := `{"projected":["task","style"],"missing":[]}`
	if string(got) != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}
}

func TestComponentNames(t *testing.T) {
	got := []string{
		render.NameTask,
		render.NameContext,
		render.NameFrame,
		render.NameAudience,
		render.NameStyle,
		render.NameTone,
		render.NameConstraints,
		render.NameOutput,
		render.NameExamples,
		render.NameNegative,
		render.NameReasoning,
		render.NameFallback,
		render.NameGeneration,
		render.NameMeta,
	}
	want := []string{
		"task", "context", "frame", "audience", "style", "tone",
		"constraints", "output", "examples", "negative", "reasoning",
		"fallback", "generation", "meta",
	}
	if !slices.Equal(got, want) {
		t.Errorf("component names = %v, want %v", got, want)
	}
}

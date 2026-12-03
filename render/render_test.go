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

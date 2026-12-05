// This file verifies the shared section composition white-box: Sections
// compiles the non-empty components of a prompt in canonical order, Join
// concatenates their fragments, BuildReport accounts for which fragments reached
// the content and Report builds the report for a prompt against the exact
// content a renderer emits. Each per-component builder is
// exercised on both the empty case (reports false) and a populated case (emits
// its documented fragment), pinning the exact fragment text, the sorted
// axis/parameter order and the determinism the adapters rely on (P7).
package render

import (
	"slices"
	"testing"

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
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// emptySchema returns the empty JSON Schema "{}", which accepts every value.
func emptySchema(t *testing.T) *output.Schema {
	t.Helper()

	schema, err := output.ParseSchema([]byte(`{}`))
	if err != nil {
		t.Fatalf("ParseSchema({}) returned error: %v", err)
	}
	return schema
}

// fullPrompt returns a prompt with every component populated, so Sections
// projects one entry per component in canonical order.
func fullPrompt(t *testing.T) prompt.Prompt {
	t.Helper()

	return prompt.Prompt{
		Task: task.Task{
			Intent: task.IntentExtract,
			Verb:   "Extract",
			Object: "fields",
			Params: map[string]string{"lang": "en"},
		},
		Context: ctxpkg.Context{{Text: "report", Source: "file", Weight: 0.5}},
		Frame: frame.Frame{
			Mode:  frame.FrameModeAnalytic,
			Rules: []frame.InferenceRule{{Name: "decompose", Description: "split"}},
		},
		Audience: audience.Audience{
			Expertise:   0.5,
			Goals:       []string{"learn"},
			Language:    "en-GB",
			Constraints: []string{"short"},
		},
		Style:       style.Style{Axes: map[string]float64{"formality": 1}, Range: vector.Unit01},
		Tone:        tone.Tone{Axes: map[string]float64{"warmth": 0.5}, Range: vector.UnitPM1},
		Constraints: []constraints.Predicate{{Name: "no_hedging"}},
		Output:      output.OutputSpec{Format: output.FormatJSON, MaxTokens: 10},
		Examples:    []examples.Example{{In: "q", Out: "a", Tags: []string{"t"}}},
		Negative:    []examples.AntiExample{{Text: "bad", Why: "wrong"}},
		Reasoning:   reasoning.ReasoningFull,
		Fallback:    fallback.FallbackPolicy{OnMissing: "ask"},
		Generation:  generation.GenerationParams{Temperature: 0.7},
		Meta:        prompt.Meta{ID: "p1", Tags: []string{"a"}},
	}
}

func TestSectionsEmpty(t *testing.T) {
	got := Sections(prompt.Prompt{})
	if len(got) != 0 {
		t.Errorf("Sections(empty) = %#v, want no sections", got)
	}
}

func TestSectionsFull(t *testing.T) {
	sections := Sections(fullPrompt(t))

	wantNames := []string{
		NameTask, NameContext, NameFrame, NameAudience, NameStyle, NameTone,
		NameConstraints, NameOutput, NameExamples, NameNegative, NameReasoning,
		NameFallback, NameGeneration, NameMeta,
	}
	wantFragments := []string{
		"Task: Extract fields (intent=extract)\n  params: lang=en",
		"Context:\n- report (source=file, weight=0.5)",
		"Frame: mode=analytic\n  - decompose: split",
		"Audience: expertise=0.5 goals=learn language=en-GB constraints=short",
		"Style: formality=1.00",
		"Tone: warmth=0.50",
		"Constraints: no_hedging",
		"Output: format=json max_tokens=10",
		"Examples:\n  - in: q -> out: a (tags=t)",
		"Negative:\n  - text: bad (why: wrong)",
		"Reasoning: full",
		"Fallback: on_missing=ask",
		"Generation: temperature=0.7",
		"Meta: id=p1 tags=a",
	}

	if len(sections) != len(wantNames) {
		t.Fatalf("len(sections) = %d, want %d", len(sections), len(wantNames))
	}
	for i, s := range sections {
		if s.Name != wantNames[i] {
			t.Errorf("sections[%d].Name = %q, want %q", i, s.Name, wantNames[i])
		}
		if s.Fragment != wantFragments[i] {
			t.Errorf("sections[%d].Fragment = %q, want %q", i, s.Fragment, wantFragments[i])
		}
	}
}

func TestSectionsOmitsEmptyComponents(t *testing.T) {
	p := prompt.Prompt{
		Task:      task.Task{Verb: "Do"},
		Reasoning: reasoning.ReasoningBrief,
		Meta:      prompt.Meta{ID: "only-some"},
	}

	sections := Sections(p)
	got := make([]string, len(sections))
	for i, s := range sections {
		got[i] = s.Name
	}
	want := []string{NameTask, NameReasoning, NameMeta}
	if !slices.Equal(got, want) {
		t.Errorf("Sections names = %v, want %v", got, want)
	}
}

func TestJoin(t *testing.T) {
	if got := Join(nil); got != "" {
		t.Errorf("Join(nil) = %q, want empty", got)
	}

	sections := []Section{
		{Name: NameTask, Fragment: "one"},
		{Name: NameStyle, Fragment: "two"},
	}
	if got := Join(sections); got != "one\ntwo" {
		t.Errorf("Join = %q, want %q", got, "one\ntwo")
	}
}

func TestBuildReport(t *testing.T) {
	sections := []Section{
		{Name: NameTask, Fragment: "A"},
		{Name: NameStyle, Fragment: "B"},
		{Name: NameTone, Fragment: "C"},
	}

	t.Run("all projected", func(t *testing.T) {
		report := BuildReport(sections, "A\nB\nC")
		if !slices.Equal(report.Projected, []string{NameTask, NameStyle, NameTone}) {
			t.Errorf("Projected = %v, want all three", report.Projected)
		}
		if report.Missing == nil || len(report.Missing) != 0 {
			t.Errorf("Missing = %#v, want a non-nil empty slice", report.Missing)
		}
	})

	t.Run("one missing", func(t *testing.T) {
		report := BuildReport(sections, "A\nC")
		if !slices.Equal(report.Projected, []string{NameTask, NameTone}) {
			t.Errorf("Projected = %v, want [%s %s]", report.Projected, NameTask, NameTone)
		}
		if !slices.Equal(report.Missing, []string{NameStyle}) {
			t.Errorf("Missing = %v, want [%s]", report.Missing, NameStyle)
		}
	})

	t.Run("empty sections", func(t *testing.T) {
		report := BuildReport(nil, "anything")
		if report.Missing == nil {
			t.Error("Missing is nil, want a non-nil empty slice")
		}
		if len(report.Projected) != 0 {
			t.Errorf("Projected = %v, want none", report.Projected)
		}
	})
}

func TestReport(t *testing.T) {
	p := fullPrompt(t)
	sections := Sections(p)

	t.Run("emitted content intact", func(t *testing.T) {
		report := Report(p, Join(sections))
		if len(report.Missing) != 0 {
			t.Errorf("Missing = %v, want empty for a complete prompt", report.Missing)
		}
		if len(report.Projected) != len(sections) {
			t.Errorf("Projected = %v, want one entry per section", report.Projected)
		}
	})

	t.Run("emitted content truncated", func(t *testing.T) {
		// The report is computed against what was emitted, not against the
		// content it might have built: a payload cut to its first fragment
		// must report every later section as missing (FR-09, US-4).
		truncated := Join(sections)[:len(sections[0].Fragment)]
		report := Report(p, truncated)
		if len(report.Missing) == 0 {
			t.Errorf("Missing = %v, want non-empty for truncated content", report.Missing)
		}
		if slices.Contains(report.Missing, sections[0].Name) {
			t.Errorf("Missing = %v, want the surviving first section %q projected",
				report.Missing, sections[0].Name)
		}
	})

	// P7: the same prompt and content yield the same report.
	if !slices.Equal(Report(p, Join(sections)).Projected, Report(p, Join(sections)).Projected) {
		t.Error("Report is not deterministic")
	}
}

func TestTaskSection(t *testing.T) {
	tests := []struct {
		name   string
		task   task.Task
		want   string
		wantOK bool
	}{
		{"empty", task.Task{}, "", false},
		{"verb and object", task.Task{Verb: "Summarise", Object: "the report"}, "Task: Summarise the report", true},
		{"intent only", task.Task{Intent: task.IntentPlan}, "Task: (intent=plan)", true},
		{
			"intent verb object params",
			task.Task{
				Intent: task.IntentExtract,
				Verb:   "Extract",
				Object: "fields",
				Params: map[string]string{"format": "csv", "limit": "10"},
			},
			"Task: Extract fields (intent=extract)\n  params: format=csv limit=10",
			true,
		},
		{"params only", task.Task{Params: map[string]string{"k": "v"}}, "Task:\n  params: k=v", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := taskSection(tt.task)
			if ok != tt.wantOK {
				t.Fatalf("taskSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("taskSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatParams(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]string
		want   string
	}{
		{"nil", nil, ""},
		{"single", map[string]string{"a": "1"}, "a=1"},
		{"sorted by key", map[string]string{"c": "3", "a": "1", "b": "2"}, "a=1 b=2 c=3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatParams(tt.params); got != tt.want {
				t.Errorf("formatParams = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestContextSection(t *testing.T) {
	tests := []struct {
		name   string
		ctx    ctxpkg.Context
		want   string
		wantOK bool
	}{
		{"empty", nil, "", false},
		{
			"one fact",
			ctxpkg.Context{{Text: "doc one", Source: "file", Weight: 0.5}},
			"Context:\n- doc one (source=file, weight=0.5)",
			true,
		},
		{
			"order preserved",
			ctxpkg.Context{
				{Text: "first", Source: "a", Weight: 1},
				{Text: "second", Source: "b", Weight: 0.25},
			},
			"Context:\n- first (source=a, weight=1)\n- second (source=b, weight=0.25)",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := contextSection(tt.ctx)
			if ok != tt.wantOK {
				t.Fatalf("contextSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("contextSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAxisSection(t *testing.T) {
	tests := []struct {
		name   string
		label  string
		axes   map[string]float64
		want   string
		wantOK bool
	}{
		{"empty", "Style", nil, "", false},
		{"sorted by key", "Style", map[string]float64{"b": 2, "a": 1.5}, "Style: a=1.50 b=2.00", true},
		{"signed value", "Tone", map[string]float64{"warmth": -1}, "Tone: warmth=-1.00", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := axisSection(tt.label, tt.axes)
			if ok != tt.wantOK {
				t.Fatalf("axisSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("axisSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOutputSection(t *testing.T) {
	tests := []struct {
		name   string
		spec   output.OutputSpec
		want   string
		wantOK bool
	}{
		{"empty", output.OutputSpec{}, "", false},
		{"format", output.OutputSpec{Format: output.FormatJSON}, "Output: format=json", true},
		{"grammar", output.OutputSpec{Grammar: "g"}, "Output: grammar=g", true},
		{"max tokens", output.OutputSpec{MaxTokens: 10}, "Output: max_tokens=10", true},
		{"schema", output.OutputSpec{Schema: emptySchema(t)}, "Output: schema", true},
		{
			"all",
			output.OutputSpec{Format: output.FormatSchema, Grammar: "g", MaxTokens: 5, Schema: emptySchema(t)},
			"Output: format=schema grammar=g max_tokens=5 schema",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := outputSection(tt.spec)
			if ok != tt.wantOK {
				t.Fatalf("outputSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("outputSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMetaSection(t *testing.T) {
	tests := []struct {
		name   string
		meta   prompt.Meta
		want   string
		wantOK bool
	}{
		{"empty", prompt.Meta{}, "", false},
		{"id", prompt.Meta{ID: "p1"}, "Meta: id=p1", true},
		{"version", prompt.Meta{Version: "2"}, "Meta: version=2", true},
		{"tags", prompt.Meta{Tags: []string{"a", "b"}}, "Meta: tags=a,b", true},
		{"all", prompt.Meta{ID: "p1", Version: "2", Tags: []string{"a", "b"}}, "Meta: id=p1 version=2 tags=a,b", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := metaSection(tt.meta)
			if ok != tt.wantOK {
				t.Fatalf("metaSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("metaSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFrameSection(t *testing.T) {
	tests := []struct {
		name   string
		frame  frame.Frame
		want   string
		wantOK bool
	}{
		{"empty", frame.Frame{}, "", false},
		{"mode only", frame.Frame{Mode: frame.FrameModeAnalytic}, "Frame: mode=analytic", true},
		{
			"rules only",
			frame.Frame{Rules: []frame.InferenceRule{
				{Name: "decompose"},
				{Name: "quantify", Description: "use numbers"},
			}},
			"Frame:\n  - decompose\n  - quantify: use numbers",
			true,
		},
		{
			"mode and rules",
			frame.Frame{Mode: frame.FrameModeCreative, Rules: []frame.InferenceRule{{Name: "diverge"}}},
			"Frame: mode=creative\n  - diverge",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := frameSection(tt.frame)
			if ok != tt.wantOK {
				t.Fatalf("frameSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("frameSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAudienceSection(t *testing.T) {
	tests := []struct {
		name     string
		audience audience.Audience
		want     string
		wantOK   bool
	}{
		{"empty", audience.Audience{}, "", false},
		{"expertise", audience.Audience{Expertise: 0.25}, "Audience: expertise=0.25", true},
		{"goals", audience.Audience{Goals: []string{"learn", "act"}}, "Audience: goals=learn,act", true},
		{"language", audience.Audience{Language: "en-GB"}, "Audience: language=en-GB", true},
		{"constraints", audience.Audience{Constraints: []string{"short"}}, "Audience: constraints=short", true},
		{
			"all",
			audience.Audience{
				Expertise:   1,
				Goals:       []string{"learn"},
				Language:    "en-GB",
				Constraints: []string{"short"},
			},
			"Audience: expertise=1 goals=learn language=en-GB constraints=short",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := audienceSection(tt.audience)
			if ok != tt.wantOK {
				t.Fatalf("audienceSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("audienceSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConstraintsSection(t *testing.T) {
	tests := []struct {
		name   string
		preds  []constraints.Predicate
		want   string
		wantOK bool
	}{
		{"empty", nil, "", false},
		{
			"names in order",
			[]constraints.Predicate{{Name: "no_hedging"}, {Name: "must_cite"}},
			"Constraints: no_hedging, must_cite",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := constraintsSection(tt.preds)
			if ok != tt.wantOK {
				t.Fatalf("constraintsSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("constraintsSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExamplesSection(t *testing.T) {
	tests := []struct {
		name   string
		exs    []examples.Example
		want   string
		wantOK bool
	}{
		{"empty", nil, "", false},
		{
			"with tags",
			[]examples.Example{{In: "q1", Out: "a1", Tags: []string{"t1", "t2"}}},
			"Examples:\n  - in: q1 -> out: a1 (tags=t1,t2)",
			true,
		},
		{
			"without tags",
			[]examples.Example{{In: "q1", Out: "a1"}},
			"Examples:\n  - in: q1 -> out: a1",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := examplesSection(tt.exs)
			if ok != tt.wantOK {
				t.Fatalf("examplesSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("examplesSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNegativeSection(t *testing.T) {
	tests := []struct {
		name   string
		antis  []examples.AntiExample
		want   string
		wantOK bool
	}{
		{"empty", nil, "", false},
		{"text only", []examples.AntiExample{{Text: "bad"}}, "Negative:\n  - text: bad", true},
		{"why only", []examples.AntiExample{{Text: "bad", Why: "wrong"}}, "Negative:\n  - text: bad (why: wrong)", true},
		{"tags only", []examples.AntiExample{{Text: "bad", Tags: []string{"t"}}}, "Negative:\n  - text: bad (tags=t)", true},
		{
			"why and tags",
			[]examples.AntiExample{{Text: "bad", Why: "wrong", Tags: []string{"t"}}},
			"Negative:\n  - text: bad (why: wrong; tags=t)",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := negativeSection(tt.antis)
			if ok != tt.wantOK {
				t.Fatalf("negativeSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("negativeSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReasoningSection(t *testing.T) {
	tests := []struct {
		name   string
		level  reasoning.ReasoningLevel
		want   string
		wantOK bool
	}{
		{"none", reasoning.ReasoningNone, "", false},
		{"brief", reasoning.ReasoningBrief, "Reasoning: brief", true},
		{"full", reasoning.ReasoningFull, "Reasoning: full", true},
		{"tree", reasoning.ReasoningTree, "Reasoning: tree", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := reasoningSection(tt.level)
			if ok != tt.wantOK {
				t.Fatalf("reasoningSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("reasoningSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFallbackSection(t *testing.T) {
	tests := []struct {
		name   string
		policy fallback.FallbackPolicy
		want   string
		wantOK bool
	}{
		{"empty", fallback.FallbackPolicy{}, "", false},
		{"one rule", fallback.FallbackPolicy{OnAmbiguous: "assume"}, "Fallback: on_ambiguous=assume", true},
		{
			"all rules",
			fallback.FallbackPolicy{OnMissing: "ask", OnAmbiguous: "assume", OnRefuse: "decline"},
			"Fallback: on_missing=ask on_ambiguous=assume on_refuse=decline",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := fallbackSection(tt.policy)
			if ok != tt.wantOK {
				t.Fatalf("fallbackSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("fallbackSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGenerationSection(t *testing.T) {
	tests := []struct {
		name   string
		params generation.GenerationParams
		want   string
		wantOK bool
	}{
		{"empty", generation.GenerationParams{}, "", false},
		{
			"all params",
			generation.GenerationParams{
				Temperature:      0.7,
				TopP:             0.9,
				TopK:             40,
				FrequencyPenalty: 0.5,
				PresencePenalty:  0.25,
				MaxTokens:        100,
				Stop:             []string{"###", "END"},
			},
			"Generation: temperature=0.7 top_p=0.9 top_k=40 frequency_penalty=0.5 presence_penalty=0.25 max_tokens=100 stop=###,END",
			true,
		},
		{
			"stop only",
			generation.GenerationParams{Stop: []string{"END"}},
			"Generation: stop=END",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := generationSection(tt.params)
			if ok != tt.wantOK {
				t.Fatalf("generationSection ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("generationSection = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatFloat(t *testing.T) {
	tests := []struct {
		value float64
		want  string
	}{
		{0.5, "0.5"},
		{1, "1"},
		{0.25, "0.25"},
		{-1, "-1"},
		{1.5, "1.5"},
		{100, "100"},
		{0.0001, "0.0001"},
	}

	for _, tt := range tests {
		if got := formatFloat(tt.value); got != tt.want {
			t.Errorf("formatFloat(%v) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

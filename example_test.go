package qiprompt_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/output"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/render/openai"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/task"
	"github.com/qi-lore/qi-prompt/vector"
)

// Example walks the headline flow of the library end to end: build a typed
// prompt.Prompt, score it against a reference with loss.Composite.Eval, and
// render the same value to a provider payload with the OpenAI adapter.
//
// Only the style component is weighted, so the composite loss is the L2
// distance between the two style vectors: sqrt((1.0-0.5)² + (0.5-0.5)²) = 0.5.
func Example() {
	p := prompt.Prompt{
		Task: task.Task{
			Intent: task.IntentExtract,
			Verb:   "Extract",
			Object: "the invoice total",
		},
		Style: style.Style{
			Axes:  map[string]float64{"formality": 1.0, "technicality": 0.5},
			Range: vector.Unit01,
		},
		Output: output.OutputSpec{Format: output.FormatJSON, MaxTokens: 128},
		Meta:   prompt.Meta{ID: "invoice-extract", Version: "1"},
	}

	ref := &prompt.Prompt{
		Style: style.Style{
			Axes:  map[string]float64{"formality": 0.5, "technicality": 0.5},
			Range: vector.Unit01,
		},
	}
	composite := loss.Composite{Weights: loss.Weights{Style: 1}}

	score, err := composite.Eval(context.Background(), p, ref, `{"total": 42}`)
	if err != nil {
		fmt.Println("Eval:", err)
		return
	}

	payload, report, err := openai.New().Render(context.Background(), p)
	if err != nil {
		fmt.Println("Render:", err)
		return
	}

	fmt.Printf("score=%.2f\n", score)
	fmt.Printf("model=%s\n", payload.Model)
	fmt.Printf("projected=%s\n", strings.Join(report.Projected, ","))
	fmt.Println(payload.Messages[0].Content)

	// Output:
	// score=0.50
	// model=gpt-4o-mini
	// projected=task,style,output,meta
	// Task: Extract the invoice total (intent=extract)
	// Style: formality=1.00 technicality=0.50
	// Output: format=json max_tokens=128
	// Meta: id=invoice-extract version=1
}

// Example_schemaScoring scores a prompt whose output is constrained by a JSON
// Schema. The response-conditioned format loss is 0.0 for a conforming response
// and 1.0 for one that violates the schema.
func Example_schemaScoring() {
	schema, err := output.ParseSchema([]byte(`{
		"type": "object",
		"required": ["total"],
		"properties": {"total": {"type": "number"}}
	}`))
	if err != nil {
		fmt.Println("ParseSchema:", err)
		return
	}

	p := prompt.Prompt{
		Output: output.OutputSpec{Format: output.FormatSchema, Schema: schema},
	}
	composite := loss.Composite{Weights: loss.Weights{Format: 1}}

	valid, err := composite.Eval(context.Background(), p, nil, `{"total": 42}`)
	if err != nil {
		fmt.Println("Eval:", err)
		return
	}
	invalid, err := composite.Eval(context.Background(), p, nil, `{"currency": "USD"}`)
	if err != nil {
		fmt.Println("Eval:", err)
		return
	}

	fmt.Printf("valid=%.2f invalid=%.2f\n", valid, invalid)

	// Output: valid=0.00 invalid=1.00
}

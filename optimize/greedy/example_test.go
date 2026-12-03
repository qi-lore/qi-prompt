package greedy_test

import (
	"context"
	"fmt"

	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/optimize"
	"github.com/qi-lore/qi-prompt/optimize/greedy"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

// exampleStyleOf builds a unit-range style vector.
func exampleStyleOf(axes map[string]float64) style.Style {
	return style.Style{Axes: axes, Range: vector.Unit01}
}

// exampleToneOf builds a signed-range tone vector.
func exampleToneOf(axes map[string]float64) tone.Tone {
	return tone.Tone{Axes: axes, Range: vector.UnitPM1}
}

// ExampleOptimizer_Run shows an end-to-end style/tone regression on a toy
// dataset: the optimizer hill-climbs a seed prompt whose style and tone
// coordinates start away from the reference, lowering the composite dataset
// loss.
func ExampleOptimizer_Run() {
	// A toy dataset whose single reference carries both style axes (unit range)
	// and tone axes (signed range).
	ref := &prompt.Prompt{
		Style: exampleStyleOf(map[string]float64{"formality": 0.5, "technicality": 0.5}),
		Tone:  exampleToneOf(map[string]float64{"warmth": 0.4}),
	}
	dataset := optimize.Dataset{Samples: []optimize.Sample{{Ref: ref}}}

	// A seed candidate that starts away from the reference on both components.
	seed := prompt.Prompt{
		Style: exampleStyleOf(map[string]float64{"formality": 0.0, "technicality": 0.0}),
		Tone:  exampleToneOf(map[string]float64{"warmth": 0.0}),
		Meta:  prompt.Meta{ID: "seed", Version: "1"},
	}

	composite := loss.Composite{Weights: loss.Weights{Style: 1, Tone: 1}}

	opt, err := greedy.New()
	if err != nil {
		fmt.Println("New:", err)
		return
	}

	_, snap, err := opt.Run(context.Background(), seed, composite, dataset)
	if err != nil {
		fmt.Println("Run:", err)
		return
	}

	fmt.Printf("initial=%.2f final=%.2f\n", snap.Initial, snap.Final)

	// Output: initial=1.11 final=0.00
}

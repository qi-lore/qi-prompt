// This file extends the greedy optimizer tests to the error path: an invalid
// composite weight makes the dataset loss fail, and Run surfaces that error
// rather than returning a prompt.
package greedy_test

import (
	"context"
	"testing"

	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/optimize"
	"github.com/qi-lore/qi-prompt/optimize/greedy"
	"github.com/qi-lore/qi-prompt/prompt"
)

// TestRunSurfacesInitialLossError pins that Run reports an error when the
// initial dataset loss cannot be computed (here a negative weight fails
// Weights.Validate), returning before any search step.
func TestRunSurfacesInitialLossError(t *testing.T) {
	ctx := context.Background()

	p := prompt.Prompt{}
	d := optimize.Dataset{Samples: []optimize.Sample{{Ref: &prompt.Prompt{}}}}
	l := loss.Composite{Weights: loss.Weights{Style: -1}}

	opt, err := greedy.New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	if _, _, err := opt.Run(ctx, p, l, d); err == nil {
		t.Fatal("Run = nil error, want the invalid-weight error")
	}
}

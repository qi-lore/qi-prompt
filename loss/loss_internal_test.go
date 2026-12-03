// This file verifies the unexported internals of the loss composition
// white-box: the weightFor mapping's rejection of a name that is not a
// registered measure, and evalMeasure's error for a name the measure registry
// does not know. Both guard the single mapping between the Weights fields and
// the measure registry.
package loss

import (
	"context"
	"testing"

	"github.com/qi-lore/qi-prompt/prompt"
)

// TestWeightForUnknownName pins that weightFor reports a miss for a name it does
// not cover, so the Weights struct and the registry cannot silently drift.
func TestWeightForUnknownName(t *testing.T) {
	var w Weights

	weight, ok := w.weightFor("not_a_measure")
	if ok {
		t.Errorf("weightFor(unknown) ok = true, want false")
	}
	if weight != 0 {
		t.Errorf("weightFor(unknown) weight = %v, want 0", weight)
	}
}

// TestEvalMeasureUnknownName pins that evalMeasure surfaces an error for a name
// the measure registry does not know.
func TestEvalMeasureUnknownName(t *testing.T) {
	if _, err := evalMeasure(context.Background(), "not_a_measure", 1, prompt.Prompt{}, nil); err == nil {
		t.Error("evalMeasure(unknown) = nil error, want an error")
	}
}

// Package optimize_test verifies the optimization boundary black-box: that the
// Optimizer interface is implementable by a type outside the package, that
// Dataset.Loss reduces a dataset and a composite loss to their mean, and that
// Dataset and LossSnapshot persist through JSON (FR-11).
package optimize_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/optimize"
	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/vector"
)

// stubOptimizer is a minimal optimize.Optimizer. Its only purpose is to prove
// the interface is implementable by a type outside the optimize package.
type stubOptimizer struct {
	out  prompt.Prompt
	snap optimize.LossSnapshot
}

// Run implements optimize.Optimizer.
func (s *stubOptimizer) Run(_ context.Context, _ prompt.Prompt, _ loss.Composite, _ optimize.Dataset) (prompt.Prompt, optimize.LossSnapshot, error) {
	return s.out, s.snap, nil
}

// Compile-time assurance that the interface is implementable.
var _ optimize.Optimizer = (*stubOptimizer)(nil)

// TestOptimizerImplementable checks a type outside the package satisfies the
// boundary and its values flow through unchanged.
func TestOptimizerImplementable(t *testing.T) {
	want := prompt.Prompt{Meta: prompt.Meta{ID: "out"}}
	wantSnap := optimize.LossSnapshot{Initial: 2, Final: 1, Steps: 3}
	var opt optimize.Optimizer = &stubOptimizer{out: want, snap: wantSnap}

	got, snap, err := opt.Run(context.Background(), prompt.Prompt{}, loss.Composite{}, optimize.Dataset{})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Run prompt = %+v, want %+v", got, want)
	}
	if snap != wantSnap {
		t.Errorf("Run snapshot = %+v, want %+v", snap, wantSnap)
	}
}

// mustStyle builds a unit-range style vector from axes.
func mustStyle(axes map[string]float64) style.Style {
	return style.Style{Axes: axes, Range: vector.Unit01}
}

// TestDatasetLossMean pins that Loss is the arithmetic mean of the composite
// loss over the samples.
func TestDatasetLossMean(t *testing.T) {
	// Two references one unit apart on a single style axis, so the mean of the
	// per-sample style distances from a zero candidate is (1 + 0) / 2 = 0.5.
	d := optimize.Dataset{Samples: []optimize.Sample{
		{Ref: &prompt.Prompt{Style: mustStyle(map[string]float64{"formality": 1})}},
		{Ref: &prompt.Prompt{Style: mustStyle(map[string]float64{"formality": 0})}},
	}}
	p := prompt.Prompt{Style: mustStyle(map[string]float64{"formality": 0})}
	l := loss.Composite{Weights: loss.Weights{Style: 1}}

	got, err := d.Loss(context.Background(), l, p)
	if err != nil {
		t.Fatalf("Loss returned error: %v", err)
	}
	const want = 0.5
	if got != want {
		t.Errorf("Loss = %v, want %v", got, want)
	}
}

// TestDatasetLossEmpty checks that a dataset with no samples contributes no
// loss: there is nothing to evaluate against.
func TestDatasetLossEmpty(t *testing.T) {
	var d optimize.Dataset
	l := loss.Composite{Weights: loss.Weights{Style: 1}}

	got, err := d.Loss(context.Background(), l, prompt.Prompt{})
	if err != nil {
		t.Fatalf("Loss returned error: %v", err)
	}
	if got != 0 {
		t.Errorf("Loss = %v, want 0", got)
	}
}

// TestDatasetLossPropagatesError pins that a sample that cannot be evaluated
// fails fast with a wrapped error rather than a silent zero.
func TestDatasetLossPropagatesError(t *testing.T) {
	// A weighted reference-dependent measure (style) with a nil reference is an
	// evaluation error.
	d := optimize.Dataset{Samples: []optimize.Sample{{Response: "ignored"}}}
	l := loss.Composite{Weights: loss.Weights{Style: 1}}

	if _, err := d.Loss(context.Background(), l, prompt.Prompt{}); err == nil {
		t.Fatal("Loss = nil error, want an error for a sample with no reference")
	}
}

// TestDatasetJSONRoundTrip pins FR-11: a Dataset and a LossSnapshot persist and
// reload without loss.
func TestDatasetJSONRoundTrip(t *testing.T) {
	original := optimize.Dataset{Samples: []optimize.Sample{
		{
			Ref: &prompt.Prompt{
				Style: mustStyle(map[string]float64{"formality": 0.7, "technicality": 0.8}),
				Meta:  prompt.Meta{ID: "ref-1", Version: "2", Tags: []string{"a", "b"}},
			},
			Response: "a candidate response",
		},
		{Response: "no reference"},
	}}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var back optimize.Dataset
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if !reflect.DeepEqual(back, original) {
		t.Errorf("dataset round-trip = %+v, want %+v", back, original)
	}
}

// TestLossSnapshotJSONRoundTrip pins FR-11 for the snapshot.
func TestLossSnapshotJSONRoundTrip(t *testing.T) {
	original := optimize.LossSnapshot{Initial: 1.5, Final: 0.25, Steps: 7}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var back optimize.LossSnapshot
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if back != original {
		t.Errorf("snapshot round-trip = %+v, want %+v", back, original)
	}
}

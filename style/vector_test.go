// Package style_test verifies the style component's continuous-vector behaviour
// against the AS-1 acceptance scenario.
package style_test

import (
	"math"
	"testing"

	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/vector"
)

// AS-1: the L2 distance between style {formality:0.7, technicality:0.8} and the
// reference {formality:0.5, technicality:0.5} is ≈ 0.36.
func TestVectorDistanceEuclideanAS1(t *testing.T) {
	candidate := style.Vector{
		Axes:  map[string]float64{"formality": 0.7, "technicality": 0.8},
		Range: vector.Unit01,
	}
	reference := style.Vector{
		Axes:  map[string]float64{"formality": 0.5, "technicality": 0.5},
		Range: vector.Unit01,
	}

	got, err := candidate.Distance(reference, vector.Euclidean)
	if err != nil {
		t.Fatalf("Distance returned error: %v", err)
	}

	const want = 0.36055512754639896 // sqrt(0.13)
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("Distance = %v, want ≈ %v", got, want)
	}
}

func TestVectorNormalizeClampsToUnit01(t *testing.T) {
	v := style.Vector{
		Axes:  map[string]float64{"formality": 1.4, "technicality": -0.1},
		Range: vector.Unit01,
	}

	got := v.Normalize()

	if got.Axes["formality"] != 1 || got.Axes["technicality"] != 0 {
		t.Errorf("Normalize() = %v, want {formality:1 technicality:0}", got.Axes)
	}
}

func TestVectorDistanceCosineIsSymmetric(t *testing.T) {
	a := style.Vector{Axes: map[string]float64{"formality": 1, "technicality": 0}}
	b := style.Vector{Axes: map[string]float64{"formality": 0, "technicality": 1}}

	ab, err := a.Distance(b, vector.Cosine)
	if err != nil {
		t.Fatalf("Distance(a, b) returned error: %v", err)
	}
	ba, err := b.Distance(a, vector.Cosine)
	if err != nil {
		t.Fatalf("Distance(b, a) returned error: %v", err)
	}

	if math.Abs(ab-ba) > 1e-9 {
		t.Errorf("cosine distance not symmetric: %v vs %v", ab, ba)
	}
}

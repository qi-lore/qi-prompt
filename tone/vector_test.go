// Package tone_test verifies the tone component's continuous-vector behaviour,
// including distance and normalisation over the signed unit range.
package tone_test

import (
	"math"
	"testing"

	"github.com/qi-lore/qi-prompt/tone"
	"github.com/qi-lore/qi-prompt/vector"
)

func TestVectorDistanceEuclideanOnUnitPM1(t *testing.T) {
	a := tone.Vector{Axes: map[string]float64{"valence": 0.4, "urgency": 0.5}, Range: vector.UnitPM1}
	b := tone.Vector{Axes: map[string]float64{"valence": -0.4, "urgency": 0.5}, Range: vector.UnitPM1}

	got, err := a.Distance(b, vector.Euclidean)
	if err != nil {
		t.Fatalf("Distance returned error: %v", err)
	}

	if math.Abs(got-0.8) > 1e-9 {
		t.Errorf("Distance = %v, want 0.8", got)
	}
}

func TestVectorNormalizeClampsToUnitPM1(t *testing.T) {
	v := tone.Vector{Axes: map[string]float64{"valence": 1.5}, Range: vector.UnitPM1}

	got := v.Normalize()

	if got.Axes["valence"] != 1 {
		t.Errorf("Normalize()[valence] = %v, want 1", got.Axes["valence"])
	}
}

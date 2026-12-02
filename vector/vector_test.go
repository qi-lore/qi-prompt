// Package vector_test exercises the shared continuous-vector behaviour (range
// normalisation, cosine and Euclidean distance, JSON persistence) that the
// style and tone components build on.
package vector_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/qi-lore/qi-prompt/vector"
)

func approx(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("got %v, want ≈ %v", got, want)
	}
}

func TestVectorNormalizeClampsEachAxisToUnit01(t *testing.T) {
	v := vector.Vector{
		Axes:  map[string]float64{"low": -0.2, "ok": 0.5, "high": 1.5},
		Range: vector.Unit01,
	}

	got := v.Normalize()

	want := map[string]float64{"low": 0, "ok": 0.5, "high": 1}
	for name, w := range want {
		if got.Axes[name] != w {
			t.Errorf("Normalize()[%q] = %v, want %v", name, got.Axes[name], w)
		}
	}
	if v.Axes["low"] != -0.2 || v.Axes["high"] != 1.5 {
		t.Errorf("Normalize mutated the receiver: %v", v.Axes)
	}
}

func TestVectorNormalizeClampsToUnitPM1(t *testing.T) {
	v := vector.Vector{
		Axes:  map[string]float64{"a": -2, "b": 0, "c": 2},
		Range: vector.UnitPM1,
	}

	got := v.Normalize()

	if got.Axes["a"] != -1 || got.Axes["b"] != 0 || got.Axes["c"] != 1 {
		t.Errorf("Normalize() = %v, want {a:-1 b:0 c:1}", got.Axes)
	}
}

func TestVectorNormalizeUnknownRangeLeavesAxesUnchanged(t *testing.T) {
	v := vector.Vector{Axes: map[string]float64{"a": 5}, Range: vector.RangeUnknown}

	got := v.Normalize()

	if got.Axes["a"] != 5 {
		t.Errorf("Normalize()[a] = %v, want 5 for RangeUnknown", got.Axes["a"])
	}
}

func TestVectorDistanceEuclidean(t *testing.T) {
	a := vector.Vector{Axes: map[string]float64{"x": 0.7, "y": 0.8}}
	b := vector.Vector{Axes: map[string]float64{"x": 0.5, "y": 0.5}}

	got, err := a.Distance(b, vector.Euclidean)
	if err != nil {
		t.Fatalf("Distance returned error: %v", err)
	}

	approx(t, got, math.Sqrt(0.13))
}

func TestVectorDistanceEuclideanIsZeroForIdenticalVectors(t *testing.T) {
	a := vector.Vector{Axes: map[string]float64{"x": 1, "y": 2}}

	got, err := a.Distance(a, vector.Euclidean)
	if err != nil {
		t.Fatalf("Distance returned error: %v", err)
	}

	approx(t, got, 0)
}

func TestVectorDistanceEuclideanUsesUnionOfAxes(t *testing.T) {
	a := vector.Vector{Axes: map[string]float64{"x": 0.5}}
	b := vector.Vector{Axes: map[string]float64{"y": 0.5}}

	got, err := a.Distance(b, vector.Euclidean)
	if err != nil {
		t.Fatalf("Distance returned error: %v", err)
	}

	approx(t, got, math.Sqrt(0.5)) // axes missing on one side count as 0.0
}

func TestVectorDistanceCosine(t *testing.T) {
	tests := []struct {
		name string
		a    vector.Vector
		b    vector.Vector
		want float64
	}{
		{
			name: "identical",
			a:    vector.Vector{Axes: map[string]float64{"x": 1, "y": 2}},
			b:    vector.Vector{Axes: map[string]float64{"x": 1, "y": 2}},
			want: 0,
		},
		{
			name: "orthogonal",
			a:    vector.Vector{Axes: map[string]float64{"x": 1}},
			b:    vector.Vector{Axes: map[string]float64{"y": 1}},
			want: 1,
		},
		{
			name: "opposite",
			a:    vector.Vector{Axes: map[string]float64{"x": 1}},
			b:    vector.Vector{Axes: map[string]float64{"x": -1}},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Distance(tt.b, vector.Cosine)
			if err != nil {
				t.Fatalf("Distance returned error: %v", err)
			}
			approx(t, got, tt.want)
		})
	}
}

func TestVectorDistanceCosineRejectsZeroLengthVector(t *testing.T) {
	a := vector.Vector{Axes: map[string]float64{"x": 1}}
	b := vector.Vector{Axes: map[string]float64{}}

	if _, err := a.Distance(b, vector.Cosine); err == nil {
		t.Error("Distance(cosine) with a zero-length vector: got nil error, want error")
	}
}

func TestVectorDistanceRejectsUnknownMetric(t *testing.T) {
	a := vector.Vector{Axes: map[string]float64{"x": 1}}

	if _, err := a.Distance(a, vector.MetricUnknown); err == nil {
		t.Error("Distance(unknown metric): got nil error, want error")
	}
}

func TestVectorJSONRoundTrip(t *testing.T) {
	v := vector.Vector{Axes: map[string]float64{"formality": 0.7}, Range: vector.Unit01}

	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var got vector.Vector
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if got.Range != vector.Unit01 || got.Axes["formality"] != 0.7 {
		t.Errorf("round trip = %+v, want Range=Unit01 formality=0.7", got)
	}
}

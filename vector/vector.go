// Package vector provides the shared continuous-vector representation used by
// the style and tone components: a named-axis vector together with its value
// range, the cosine and Euclidean distance metrics, and axis normalisation.
//
// The style and tone packages define distinct types whose underlying type is
// Vector, so both components share this behaviour without sharing an identity.
package vector

import (
	"fmt"
	"math"
)

// Range describes the interval every axis of a Vector is expected to lie in.
type Range int

const (
	// RangeUnknown is the zero value; Normalize leaves the axes unchanged.
	RangeUnknown Range = iota
	// Unit01 constrains each axis to the closed interval [0, 1].
	Unit01
	// UnitPM1 constrains each axis to the closed interval [-1, 1].
	UnitPM1
)

// Metric identifies a distance metric supported by Vector.Distance.
type Metric int

const (
	// MetricUnknown is the zero value; it is not a valid metric.
	MetricUnknown Metric = iota
	// Cosine is the cosine distance, 1 - cos(v, o), in [0, 2].
	Cosine
	// Euclidean is the L2 distance, ||v - o||.
	Euclidean
)

// Vector is a continuous vector indexed by named axes. Two Vectors are compared
// over the union of their axes; an axis absent from one side contributes 0.0 on
// that side.
//
// Vector values are immutable by convention: Normalize and Distance never mutate
// the receiver or their argument. A Vector is safe for concurrent reads, but its
// Axes map must not be mutated after construction.
type Vector struct {
	Axes  map[string]float64 `json:"axes"`
	Range Range              `json:"range"`
}

// Normalize returns a copy of v with every axis clamped to v's Range: axes below
// the interval are moved to its lower bound and axes above it to the upper
// bound; axes already inside are unchanged. A Vector with RangeUnknown is
// returned unchanged. The result always owns a fresh Axes map, so v is not
// modified.
func (v *Vector) Normalize() Vector {
	lo, hi, clamp := bounds(v.Range)

	axes := make(map[string]float64, len(v.Axes))
	for name, value := range v.Axes {
		if clamp {
			value = math.Min(math.Max(value, lo), hi)
		}
		axes[name] = value
	}

	return Vector{Axes: axes, Range: v.Range}
}

// Distance returns the distance between v and o under metric m, computed over
// the union of their axes; an axis present in only one Vector contributes 0.0 on
// the other side. Distance returns an error for an unknown metric, and for
// Cosine distance when either Vector has zero length.
func (v *Vector) Distance(o Vector, m Metric) (float64, error) {
	switch m {
	case Euclidean:
		return euclidean(*v, o), nil
	case Cosine:
		return cosine(*v, o)
	default:
		return 0, fmt.Errorf("vector: unsupported metric %d", int(m))
	}
}

// bounds reports the inclusive interval for r and whether axes should be
// clamped to it. RangeUnknown yields clamp == false.
func bounds(r Range) (lo, hi float64, clamp bool) {
	switch r {
	case Unit01:
		return 0, 1, true
	case UnitPM1:
		return -1, 1, true
	default:
		return 0, 0, false
	}
}

// euclidean returns ||a - b|| over the union of the axes.
func euclidean(a, b Vector) float64 {
	var sum float64

	for name, av := range a.Axes {
		delta := av - b.Axes[name] // b.Axes[name] is 0.0 when absent
		sum += delta * delta
	}
	for name, bv := range b.Axes {
		if _, ok := a.Axes[name]; ok {
			continue
		}
		sum += bv * bv
	}

	return math.Sqrt(sum)
}

// cosine returns 1 - cos(a, b) over the union of the axes. It returns an error
// when either vector has zero length, for which the cosine is undefined.
func cosine(a, b Vector) (float64, error) {
	var dot, normA, normB float64

	for name, av := range a.Axes {
		bv := b.Axes[name] // 0.0 when absent
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}
	for name, bv := range b.Axes {
		if _, ok := a.Axes[name]; ok {
			continue
		}
		normB += bv * bv
	}

	if normA == 0 || normB == 0 {
		return 0, fmt.Errorf("vector: cosine distance undefined for a zero-length vector")
	}

	// Clamp the similarity to [-1, 1] to absorb floating-point drift.
	similarity := dot / (math.Sqrt(normA) * math.Sqrt(normB))
	similarity = math.Min(math.Max(similarity, -1), 1)

	return 1 - similarity, nil
}

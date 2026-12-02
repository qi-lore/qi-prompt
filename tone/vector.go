// Package tone models the tone of a prompt as a continuous vector over named
// axes. Tone axes use signed ranges: [-1, 1] for valence-like axes (for example
// "warmth") and [0, 1] for the others. Vector shares its representation and
// distance behaviour with the style component through the vector package.
package tone

import "github.com/qi-lore/qi-prompt/vector"

// Vector is a tone vector. Its underlying type is vector.Vector, but it is a
// distinct type so that tone and style values cannot be confused. The single
// Range field records the interval the axes are normalised to; a change toward
// per-axis ranges is deferred until a concrete need appears.
//
// Vector values are immutable by convention: Distance and Normalize never mutate
// the receiver or their argument. A Vector is safe for concurrent reads, but its
// Axes map must not be mutated after construction.
type Vector vector.Vector

// Distance reports the distance from v to o under metric m. See
// vector.Vector.Distance for the axis-alignment and error semantics.
func (v Vector) Distance(o Vector, m vector.Metric) (float64, error) {
	return vector.Vector(v).Distance(vector.Vector(o), m)
}

// Normalize returns a copy of v with every axis clamped to v's Range. The
// receiver is not modified. See vector.Vector.Normalize for the semantics.
func (v Vector) Normalize() Vector {
	return Vector(vector.Vector(v).Normalize())
}

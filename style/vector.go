// Package style models the writing style of a prompt as a continuous vector
// over named axes normalised to the unit interval [0, 1] (for example
// "formality" or "technicality"). Vector shares its representation and distance
// behaviour with the tone component through the vector package.
package style

import "github.com/qi-lore/qi-prompt/vector"

// Vector is a style vector whose axes are normalised to [0, 1]. Its underlying
// type is vector.Vector, but it is a distinct type so that style and tone values
// cannot be confused. Style axes are user-extensible; canonical axis names are
// suggested rather than enforced.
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

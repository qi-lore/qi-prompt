// Package style models the writing style of a prompt as a continuous vector
// over named axes normalised to the unit interval [0, 1] (for example
// "formality" or "technicality"). Style shares its representation and distance
// behaviour with the tone component through the vector package.
package style

import "github.com/qi-lore/qi-prompt/vector"

// Style is a style vector whose axes are normalised to [0, 1]. Its underlying
// type is vector.Vector, but it is a distinct type so that style and tone values
// cannot be confused. Style axes are user-extensible; canonical axis names are
// suggested rather than enforced.
//
// Style values are immutable by convention: Distance and Normalize never mutate
// the receiver or their argument. A Style is safe for concurrent reads, but its
// Axes map must not be mutated after construction.
type Style vector.Vector

// Distance reports the distance from v to o under metric m. See
// vector.Vector.Distance for the axis-alignment and error semantics.
func (v *Style) Distance(o Style, m vector.Metric) (float64, error) {
	self := vector.Vector(*v)
	return self.Distance(vector.Vector(o), m)
}

// Normalize returns a copy of v with every axis clamped to v's Range. The
// receiver is not modified. See vector.Vector.Normalize for the semantics.
func (v *Style) Normalize() Style {
	self := vector.Vector(*v)
	return Style(self.Normalize())
}

// This file verifies the unexported local-move helpers of the greedy optimizer
// white-box: that moveStyle and moveTone clone the axis map (creating it when
// absent), clamp to their respective bounds, and report no change when a
// coordinate is pinned at a bound, and that clamp respects its interval.
package greedy

import (
	"testing"

	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/style"
	"github.com/qi-lore/qi-prompt/tone"
)

func TestMoveStyle(t *testing.T) {
	t.Run("moves an existing axis without mutating the receiver", func(t *testing.T) {
		p := prompt.Prompt{Style: style.Style{Axes: map[string]float64{"f": 0.5}}}

		got, ok := moveStyle(p, "f", 0.25)
		if !ok {
			t.Fatal("moveStyle ok = false, want true")
		}
		if got.Style.Axes["f"] != 0.75 {
			t.Errorf("moved axis = %v, want 0.75", got.Style.Axes["f"])
		}
		if p.Style.Axes["f"] != 0.5 {
			t.Errorf("receiver was mutated: f = %v, want 0.5", p.Style.Axes["f"])
		}
	})

	t.Run("creates the map for an absent axis", func(t *testing.T) {
		got, ok := moveStyle(prompt.Prompt{}, "f", 0.1)
		if !ok {
			t.Fatal("moveStyle ok = false, want true")
		}
		if got.Style.Axes["f"] != 0.1 {
			t.Errorf("axis = %v, want 0.1", got.Style.Axes["f"])
		}
	})

	t.Run("clamps at the upper bound", func(t *testing.T) {
		p := prompt.Prompt{Style: style.Style{Axes: map[string]float64{"f": 0.95}}}

		got, ok := moveStyle(p, "f", 0.5)
		if !ok {
			t.Fatal("moveStyle ok = false, want true")
		}
		if got.Style.Axes["f"] != 1 {
			t.Errorf("clamped axis = %v, want 1", got.Style.Axes["f"])
		}
	})

	t.Run("reports no change when pinned at the bound", func(t *testing.T) {
		p := prompt.Prompt{Style: style.Style{Axes: map[string]float64{"f": 1}}}

		if _, ok := moveStyle(p, "f", 0.1); ok {
			t.Error("moveStyle at the upper bound changed the prompt, want no change")
		}
	})
}

func TestMoveTone(t *testing.T) {
	t.Run("moves an existing axis without mutating the receiver", func(t *testing.T) {
		p := prompt.Prompt{Tone: tone.Tone{Axes: map[string]float64{"w": 0}}}

		got, ok := moveTone(p, "w", -0.5)
		if !ok {
			t.Fatal("moveTone ok = false, want true")
		}
		if got.Tone.Axes["w"] != -0.5 {
			t.Errorf("moved axis = %v, want -0.5", got.Tone.Axes["w"])
		}
		if p.Tone.Axes["w"] != 0 {
			t.Errorf("receiver was mutated: w = %v, want 0", p.Tone.Axes["w"])
		}
	})

	t.Run("creates the map for an absent axis", func(t *testing.T) {
		got, ok := moveTone(prompt.Prompt{}, "w", 0.5)
		if !ok {
			t.Fatal("moveTone ok = false, want true")
		}
		if got.Tone.Axes["w"] != 0.5 {
			t.Errorf("axis = %v, want 0.5", got.Tone.Axes["w"])
		}
	})

	t.Run("reports no change when pinned at the bound", func(t *testing.T) {
		p := prompt.Prompt{Tone: tone.Tone{Axes: map[string]float64{"w": 1}}}

		if _, ok := moveTone(p, "w", 0.1); ok {
			t.Error("moveTone at the upper bound changed the prompt, want no change")
		}
	})
}

func TestClamp(t *testing.T) {
	tests := []struct {
		name string
		v    float64
		want float64
	}{
		{"below lower bound", -2, 0},
		{"inside interval", 0.5, 0.5},
		{"above upper bound", 3, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clamp(tt.v, 0, 1); got != tt.want {
				t.Errorf("clamp(%v, 0, 1) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

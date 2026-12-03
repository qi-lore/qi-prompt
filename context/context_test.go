// Package context_test verifies the context component: the Fact record's JSON
// round-trip and the deterministic Sufficiency heuristic.
package context_test

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"

	ctxpkg "github.com/qi-lore/qi-prompt/context"
)

var (
	t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 = t0.Add(24 * time.Hour)
	t2 = t0.Add(48 * time.Hour)
)

func TestFactJSONRoundTrip(t *testing.T) {
	original := ctxpkg.Fact{
		Text:      "the sky is blue",
		Weight:    0.75,
		Source:    "wiki",
		Freshness: t1,
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got ctxpkg.Fact
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

func TestFactJSONTags(t *testing.T) {
	data, err := json.Marshal(ctxpkg.Fact{})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	for _, key := range []string{"text", "weight", "source", "freshness"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("marshalled Fact is missing json key %q; got %s", key, data)
		}
	}
}

func TestContextJSONRoundTrip(t *testing.T) {
	original := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 0.5, Source: "s2", Freshness: t2},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got ctxpkg.Context
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

func TestSufficiencyEmptyIsZero(t *testing.T) {
	empty := ctxpkg.Context{}
	if got := empty.Sufficiency(); got != 0 {
		t.Errorf("empty Context Sufficiency() = %v, want 0", got)
	}

	var nilCtx ctxpkg.Context
	if got := nilCtx.Sufficiency(); got != 0 {
		t.Errorf("nil Context Sufficiency() = %v, want 0", got)
	}
}

func TestSufficiencyWithinUnitInterval(t *testing.T) {
	cases := map[string]ctxpkg.Context{
		"single": {
			{Text: "a", Weight: 100, Source: "s", Freshness: t0},
		},
		"many": {
			{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
			{Text: "b", Weight: 1, Source: "s2", Freshness: t1},
			{Text: "c", Weight: 1, Source: "s3", Freshness: t2},
		},
		"negative weight": {
			{Text: "a", Weight: -5, Source: "s", Freshness: t0},
		},
		"zero time": {
			{Text: "a", Weight: 1, Source: "s", Freshness: time.Time{}},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := c.Sufficiency()
			if got < 0 || got > 1 || math.IsNaN(got) {
				t.Errorf("Sufficiency() = %v, want in [0,1]", got)
			}
		})
	}
}

func TestSufficiencyIsDeterministic(t *testing.T) {
	c := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 2, Source: "s2", Freshness: t2},
		{Text: "c", Weight: 3, Source: "s1", Freshness: t1},
	}

	first := c.Sufficiency()
	for i := 0; i < 10; i++ {
		if got := c.Sufficiency(); got != first {
			t.Fatalf("Sufficiency() = %v on run %d, want stable %v", got, i, first)
		}
	}
}

// TestSufficiencyIgnoresWallClock proves the heuristic depends only on the
// facts themselves: shifting every timestamp by the same offset must not change
// the result, so it cannot be reading time.Now().
func TestSufficiencyIgnoresWallClock(t *testing.T) {
	c := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 2, Source: "s2", Freshness: t2},
	}

	shifted := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0.Add(10000 * time.Hour)},
		{Text: "b", Weight: 2, Source: "s2", Freshness: t2.Add(10000 * time.Hour)},
	}

	if got, want := shifted.Sufficiency(), c.Sufficiency(); math.Abs(got-want) > 1e-12 {
		t.Errorf("shifted Sufficiency() = %v, want %v (wall-clock dependent?)", got, want)
	}
}

func TestSufficiencyIsOrderIndependent(t *testing.T) {
	c := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 2, Source: "s2", Freshness: t2},
		{Text: "c", Weight: 3, Source: "s3", Freshness: t1},
	}
	reordered := ctxpkg.Context{c[2], c[0], c[1]}

	if got, want := reordered.Sufficiency(), c.Sufficiency(); math.Abs(got-want) > 1e-12 {
		t.Errorf("reordered Sufficiency() = %v, want %v", got, want)
	}
}

// TestSufficiencyMonotonicOnAppend checks the heuristic never decreases when a
// fact at or before the newest timestamp is appended.
func TestSufficiencyMonotonicOnAppend(t *testing.T) {
	base := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 2, Source: "s2", Freshness: t2},
	}

	tests := []struct {
		name string
		add  ctxpkg.Fact
	}{
		{"same source, newest", ctxpkg.Fact{Text: "c", Weight: 0.2, Source: "s1", Freshness: t2}},
		{"new source, newest", ctxpkg.Fact{Text: "d", Weight: 0.5, Source: "s3", Freshness: t2}},
		{"older fact", ctxpkg.Fact{Text: "e", Weight: 0.1, Source: "s4", Freshness: t0}},
		{"zero weight, newest", ctxpkg.Fact{Text: "f", Weight: 0, Source: "s1", Freshness: t2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := base.Sufficiency()

			grown := make(ctxpkg.Context, len(base), len(base)+1)
			copy(grown, base)
			grown = append(grown, tt.add)

			after := grown.Sufficiency()
			if after < before {
				t.Errorf("Sufficiency() dropped from %v to %v after appending %#v", before, after, tt.add)
			}
		})
	}
}

// TestSufficiencyMoreSourcesIncrease checks that, holding other inputs fixed,
// adding a distinct source raises Sufficiency.
func TestSufficiencyMoreSourcesIncrease(t *testing.T) {
	one := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 1, Source: "s1", Freshness: t0},
	}
	two := ctxpkg.Context{
		{Text: "a", Weight: 1, Source: "s1", Freshness: t0},
		{Text: "b", Weight: 1, Source: "s2", Freshness: t0},
	}

	if got, want := two.Sufficiency(), one.Sufficiency(); got <= want {
		t.Errorf("two sources Sufficiency() = %v, want > one-source %v", got, want)
	}
}

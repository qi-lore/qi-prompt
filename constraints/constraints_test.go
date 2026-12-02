// Package constraints_test verifies the constraint component: the named
// predicate registry, predicate evaluation, JSON persistence by name, and the
// component loss L_K that implements acceptance scenario AS-3.
package constraints_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/constraints"
)

// as3Predicates is the constraint set named by AS-3.
func as3Predicates(t *testing.T) []constraints.Predicate {
	t.Helper()

	preds, err := constraints.FromNames([]string{"no_hedging", "must_cite"})
	if err != nil {
		t.Fatalf("FromNames([no_hedging must_cite]) returned error: %v", err)
	}
	return preds
}

func TestLookup(t *testing.T) {
	for _, name := range []string{"no_hedging", "must_cite"} {
		pred, ok := constraints.Lookup(name)
		if !ok {
			t.Fatalf("Lookup(%q) ok = false, want true", name)
		}
		if pred.Name != name {
			t.Errorf("Lookup(%q).Name = %q, want %q", name, pred.Name, name)
		}
		if pred.Eval == nil {
			t.Errorf("Lookup(%q).Eval is nil, want a function", name)
		}
	}
}

func TestLookupUnknown(t *testing.T) {
	if pred, ok := constraints.Lookup("does_not_exist"); ok {
		t.Errorf("Lookup(unknown) = %#v, ok = true; want ok = false", pred)
	}
}

func TestFromNames(t *testing.T) {
	preds, err := constraints.FromNames([]string{"no_hedging", "must_cite"})
	if err != nil {
		t.Fatalf("FromNames returned error: %v", err)
	}
	if len(preds) != 2 {
		t.Fatalf("len(preds) = %d, want 2", len(preds))
	}
	for i, want := range []string{"no_hedging", "must_cite"} {
		if preds[i].Name != want {
			t.Errorf("preds[%d].Name = %q, want %q", i, preds[i].Name, want)
		}
	}
}

func TestFromNamesUnknown(t *testing.T) {
	if _, err := constraints.FromNames([]string{"nope"}); err == nil {
		t.Error("FromNames([nope]) error = nil, want an error")
	}
}

func TestNoHedging(t *testing.T) {
	pred, ok := constraints.Lookup("no_hedging")
	if !ok {
		t.Fatal("Lookup(no_hedging) ok = false, want true")
	}

	tests := []struct {
		name     string
		response string
		want     bool
	}{
		{"clean response", "The results are significant.", true},
		{"perhaps", "Perhaps the results are significant.", false},
		{"maybe", "Maybe it will rain.", false},
		{"possibly", "It will possibly rain.", false},
		{"probably", "It is probably correct.", false},
		{"i think", "I think it is correct.", false},
		{"it seems", "It seems correct.", false},
		{"mighty is not a hedge", "The mighty oak stands.", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pred.Eval(tt.response); got != tt.want {
				t.Errorf("no_hedging.Eval(%q) = %v, want %v", tt.response, got, tt.want)
			}
		})
	}
}

func TestMustCite(t *testing.T) {
	pred, ok := constraints.Lookup("must_cite")
	if !ok {
		t.Fatal("Lookup(must_cite) ok = false, want true")
	}

	tests := []struct {
		name     string
		response string
		want     bool
	}{
		{"bracketed reference", "See the analysis [1].", true},
		{"named reference", "As shown in [Smith 2020].", true},
		{"url", "See https://example.com/report for details.", true},
		{"no citation", "The results are significant.", false},
		{"empty response", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pred.Eval(tt.response); got != tt.want {
				t.Errorf("must_cite.Eval(%q) = %v, want %v", tt.response, got, tt.want)
			}
		})
	}
}

// AS-3: with constraints ["no_hedging","must_cite"] and a response using
// "perhaps", L_constraints returns 0.5 — no_hedging is violated, must_cite is
// satisfied, so 1 of 2 predicates is violated.
func TestLossAS3(t *testing.T) {
	got := constraints.Loss(as3Predicates(t), "Perhaps the results are significant [1].")
	if got != 0.5 {
		t.Errorf("Loss = %v, want 0.5", got)
	}
}

func TestLoss(t *testing.T) {
	preds := as3Predicates(t)

	tests := []struct {
		name     string
		response string
		want     float64
	}{
		{"both satisfied", "The results are significant [1].", 0},
		{"one violated (hedge only)", "Perhaps the results are significant [1].", 0.5},
		{"both violated (hedge, no citation)", "Perhaps the results are significant.", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := constraints.Loss(preds, tt.response); got != tt.want {
				t.Errorf("Loss(%q) = %v, want %v", tt.response, got, tt.want)
			}
		})
	}
}

func TestLossEmptySet(t *testing.T) {
	if got := constraints.Loss(nil, "anything"); got != 0 {
		t.Errorf("Loss(nil) = %v, want 0", got)
	}
	if got := constraints.Loss([]constraints.Predicate{}, "anything"); got != 0 {
		t.Errorf("Loss(empty) = %v, want 0", got)
	}
}

func TestLossNilEvalIsViolated(t *testing.T) {
	preds := []constraints.Predicate{{Name: "broken"}}
	if got := constraints.Loss(preds, "anything"); got != 1 {
		t.Errorf("Loss(pred with nil Eval) = %v, want 1", got)
	}
}

func TestPredicateJSONRoundTrip(t *testing.T) {
	original := as3Predicates(t)

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	if got, want := string(data), `["no_hedging","must_cite"]`; got != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}

	var got []constraints.Predicate
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if len(got) != len(original) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(original))
	}
	for i := range got {
		if got[i].Name != original[i].Name {
			t.Errorf("got[%d].Name = %q, want %q", i, got[i].Name, original[i].Name)
		}
		if got[i].Eval == nil {
			t.Errorf("got[%d].Eval is nil after round-trip", i)
		}
	}
}

func TestPredicateUnmarshalUnknown(t *testing.T) {
	var pred constraints.Predicate
	if err := json.Unmarshal([]byte(`"nope"`), &pred); err == nil {
		t.Error("Unmarshal(unknown name) error = nil, want an error")
	}
}

// FR-11: public types carry json tags for persistence.
func TestPredicateNameHasJSONTag(t *testing.T) {
	field, ok := reflect.TypeOf(constraints.Predicate{}).FieldByName("Name")
	if !ok {
		t.Fatal("Predicate has no Name field")
	}
	if tag := field.Tag.Get("json"); tag == "" {
		t.Error("Predicate.Name has no json tag (FR-11)")
	}
}

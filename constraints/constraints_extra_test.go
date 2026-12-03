// This file extends the constraint component tests to the error branch of
// Predicate.UnmarshalJSON: a payload that is not a JSON string cannot be decoded
// into a predicate name and is reported as an error.
package constraints_test

import (
	"encoding/json"
	"testing"

	"github.com/qi-lore/qi-prompt/constraints"
)

// TestPredicateUnmarshalNonString pins that a non-string JSON value cannot be
// decoded into a Predicate.
func TestPredicateUnmarshalNonString(t *testing.T) {
	for _, doc := range []string{`123`, `true`, `["no_hedging"]`, `{"name":"no_hedging"}`} {
		var pred constraints.Predicate
		if err := json.Unmarshal([]byte(doc), &pred); err == nil {
			t.Errorf("Unmarshal(%s) = nil, want an error", doc)
		}
	}
}

// Package task_test verifies the task component: the Intent enum's canonical
// names and the Task record's JSON round-trip.
package task_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qi-lore/qi-prompt/task"
)

func TestIntentString(t *testing.T) {
	tests := []struct {
		name string
		in   task.Intent
		want string
	}{
		{"extract", task.IntentExtract, "extract"},
		{"classify", task.IntentClassify, "classify"},
		{"generate", task.IntentGenerate, "generate"},
		{"compare", task.IntentCompare, "compare"},
		{"transform", task.IntentTransform, "transform"},
		{"reason", task.IntentReason, "reason"},
		{"plan", task.IntentPlan, "plan"},
		{"evaluate", task.IntentEvaluate, "evaluate"},
		{"unknown sentinel", task.IntentUnknown, "unknown"},
		{"out of range", task.Intent(99), "unknown"},
		{"negative", task.Intent(-1), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.String(); got != tt.want {
				t.Errorf("Intent(%d).String() = %q, want %q", int(tt.in), got, tt.want)
			}
		})
	}
}

func TestIntentUnknownIsZeroValue(t *testing.T) {
	var zero task.Intent
	if zero != task.IntentUnknown {
		t.Errorf("zero Intent = %d, want IntentUnknown (%d)", int(zero), int(task.IntentUnknown))
	}
}

func TestTaskJSONRoundTrip(t *testing.T) {
	original := task.Task{
		Intent: task.IntentCompare,
		Verb:   "compare",
		Object: "two summaries",
		Params: map[string]string{"criterion": "coverage", "lang": "en"},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var got task.Task
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	if !reflect.DeepEqual(got, original) {
		t.Errorf("round-trip = %#v, want %#v", got, original)
	}
}

func TestTaskJSONTags(t *testing.T) {
	data, err := json.Marshal(task.Task{Intent: task.IntentExtract})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}

	for _, key := range []string{"intent", "verb", "object", "params"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("marshalled Task is missing json key %q; got %s", key, data)
		}
	}
}

// Package judge_test verifies the provider-agnostic evaluation boundary
// black-box: that the Judge interface can be implemented by a type outside the
// package, and that the deterministic Stub reports configured scores for every
// call without consulting a model (no live inference).
package judge_test

import (
	"context"
	"maps"
	"testing"

	"github.com/qi-lore/qi-prompt/judge"
	"github.com/qi-lore/qi-prompt/prompt"
)

// mockJudge is a minimal judge.Judge. Its only purpose is to prove the interface
// is implementable by a type outside the judge package.
type mockJudge struct {
	scores map[string]float64
}

// Score implements judge.Judge.
func (m mockJudge) Score(_ context.Context, _ prompt.Prompt, _ string) (map[string]float64, error) {
	return m.scores, nil
}

// Compile-time assurance that the interface is implementable.
var _ judge.Judge = mockJudge{}

// TestJudgeImplementable is the mock-judge acceptance: a type outside the
// package satisfies judge.Judge and its scores flow through unchanged.
func TestJudgeImplementable(t *testing.T) {
	want := map[string]float64{"style": 0.25, "tone": 0.5}
	j := mockJudge{scores: want}

	got, err := j.Score(context.Background(), prompt.Prompt{}, "a response")
	if err != nil {
		t.Fatalf("Score returned error: %v", err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("Score = %v, want %v", got, want)
	}
}

// Compile-time assurance that Stub satisfies the boundary.
var _ judge.Judge = (*judge.Stub)(nil)

// TestStubReturnsScores checks that the stub reports the configured scores.
func TestStubReturnsScores(t *testing.T) {
	s := judge.NewStub(map[string]float64{"style": 0.25, "tone": 0.5})

	got, err := s.Score(context.Background(), prompt.Prompt{}, "ignored")
	if err != nil {
		t.Fatalf("Score returned error: %v", err)
	}
	want := map[string]float64{"style": 0.25, "tone": 0.5}
	if !maps.Equal(got, want) {
		t.Errorf("Score = %v, want %v", got, want)
	}
}

// TestStubIgnoresInput checks that the stub is a pure function of its
// configuration: the prompt and response do not change the scores.
func TestStubIgnoresInput(t *testing.T) {
	s := judge.NewStub(map[string]float64{"quality": 0.75})

	first, err := s.Score(context.Background(), prompt.Prompt{Meta: prompt.Meta{ID: "a"}}, "one")
	if err != nil {
		t.Fatalf("first Score returned error: %v", err)
	}
	second, err := s.Score(context.Background(), prompt.Prompt{Meta: prompt.Meta{ID: "b"}}, "two")
	if err != nil {
		t.Fatalf("second Score returned error: %v", err)
	}
	if !maps.Equal(first, second) {
		t.Errorf("scores differ across inputs: first=%v second=%v", first, second)
	}
}

// TestStubReturnsCopy checks that neither the constructor argument nor a
// returned map aliases the stub's internal state.
func TestStubReturnsCopy(t *testing.T) {
	configured := map[string]float64{"style": 0.25}
	s := judge.NewStub(configured)

	// Mutating the caller's map after construction must not affect the stub.
	configured["style"] = 1.0

	got, err := s.Score(context.Background(), prompt.Prompt{}, "ignored")
	if err != nil {
		t.Fatalf("Score returned error: %v", err)
	}
	if got["style"] != 0.25 {
		t.Errorf("Score[style] = %v, want 0.25 (constructor must copy its input)", got["style"])
	}

	// Mutating the returned map must not affect the stub.
	got["style"] = 1.0

	again, err := s.Score(context.Background(), prompt.Prompt{}, "ignored")
	if err != nil {
		t.Fatalf("second Score returned error: %v", err)
	}
	if again["style"] != 0.25 {
		t.Errorf("Score[style] = %v, want 0.25 (Score must return a copy)", again["style"])
	}
}

// TestStubEmpty checks that a stub configured with no scores reports no scores
// and no error.
func TestStubEmpty(t *testing.T) {
	got, err := judge.NewStub(nil).Score(context.Background(), prompt.Prompt{}, "ignored")
	if err != nil {
		t.Fatalf("Score returned error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Score = %v, want empty", got)
	}
}

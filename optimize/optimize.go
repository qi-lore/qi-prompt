// Package optimize defines the provider-agnostic optimization boundary of a
// prompt: the Optimizer interface a search strategy implements, the Dataset it
// is evaluated against, and the LossSnapshot it reports.
//
// Optimization is the search over typed prompt records that minimizes the
// composite objective L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P) of spec §4.4. The
// boundary is deliberately narrow (FR-10): an Optimizer consumes a candidate
// prompt.Prompt, the loss.Composite to minimize and a Dataset of reference
// samples, and returns the improved prompt plus a LossSnapshot recording the
// objective before and after. The library never hosts or proxies a model call
// (NG1) and imports no provider SDK (FR-12); a concrete strategy lives in a
// sub-package such as optimize/greedy.
//
// Dataset and LossSnapshot are value types with JSON tags, so a training set and
// an optimization record persist and reload without loss (FR-11). Dataset.Loss
// and every loss it composes are pure, deterministic functions of their inputs
// (P7): they never consult the wall clock, randomness or I/O.
package optimize

import (
	"context"
	"fmt"

	"github.com/qi-lore/qi-prompt/loss"
	"github.com/qi-lore/qi-prompt/prompt"
)

// Sample is one evaluation instance of a Dataset: the reference prompt a
// candidate is scored against and the candidate response the
// response-conditioned loss terms consume (spec §4.3, §4.4). A nil Ref is a
// sample with no reference, valid only for a composite loss whose weighted
// terms do not require one.
//
// Sample is a value type; Ref is owned by the caller and must not be mutated
// while a Sample referencing it is shared.
type Sample struct {
	// Ref is the reference prompt this sample scores a candidate against. It may
	// be nil when no weighted measure requires a reference.
	Ref *prompt.Prompt `json:"ref,omitempty"`
	// Response is the candidate response the response-conditioned format and
	// constraint losses are evaluated against.
	Response string `json:"response"`
}

// Dataset is the toy training set an Optimizer evaluates candidate prompts
// against: an ordered list of Samples, each carrying the reference prompt and
// candidate response for one evaluation instance.
//
// Dataset is a value type. Its Samples slice and the references it points to are
// owned by the caller and must not be mutated while the Dataset is shared, so a
// Dataset stays safe for concurrent reads.
type Dataset struct {
	// Samples are the evaluation instances, scored in order.
	Samples []Sample `json:"samples"`
}

// Loss returns the Dataset loss of candidate p: the arithmetic mean of the
// composite loss over every sample, or exactly 0 for an empty dataset (with no
// samples there is nothing to score, so no candidate is distinguishable). It is
// the scalar the optimizer minimizes.
//
// Loss evaluates each sample with l.Eval(ctx, p, sample.Ref, sample.Response) in
// order, so a weighted reference-dependent measure against a nil reference, an
// invalid weight, or any other evaluation error is surfaced as a descriptive
// error rather than a silent zero. It is a pure, deterministic function of its
// inputs (P7).
func (d *Dataset) Loss(ctx context.Context, l loss.Composite, p prompt.Prompt) (float64, error) {
	if len(d.Samples) == 0 {
		return 0, nil
	}

	total := 0.0
	for i, sample := range d.Samples {
		value, err := l.Eval(ctx, p, sample.Ref, sample.Response)
		if err != nil {
			return 0, fmt.Errorf("optimize: evaluate sample %d: %w", i, err)
		}
		total += value
	}
	return total / float64(len(d.Samples)), nil
}

// LossSnapshot records the outcome of one Optimizer.Run: the dataset loss of the
// candidate prompt before and after the search, and how many improvements the
// optimizer accepted to get there. It is the record FR-10 requires an optimizer
// to return alongside the improved prompt.
//
// LossSnapshot is a value type and is safe for concurrent reads.
type LossSnapshot struct {
	// Initial is the dataset loss of the prompt passed to Run, before any
	// optimization.
	Initial float64 `json:"initial"`
	// Final is the dataset loss of the prompt Run returned.
	Final float64 `json:"final"`
	// Steps is the number of improvements the optimizer accepted and applied.
	Steps int `json:"steps"`
}

// Optimizer is the provider-agnostic optimization boundary of a prompt (FR-10,
// spec §5.1). An implementation searches for a prompt.Prompt that lowers the
// composite loss over a Dataset and reports the outcome as a LossSnapshot.
//
// ctx carries cancellation and deadline propagation to a strategy that performs
// long searches; an implementation should check it periodically and return a
// wrapped error when it is done. A correct implementation is deterministic (P7):
// given the same prompt, loss and dataset it returns the same prompt and
// snapshot, consulting neither the wall clock nor randomness. Implementations
// are safe for concurrent use on distinct inputs.
//
// Run returns an error when a candidate cannot be evaluated or the context is
// canceled; on success final is never greater than initial, and — for a dataset
// on which an improvement exists — is strictly lower.
type Optimizer interface {
	// Run returns the optimized prompt and its loss snapshot.
	Run(ctx context.Context, p prompt.Prompt, l loss.Composite, d Dataset) (prompt.Prompt, LossSnapshot, error)
}

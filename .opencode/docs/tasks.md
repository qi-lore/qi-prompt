# Task registry

The single source of truth for task state in this repository. Every task — done
or planned — appears here exactly once. The plan log (`.opencode/docs/plan.md`)
holds design rationale and history only; it does not carry task status or a
backlog.

## Format

- [X] <PREFIX><NNN> - <SHORT_DESCRIPTION>   completed
- [ ] <PREFIX><NNN> - <SHORT_DESCRIPTION>   planned

The prefix names the group/area (see the legend); the number is zero-padded to
three digits. Identifiers are stable: never renumber, never reuse a retired
identifier.

## Legend

| Prefix | Area |
|---|---|
| `T` | General tasks |

## Planned

### General

- [ ] T033 - Wire `judge.Judge` into the composite loss as a response-conditioned term — acceptance: `Judge.Score` folds into `L(P)`; impurity documented; tests with `Stub` and a mock
- [ ] T034 - Normalize measure scales and document the weighting model — acceptance: style/tone/generation normalization documented and/or provided; guidance that weights absorb scale
- [ ] T035 - Explicit optionality in the record (`Audience.Expertise`, `Generation` scalars distinguish unset from 0) — acceptance: JSON round-trip preserves the distinction (FR-11)
- [ ] T036 - Propagate optionality through measure/loss/render; fix zero-as-unset fidelity (novice audience and `Temperature:0` render explicitly) — acceptance: no field silently dropped; deterministic; policy documented; tests
- [ ] T037 - Graded structural distance `L_O` + enforce `MaxTokens` via a `Tokenizer` seam; decide grammar enforcement — acceptance: `StructDist` graded in [0,1]; AS-2 passes; tests
- [ ] T038 - Refine component losses: `L_A` folds Goals/Language/Constraints, `L_Θ` consistent, optional content-aware `Coverage`, task-conditioned `L_C` — acceptance: each documented + tested
- [ ] T039 - Define `optimize.Proposer` (candidate-generation seam) and re-express `greedy` over it — acceptance: dependency-free interface; library ships a deterministic proposer; no behavior change
- [ ] T040 - Full-record deterministic movers for the optimizer (task, context, examples/negative, constraints, style/tone, audience, frame, fallback, generation, output) — acceptance: pure, bounded, deterministic moves; unit tests per move
- [ ] T041 - LLM-driven proposer seam (user-supplied; library ships none) + deterministic text proposer — acceptance: NG1/FR-12 preserved; tests with a mock proposer
- [ ] T042 - Search strategies (greedy + beam/random-restart/evolutionary), budget/convergence/cancellation, enforce hard constraints `H(P)` — acceptance: a candidate violating `H` is rejected; deterministic under a deterministic proposer; tests
- [ ] T043 - Judge-aware optimizer objective + per-component `LossSnapshot` breakdown; Meta immutable; partial snapshot on cancellation — acceptance: optimizer minimizes the Judge-augmented loss; tests
- [ ] T044 - Strengthen AS-5: improve a multi-sample dataset whose optimum requires a text edit — acceptance: `loss(final) < loss(initial)` on a nontrivial dataset
- [ ] T045 - Makefile: fix dead `.PHONY`, add `fuzz`/`bench` targets — acceptance: `make fuzz`/`make bench` run; `make verify` unchanged
- [ ] T046 - Benchmarks for loss/measure/render/optimize + coverage for new code — acceptance: benchmarks wired to `make bench`; new/changed packages >= 96% statements
- [ ] T047 - Repo hygiene: ignore `.ruff_cache/`, remove stray artifacts, finalize `.gitignore` — acceptance: no stray artifacts tracked; `.gitignore` complete
- [ ] T048 - Resolve naming: `context` package collision, `TopK` type decision, `examples` package/spec §5 reconciliation — acceptance: decision implemented across importers/tests/spec
- [ ] T049 - Release v0.2.0 (CHANGELOG, README version, tasks marked done; release flow) — acceptance: policy-compliant release
- [ ] T050 - Define the `signature` package (Field, Signature: typed inputs/outputs, binds `Output.Schema`; the formal I/O contract of a prompt) — acceptance: unit tests + JSON round-trip (FR-11)
- [ ] T051 - Define the `module` package (Module interface: Forward(ctx, inputs) -> (outputs, Trace); a signature-backed built-in module) — acceptance: mock-module test; deterministic (P7)
- [ ] T052 - Define the `program` package (Program as a DAG of modules; CompiledProgram) — acceptance: compose >= 2 modules; deterministic; JSON-tagged (FR-11)
- [ ] T053 - Define the `llm` package (LanguageModel interface + Request/Response; deterministic Stub/Echo; no provider SDK, FR-12) — acceptance: a mock LM satisfies the interface; Stub is deterministic
- [ ] T054 - End-to-end execution example: render -> LanguageModel -> evaluate — acceptance: runnable Example with pinned `// Output:`
- [ ] T055 - Define the `metric` package (Metric interface + Example{Inputs, Expected}; built-in metrics incl. judge-as-metric) — acceptance: table-driven tests; folds `judge.Judge` into the metric layer (depends on T033)
- [ ] T056 - Define the `eval` package (Evaluator + Report: mean, per-example failures, per-component breakdown) — acceptance: aggregate test over a multi-sample set
- [ ] T057 - Per-example trace record and per-component breakdown plumbing through eval/optimize — acceptance: deterministic (P7); JSON round-trip (FR-11)
- [ ] T058 - Define the `registry` package (Store interface + file-backed store; save/load/version/diff of `prompt.Prompt`) — acceptance: round-trip + diff test; no database (NG2)
- [ ] T059 - Token/cost accounting (`trace`): tokens and optional cost, stdlib only — acceptance: deterministic accounting test
- [ ] T060 - Eval gate: a CI-ready regression check over a frozen dataset + metric — acceptance: fails on a regression; documented
- [ ] T061 - `cmd/qiprompt` CLI (render, eval, optimize, diff, registry) — acceptance: `go build ./cmd/...`; each command runs (reconcile AGENTS.md's "no app entrypoint" line)
- [ ] T062 - Few-shot bootstrapping over the `examples` component — acceptance: selects examples and lowers the dataset loss on a toy set

## Completed

### General

- [X] T001 - Implement style.Vector, tone.Vector, Distance (cosine/L2), Normalize — acceptance: AS-1 passes
- [X] T002 - Implement Task, Intent, Context.Fact, Sufficiency — acceptance: Unit tests
- [X] T003 - Implement OutputSpec, JSON-schema validation, struct_dist — acceptance: AS-2 passes
- [X] T013 - Rename style/tone exported Vector types to Style and Tone — acceptance: build/tests/vet/lint green; no stale style.Vector/tone.Vector references
- [X] T014 - Create GitHub Actions CI workflow (Go quality gate: build, test, race, fmt-check, vet, golangci-lint) — acceptance: actionlint clean; make verify green
- [X] T004 - Implement constraints.Predicate and registry (no_hedging, must_cite, ...) — acceptance: AS-3 passes
- [X] T005 - Implement prompt.Prompt root type with JSON tags — acceptance: json.RoundTrip test
- [X] T006 - Implement measure.Measure for every component — acceptance: Table-driven tests
- [X] T007 - Implement loss.Composite and Regularizer — acceptance: AS-1..AS-3 aggregate
- [X] T008 - Implement render.Renderer + OpenAI adapter + RenderReport — acceptance: AS-4 passes
- [X] T015 - Implement `frame` package (Frame, FrameMode, InferenceRule) — acceptance: unit tests + JSON round-trip (FR-11)
- [X] T016 - Implement `audience` package (Audience) — acceptance: unit tests + JSON round-trip (FR-11)
- [X] T017 - Implement `examples` package (Example, AntiExample, Coverage) — acceptance: unit tests
- [X] T018 - Implement `reasoning` package (ReasoningLevel) — acceptance: unit tests + JSON round-trip (FR-11)
- [X] T019 - Implement `fallback` package (FallbackPolicy) — acceptance: unit tests + JSON round-trip (FR-11)
- [X] T020 - Implement `generation` package (GenerationParams) — acceptance: unit tests + JSON round-trip (FR-11)
- [X] T021 - Extend `prompt.Prompt` with the remaining components (Frame, Audience, Constraints, Examples, Negative, Reasoning, Fallback, Generation) — acceptance: FR-01 + JSON round-trip (FR-11)
- [X] T022 - Extend `measure` registry with the new component measures (L_F, L_A, L_E, L_N, L_R, L_B, L_Theta) — acceptance: table-driven tests
- [X] T023 - Extend `loss` Weights and Regularizer to every component (derive |K|, |E| from the prompt) — acceptance: aggregate test
- [X] T024 - Extend `render/openai` to project every prompt section — acceptance: RenderReport.Missing empty
- [X] T026 - Use pointer receivers for every type that has methods, except non-compilable or anti-pattern cases — acceptance: build/test/vet/fmt/lint/race green; only the documented exclusions keep value receivers
- [X] T025 - Implement `render/anthro` Anthropic-style adapter — acceptance: implements render.Renderer
- [X] T009 - Implement judge adapter (interface + stub) — acceptance: Mock judge test
- [X] T010 - Implement optimize/greedy reference optimizer — acceptance: AS-5 passes
- [X] T011 - Write integration example: style/tone regression on toy dataset — acceptance: CI green
- [X] T012 - Document the mathematical formulation as module-level godoc (root doc.go, package qiprompt) — acceptance: go doc github.com/qi-lore/qi-prompt prints the math; build/test/vet/fmt/lint green
- [X] T027 - Rewrite README.md and create other docs
- [X] T028 - Increase test coverage to >= 96%   completed
- [X] T029 - README/docs truth: rewrite samples to compile, add runnable Examples, align claims (optimizer scope, render guarantee, extensibility) — acceptance: samples compile as an `Example`; no reference to non-existent symbols; claims match the code
- [X] T030 - Make `render.RenderReport` reflect the emitted payload (report computed against the final message) — acceptance: a truncating adapter yields non-empty `Missing`; full prompts yield empty `Missing`; payload content unchanged
- [X] T031 - Spec/CHANGELOG/governance alignment (spec §2.1 dated claim, §5 layout, §3.2 TopK; constitution version note if amended) — acceptance: docs reconciled with the code; no code change
- [X] T032 - Add a custom-measure extension point to the composite loss — acceptance: a caller-defined `Measure` can be weighted into `L(P)`; built-in registry drift guard preserved; docs + tests

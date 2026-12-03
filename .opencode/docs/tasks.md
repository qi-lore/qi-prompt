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

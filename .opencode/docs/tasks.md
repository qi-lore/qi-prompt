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

- [ ] T008 - Implement render.Renderer + OpenAI adapter + RenderReport — acceptance: AS-4 passes
- [ ] T009 - Implement judge adapter (interface + stub) — acceptance: Mock judge test
- [ ] T010 - Implement optimize/greedy reference optimizer — acceptance: AS-5 passes
- [ ] T011 - Write integration example: style/tone regression on toy dataset — acceptance: CI green
- [ ] T012 - Document math.md in godoc — acceptance: go doc ./... clean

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

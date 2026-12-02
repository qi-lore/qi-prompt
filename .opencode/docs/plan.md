# Plan

Implementation decisions and plans for this project. Task status lives in
`.opencode/docs/tasks.md`, not here.

## 2026-12-02 — Scaffold qi-prompt from the project drafts

Scaffolded the `qi-prompt` Go library (scope `qi-lore`, Go language version
`1.24.0`, module path `github.com/qi-lore/qi-prompt`) from `constitution-draft.md`
(the constitution source) and `raw.md` (the project spec: typed prompt model,
loss math, package plan). The constitution fuses the draft's project principles
(P1–P8) with the team's mandatory core principles (I–IX), preserving the
`constitution §II` (TDD) and `Principle IX` (PR format) cross-references used by
`qi-iteration-protocol` and `qi-git-policy`.

Actions:

- Created `.qi-project.yaml`, `.gitignore` (Go), `README.md`, `Makefile`, and
  `go.mod` (module `github.com/qi-lore/qi-prompt`, `go 1.24.0`).
- Wrote the constitution to `.opencode/docs/constitution.md`.
- Created the task registry (`.opencode/docs/tasks.md`).
- Created this plan log (`.opencode/docs/plan.md`).

List of tasks: T001, T002, T003, T004, T005, T006, T007, T008, T009, T010, T011, T012.

## 2026-12-02 — Finalize constitution and seed the build plan

- Removed all draft-file references from the constitution and replaced them with
  its short **Project** and **Goal** description; constitution version
  `1.0.0` → `1.0.1` (metadata amendment, Principle VI patch rule).
- Seeded the 12-step ordered build plan (`raw.md` §6) into the task registry as
  `T001`–`T012`.

## 2026-12-02 — T001: style/tone vectors, Distance, Normalize accepted

T001 (Implement `style.Vector`, `tone.Vector`, `Distance` (cosine/L2),
`Normalize`; acceptance AS-1) was implemented and independently verified by the
TeamLead (`go test ./... -count=1` ok; `go vet ./...` clean; `gofmt -l .` empty;
`make verify` exit 0, "0 issues."; AS-1 passes). Accepted decisions:

- A new shared package `github.com/qi-lore/qi-prompt/vector` holds the underlying
  `Vector`; `style` and `tone` define distinct types over it
  (`type Vector vector.Vector`), per `raw.md` §7.
- Euclidean distance is computed over the union of axes, with an absent axis
  contributing `0.0`; cosine likewise operates over the union.
- `Normalize` clamps each axis into the declared `Range` (FR-05), returning a
  fresh map.
- Deferred/open: tone "mixed ranges" (`raw.md` §3.2 — valences in `[-1,1]`,
  others in `[0,1]`) cannot be expressed by the single `Range` field (`raw.md`
  §3.3); revisit when a concrete need appears.

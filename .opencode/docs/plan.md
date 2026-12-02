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

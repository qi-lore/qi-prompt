# AGENTS.md

Provider-agnostic Go **library** that models a prompt as a typed, measurable,
optimizable record (`prompt.Prompt`). There is no app entrypoint or `main` — work
happens in packages.

## Hard constraints

- **Standard library only.** There is no `go.sum` and no external module in the
  runtime path (constitution FR-12). Do **not** add a dependency; if you think one
  is required, stop and ask. (Only `encoding/json`, `math`, `slices`, etc.)
- **TDD is mandatory** (constitution Principle II). Write a failing test first,
  then the minimum code, then refactor. The test suite is the spec.
- **Pointer receivers** on every type that has methods, except enum-like types
  whose `String()` stays a value receiver (`Intent`, `FrameMode`, `ReasoningLevel`,
  `Format`). Match the surrounding file's choice.

## Verification (the gate)

`make verify` runs, in order: **`test` → `fmt-check` → `vet` → `lint`**. Run it
before claiming a change is done. CI additionally runs `go build ./...` and
`make race` (race detector) first.

- Single test: `go test ./measure/... -count=1 -run TestName` (the Makefile passes
  `-count=1` to defeat the test cache).
- Lint is golangci-lint **v2.15.0** with default linters — there is no
  `.golangci.yml`. `make lint` fails outright if the binary is not installed.
- `make fuzz` and `make bench` are listed in `.PHONY` but have **no targets**;
  they fail. Define one or use `go test` directly.

## Layout

- The module root is `package **qiprompt**` (module
  `github.com/qi-lore/qi-prompt`), documented by the doc-only `doc.go` carrying
  the maths — not `package prompt`.
- One component per package: `task`, `context`, `frame`, `audience`, `style`,
  `tone`, `constraints`, `output`, `examples`, `reasoning`, `fallback`,
  `generation`; plus `vector`, `prompt`, `loss`, `measure`, `judge`, `optimize`
  (+ `optimize/greedy`), and `render` (+ `render/openai`, `render/anthro`).
- **`prompt` is the dependency root.** `measure`, `render`, `loss`, `optimize`
  import `prompt`; `prompt` imports none of them. Preserve that direction — it is
  what keeps the graph cycle-free.
- `measure` (and the render section names) live in their own packages, keyed by
  each component's **JSON tag name** (not as methods on the components). That
  shared vocabulary (`"task"`, `"style"`, …) spans the registry, the
  `RenderReport`, and the persisted record.
- The `context` package **shadows the standard library** `context`; importers
  alias it, e.g. `ctxpkg "github.com/qi-lore/qi-prompt/context"`.

## Docs drift

`README.md` code samples are illustrative and do **not** compile against the real
API (e.g. they reference `measure.StyleCosine` / `loss.LengthPenalty`, which do
not exist, and call `Composite.Eval` without its `response` argument). Trust the
package godoc and source, not the samples.

## Workflow

- `.opencode/docs/` is the source of truth: `constitution.md` (rules),
  `tasks.md` (task registry), `plan.md` (decision log), `application.md`,
  `spec.md`.
- Branch **off `dev` and target `dev`**. `main` is production; only the
  `dev → main` integration PR merges into it.
- Conventional Commits **with a full body**; Conventional Branch names; no
  AI-agent prefixes (`ai/`, `cursor/`, `claude/`, …). Open PRs **without labels**.
- Keep changes minimal and scoped; no unrelated edits.

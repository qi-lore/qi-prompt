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

## 2026-12-02 — T002: task and context packages accepted

T002 (Implement `Task`, `Intent`, `Context.Fact`, `Sufficiency`; acceptance: Unit
tests) was implemented and independently verified by the TeamLead
(`go test ./... -count=1` ok; `go vet ./...` clean; `gofmt -l .` empty;
`make verify` exit 0, "0 issues."). Accepted decisions:

- New package `task`: an `Intent` enum with an `IntentUnknown` zero sentinel
  followed by the eight spec intents (Extract, Classify, Generate, Compare,
  Transform, Reason, Plan, Evaluate) and a `String()` bestowing lower-case
  canonical names; `Task{Intent, Verb, Object, Params map[string]string}`.
- New package `context`, named per `raw.md` §5 despite the standard-library
  `context` collision (noted in the package doc; callers alias the import). The
  collision stays harmless until the `Measure(ctx context.Context, …)` interface
  arrives at T006.
- `Fact{Text, Weight, Source, Freshness time.Time}` and `type Context []Fact`.
- `Context.Sufficiency() float64` is a deterministic heuristic clamped to [0,1]:
  `0.5·coverage + 0.3·diversity + 0.2·freshness`, where each term is saturated as
  `x/(x+1)`, coverage is the total non-negative fact weight, diversity is the
  count of distinct sources, and freshness is each fact's recency relative to the
  newest `Freshness` in the set (τ = 30 days). An empty or nil `Context` returns
  exactly 0 and no wall clock is consulted (preserving P7 determinism).
- Accepted deviation: universal append-monotonicity is not guaranteed for an
  append strictly newer than the current newest fact (the freshness reference
  shifts forward); the documented guarantee (non-decreasing for non-newer
  appends) is tested. A wall-clock anchor was rejected to keep evaluation pure.
- Accepted deviation: coverage uses total fact weight rather than the literal
  "length" of `raw.md`'s parenthetical v0.1 heuristic.
- Open/deferred: `Sufficiency` is not yet task-conditioned (`Sufficiency(C|T)`,
  `raw.md` §4.3); revisit when a concrete need appears.

## 2026-12-02 — T003: OutputSpec, JSON-schema validation, StructDist accepted

T003 (Implement `OutputSpec`, JSON-schema validation, `struct_dist`; acceptance
AS-2) was implemented and independently verified by the TeamLead
(`go test ./... -count=1` ok; `go vet ./...` clean; `gofmt -l .` empty;
`make verify` exit 0, "0 issues."; AS-2 passes). Accepted decisions:

- New package `output`: `OutputSpec{Format, Schema, Grammar, MaxTokens}` with
  JSON tags (FR-11), plus `Validate(string) error` and `StructDist(string) float64`.
- `Format` is an enum with a `FormatUnknown` zero sentinel (no constraint) followed
  by `Text`, `JSON`, `Schema`, `Grammar`, with a `String()` bestowing lower-case
  canonical names.
- The spec's illustrative `*jsonschema.Schema` is realized as an in-repo,
  dependency-free `*output.Schema` implementing a documented JSON-Schema subset
  (`type` incl. arrays and `integer`, `enum`, `const`, `properties`, `required`,
  `items`, `additionalProperties`); no external library is added, per the
  dependency-light posture. `ParseSchema` is the constructor; `MarshalJSON`/
  `UnmarshalJSON` persist the document.
- `StructDist` projects the specification and a response onto L_O in [0,1]: `0.0`
  when the response satisfies the specification, `1.0` otherwise. It is the
  numeric contribution the loss composition (T007) will consume as L_format.
- Accepted deviation: `StructDist` is binary (0.0/1.0) for v0.1 rather than the
  graded fraction `(1/m)·Σ1[¬kⱼ(y)]`; the two coincide for the single-constraint
  cases the formats currently express. A graded distance is deferred until needed.
- Accepted deviation: `FormatGrammar` is accepted but not enforced, and
  `MaxTokens` is not enforced (tokenization is NG3); the Go-struct output
  representation (FR-07) is deferred.
- Open/deferred: AS-2 is demonstrated at the package level (`OutputSpec.StructDist`)
  because `prompt.Prompt` (T005) and `loss.Composite` (T007) do not exist yet; when
  T007 lands, `L_format` should delegate to `OutputSpec.StructDist`. The validator
  ignores keywords outside its documented subset, so a schema relying on one
  (e.g. `pattern`, `minimum`, `oneOf`) validates more permissively than a full
  validator.

## 2026-12-02 — Guideline: package file count is not a goal

Recorded after a Coder reflection treated "one .go file per package" as a project
convention. No such convention exists: `raw.md` §5 specifies the package
(directory) layout only, and nothing in the constitution, README, Makefile or
`.qi-project.yaml` mandates a file per package.

Guideline for future work:

- One implementation file per package is fine when the package stays easy to read
  and navigate; prefer it for small packages.
- File count is NOT a goal. Do not consolidate or split files solely to satisfy an
  implicit "one file per package" rule.
- When a single implementation file grows large or mixes distinct concerns, split
  the package across multiple files by concern; when the package is tiny, a single
  file is preferred.
- Cite this guideline instead of inferring a convention from the current state of
  the code.

## 2026-12-02 — Position the library; spec §2.1 gap claim is dated

Captured the practical application, usage and competitive context in
`.opencode/docs/application.md`. Key finding: the problem statement in `raw.md`
§2.1 ("None [of the Go prompt libraries] unifies … optimizer-agnostic search") is
dated as of 2026 — DSPy-Go (`XiaoConstantine/dspy-go`) already implements prompt
optimization in Go (including GEPA), and promptr (`zkrebbekx/promptr`) and BAML
already provide typed prompts / structured output in Go.

Decision: keep the differentiation as the typed prompt record + composite
per-component loss + optimizer-agnostic interface, but do NOT argue it from "no Go
library optimizes prompts". `raw.md` §2.1 and any scope rationale that leans on it
SHOULD be revised the next time the spec is touched. The constitution does not
depend on §2.1 and is unaffected.

## 2026-12-02 — T013: style/tone exported types renamed to Style/Tone accepted

T013 (rename the exported `Vector` types in the `style` and `tone` packages to
`Style` and `Tone`) was implemented and independently verified by the TeamLead
(`go build ./...` ok; `go test ./... -count=1` all green; `go vet ./...` clean;
`gofmt -l .` empty; `make verify` exit 0, "0 issues."; no `style.Vector` /
`tone.Vector` references remain; the shared `vector.Vector` representation is
untouched). Accepted decisions:

- `style.Vector` → `style.Style` and `tone.Vector` → `tone.Tone`
  (`type Style vector.Vector`, `type Tone vector.Vector`); files renamed to
  `style/style.go`, `style/style_test.go`, `tone/tone.go`, `tone/tone_test.go`.
- Rationale: a package named `style` exposing only `Vector` was
  self-contradictory and collided conceptually with the shared `vector.Vector`.
  The distinct-types-over-a-shared-representation design (`raw.md` §7) is
  preserved; only the exported name changed.
- Accepted deviation from `raw.md` (§3.1–3.3, §5, §6, §7 name both types
  `Vector`). `raw.md` is NOT edited; it should be revised the next time the
  spec is touched.
- Breaking change (public API rename), recorded with a `BREAKING CHANGE`
  footer; pre-1.0 this is a minor per constitution VI.

## 2026-12-02 — T014: CI Go quality workflow accepted

T014 (Create the GitHub Actions CI workflow with the standard Go quality gate,
including golangci-lint) was implemented and independently verified by the
TeamLead (`actionlint .github/workflows/ci.yml` exit 0; YAML parses; `make verify`
exit 0, "0 issues."; `git status` shows only the new file). Accepted decisions:

- New file `.github/workflows/ci.yml` — the path the git policy names as the CI
  entry point.
- Triggers: `push` and `pull_request` on `main` and `dev`, plus
  `workflow_dispatch`; top-level `permissions: contents: read`; a `concurrency`
  group keyed on `workflow`+`ref` with `cancel-in-progress: true`.
- The job reuses the Makefile as the single source of truth: `make test`,
  `make race`, `make fmt-check`, `make vet`, plus `go build ./...`, and lints via
  `golangci/golangci-lint-action@v9` (golangci-lint v2.15.0).
- Pinned: `actions/checkout@v7`, `actions/setup-go@v7` (`go-version-file: go.mod`,
  `cache: true`), `golangci/golangci-lint-action@v9`, golangci-lint `v2.15.0`.
- Deliberate scope: the workflow enforces the Go quality gate only. The
  commit-message / branch-target checks the git policy mentions are NOT included
  yet (deferred, pending a decision).
- Branch `chore/ci-go-quality-workflow` is based on `dev` (56ea87c), which does
  not contain the unmerged T013 record; T014 is therefore recorded here after T002.

List of tasks: T014.

## 2026-12-02 — T004: constraints Predicate, registry and L_K accepted

T004 (Implement `constraints.Predicate` and the named-predicate registry
(`no_hedging`, `must_cite`, …); acceptance AS-3) was implemented and
independently verified by the TeamLead (`go test ./... -count=1` green across all
7 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0,
"0 issues."; AS-3 passes). Accepted decisions:

- New package `constraints`: `Predicate{Name string; Eval func(string) bool}`
  (`Eval` true = satisfied, false = violation); a `builtins` registry with
  `no_hedging` and `must_cite`; `Lookup(name) (Predicate, bool)` and
  `FromNames([]string) ([]Predicate, error)` (errors on the first unknown name,
  preserving order).
- `Loss(preds []Predicate, response string) float64` implements
  `L_K = (1/m)·Σ 1[¬k_j(y)]` — the fraction of predicates violated, in [0,1]
  (`raw.md` §4.3). The empty set yields `0.0` (the `m=0` case is undefined in the
  spec: nothing to violate). A nil `Eval` is treated as violated (satisfaction
  cannot be confirmed). Pure and deterministic (P7).
- Persistence (FR-11): a func cannot be JSON-encoded, so a `Predicate` marshals
  to its `Name` (`[]Predicate` → `["no_hedging","must_cite"]`) and unmarshals by
  registry lookup, erroring on an unknown name; the registry is the source of
  truth. Compile-time `json.Marshaler`/`json.Unmarshaler` assertions are present.
- Predicates are deterministic regexps: `no_hedging` flags
  `perhaps|maybe|possibly|probably|might|i think|it seems` at word boundaries;
  `must_cite` requires a bracketed reference (`[...]`) or an `http(s)://` URL.
- AS-3 interpretation: the acceptance response carries a citation
  ("Perhaps the results are significant [1]."), so exactly one of the two
  predicates is violated → `0.5`. A hedge-only response with no citation yields
  `1.0`, covered by a separate test case.
- Deferred/open: the registry is intentionally minimal (only `no_hedging`,
  `must_cite`); no `Names()` enumeration API was added (YAGNI). Revisit when
  `loss.Composite` (T007) consumes `L_K`.

List of tasks: T004.

## 2026-12-02 — T005: prompt.Prompt root type accepted

T005 (Implement the prompt.Prompt root type with JSON tags) was implemented and
independently verified by the TeamLead (`go build ./...` ok;
`go test ./... -count=1` all green; `go vet ./...` clean; `gofmt -l .` empty;
`make verify` exit 0, "0 issues."; a JSON round-trip test proves lossless
persistence). Accepted decisions:

- New package `prompt` defining `Meta{ID, Version string; Tags []string}` and the
  root record `Prompt`, composing the components already present as their own
  packages: `Task task.Task`, `Context context.Context` (import aliased `ctxpkg`
  because the package name collides with the standard library), `Style
  style.Style`, `Tone tone.Tone`, `Output output.OutputSpec` and `Meta Meta` — each
  with the JSON tag from `raw.md` §3.1 (`task`, `context`, `style`, `tone`,
  `output`, `meta`), satisfying FR-11.
- Acceptance is the spec's json round-trip: `TestPromptJSONRoundTrip` marshals a
  fully-populated `Prompt`, unmarshals it and asserts deep equality; a `Meta`
  round-trip test covers the identifier.
- Accepted deviation (scope): `Prompt` composes only the components that exist on
  `dev`; the remaining `raw.md` §3.1 components — `Constraints`, `Frame`,
  `Audience`, `Examples`, `Negative`, `Reasoning`, `Fallback` and `Generation` —
  are deferred. `Constraints` is deferred (T004 landed but is not yet wired into
  `Prompt`); the others have no component package yet.
- Open/plan gap: `raw.md` §6 (the ordered build plan, T001–T012) contains no task
  for Frame, Audience, Examples, Negative, Reasoning, Fallback or Generation, so
  those components have neither a package nor a task; the remaining `Prompt`
  fields cannot be completed until they are scheduled.

List of tasks: T005.

## 2026-12-02 — T006: measure.Measure and per-component registry accepted

T006 (Implement `measure.Measure` for every component; acceptance: table-driven
tests) was implemented and independently verified by the TeamLead
(`go build ./...` ok; `go test ./... -count=1` all green across 9 packages;
`go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues.";
AS-1 style inputs return √0.13 ≈ 0.360555). Accepted decisions:

- New package `measure`: the `Measure` interface exactly per `raw.md` §3.4
  (`Measure(ctx context.Context, p prompt.Prompt, ref *prompt.Prompt) (float64, error)`),
  the five registry-key constants (`NameTask`/`NameContext`/`NameStyle`/
  `NameTone`/`NameOutput`, each equal to the component's JSON tag), an immutable
  registry with `Lookup(name) (Measure, bool)` and `Names() []string` (sorted),
  and the five default implementations.
- The registry lives in `measure`, not on the components: putting `Measure` on a
  component would force that package to import `prompt`, which already imports
  it, creating an import cycle. This realizes the §7 decision ("attached to
  prompt.Prompt via a registry, so components stay pure data") while keeping the
  components pure data (P4) and giving the loss composition one uniform
  `(p, ref)` signature to iterate over.
- Per-component projections: `task` → 0/1 on intent mismatch; `context` →
  `1 - Sufficiency()` (defined without a reference); `style`/`tone` → Euclidean
  (L2) distance; `output` → 0/1 on `OutputSpec` mismatch (`reflect.DeepEqual`).
- Reference-dependent measures return a descriptive error on a nil reference
  (`measure: <name> requires a reference prompt`); `context` ignores the
  reference. Every measure is a pure, deterministic function and never consults
  its `ctx` argument (P7, preserving determinism).
- Accepted deviation: `style`/`tone` use Euclidean (L2), contradicting §3.4's
  illustrative "Cosine" example (an "e.g.") but matching AS-1's mandated
  ≈0.36 L2 value and §4.3/§4.6's L2 usage.
- Accepted deviation: `task` and `output` are the prompt-vs-reference analog of
  the response-conditioned `L_T` (`intent(y)`) and `L_O` (`struct_dist(O, y)`)
  of §4.3, because the §3.4 interface carries no response. Response-conditioned
  wiring is deferred to T007/T008.
- Open/deferred: no `constraints` measure yet — `constraints` is not a field of
  `prompt.Prompt` (T005 deferred it); it is added when the field lands.
- Noted (not a T006 defect): the `qi-lore-go-style` skill requires a `go.doc` per
  module, but no package in the repo has one — a pre-existing, repo-wide gap;
  a dedicated follow-up task is recommended rather than expanding T006.

List of tasks: T006.

## 2026-12-02 — T007: loss.Composite and Regularizer accepted

T007 (Implement `loss.Composite` and `Regularizer`; acceptance: AS-1..AS-3
aggregate) was implemented and independently verified by the TeamLead
(`go test ./... -count=1` all green across 10 packages; `go vet ./...` clean;
`gofmt -l .` empty; `make verify` exit 0, "0 issues."; the AS-1..AS-3 aggregate
`a·√0.13 + b·1.0 + c·0.5 + λ·Ω(P)` matches within 1e-9). Accepted decisions:

- New package `loss` implementing the §4.4 composite objective
  `L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P)`.
- `Weights` holds the non-negative per-component weights (FR-04); the
  task/context/style/tone keys are the `measure` registry constants and `format`
  and `constraints` name the response-conditioned terms the registry does not
  cover. `Weights.Validate()` rejects a negative weight, naming the component
  (`wᵢ ≥ 0`, §4.4).
- `Composite{Weights, Lambda, Regularizer, Constraints []constraints.Predicate}`
  with `Eval(ctx, p, ref, response)`: it sums the weighted component losses —
  task/context/style/tone via `measure.Lookup` (L_S carries AS-1), format via
  `p.Output.StructDist` (L_O, AS-2), constraints via `constraints.Loss` (L_K,
  AS-3) — then adds `λ·Ω(P)`. A zero-weighted term is skipped, so a
  reference-dependent measure is only invoked (and only errors on a nil ref) when
  its term is present. Pure and deterministic (P7).
- Accepted deviation: `Composite` carries its own `Constraints []Predicate`
  because `prompt.Prompt` has no Constraints/Examples fields (deferred by T005).
- `Regularizer{Alpha, Beta, Gamma}` evaluates `Ω(P) = α·tokens(P) + β·|K| + γ·|E|`
  (§4.4); `TokenCount(p)` is a deterministic whitespace-word proxy over the
  prompt's textual content (real BPE is NG3, deferred), and `|K|`/`|E|` come from
  an explicit `Counts` input (default 0) since `prompt.Prompt` carries neither a
  constraint nor an example set.
- Accepted deviation: the response-conditioned L_O/L_K wiring deferred by T003 and
  T006 is realized here; the registry's prompt-vs-reference `output` measure
  remains distinct from the `format` key's `StructDist`.
- Open/deferred: an `output` (prompt-vs-reference) weight and a generalized
  response-conditioned wiring for the remaining components may be added when
  T008–T010 need them.

List of tasks: T007.

## 2026-12-02 — T008: render.Renderer and OpenAI adapter accepted

T008 (Implement `render.Renderer` + OpenAI adapter + `RenderReport`; acceptance:
AS-4) was implemented and independently verified by the TeamLead
(`go build ./...` clean; `go test ./... -count=1` all green across 12 packages;
`go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues.";
`TestRenderAS4` passes). Accepted decisions:

- New package `render`: the provider-agnostic `Renderer` interface (exact §5.1
  signature), `Payload`, `Message`, `RenderReport{Projected, Missing}` and the
  canonical component-name constants (task, context, style, tone, output, meta),
  all JSON-tagged (FR-11).
- New package `render/openai`: an OpenAI-style adapter (constructor `New`,
  functional `WithModel`, `DefaultModel`) with a compile-time
  `var _ render.Renderer` assertion and no provider-SDK or third-party import
  (FR-12). Rendering is deterministic: sections are emitted in canonical order
  and style/tone axes and task params are sorted (P7).
- AS-4 is pinned by `TestRenderAS4`: a fully-populated prompt renders to a
  payload whose `messages[0].content` carries every non-empty section, with an
  empty `RenderReport.Missing`.
- Accepted deviation: AS-4's literal `Prompt.Render(openaiRenderer)` is not
  implemented because a `Render` method on `prompt.Prompt` taking a
  `render.Renderer` would create a `prompt` ← `render` import cycle; the §5.1
  interface is used instead (`openai.New().Render(ctx, p)`) and the scenario is
  demonstrated through the adapter.
- TDD note: the RED was a build failure (the new packages had no non-test
  source), which is the expected failure for a brand-new package.

List of tasks: T008.

## 2026-12-02 — Roadmap: implement the full prompt record (remaining components)

Decision: qi-prompt targets the complete typed record of raw.md §3.1 — Task,
Context, Frame, Audience, Style, Tone, Constraints, Output, Examples, Negative,
Reasoning, Fallback, Generation, Meta — not the implemented subset. The current
packages (vector, task, context, style, tone, output, constraints, prompt,
measure, loss, render, render/openai) cover only Task, Context, Style, Tone,
Constraints, Output and Meta; the draft's remaining components have no package,
are absent from `prompt.Prompt`, and had no task in the original T001–T012 plan
(the open gap recorded under T005). This entry schedules them and their
integration.

Phases (every task: TDD per constitution §II; FR-11 JSON tags; P7 determinism):

- Phase 2 — remaining component packages (independent, parallelizable):
  T015 `frame`, T016 `audience`, T017 `examples` (Example, AntiExample,
  Coverage), T018 `reasoning`, T019 `fallback`, T020 `generation`.
- Phase 3 — integration & wiring (ordered): T021 extends `prompt.Prompt` with the
  remaining fields (FR-01, serialization FR-11); T022 adds the per-component
  measures for the §4.3 losses L_F, L_A, L_E, L_N, L_R, L_B and L_Theta; T023
  extends `loss.Weights` and `Regularizer` to every component and derives |K| and
  |E| from the prompt (retiring the T007 `Counts`/`Composite.Constraints`
  deviations); T024 makes `render/openai` project every section (empty
  `RenderReport.Missing`); T025 adds the `render/anthro` adapter (raw.md §5).
- Phase 4 — interfaces, examples & docs: the existing T009 (judge), T010
  (optimizer, depends on T023), T011 (integration example), T012 (godoc math.md).

Dependencies: T021 depends on T015–T020 and T004; T022 on T021; T023 on T022;
T024 on T021; T025 on T021; T010 on T023; T011 on T010. T009 is independent.

Actions: added T015–T025 to `.opencode/docs/tasks.md` under the new "Remaining
prompt components" and "Integration & wiring" groups; regrouped T009–T012 under
"Interfaces, examples & docs".

List of tasks: T015, T016, T017, T018, T019, T020, T021, T022, T023, T024, T025.

## 2026-12-02 — T015: frame package accepted

T015 (Implement `frame` package — `Frame`, `FrameMode`, `InferenceRule`; acceptance: unit tests + JSON round-trip, FR-11) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 13 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; the JSON round-trip test proves lossless persistence). Accepted decisions:

- New package `frame`: `FrameMode int` enum with a `FrameModeUnknown = 0` sentinel followed by Analytic, Creative, Normative, Empirical, Adversarial and Neutral (raw.md §3.2), plus a `String()` bestowing lower-case canonical names; `InferenceRule{Name, Description}`; and `Frame{Mode FrameMode; Rules []InferenceRule}` with JSON tags `mode`/`rules` (FR-11).
- TDD note: the RED was a build failure (the new package had no non-test source), the expected failure for a brand-new package (same pattern as T008).
- Accepted design gap: raw.md §3.2/§5 names `InferenceRule` without defining its shape; the minimal `{Name, Description}` value type is chosen, consistent with the existing named-value convention. If T022 (`L_F`) needs a richer rule, the type may be revisited.
- Wire format: `FrameMode` persists as its integer, consistent with `task.Intent`/`output.Format`.
- Open/deferred: `Frame` is not yet a field of `prompt.Prompt` (wiring is T021); P8 `Testable()` is not implemented, consistent with the other component packages.

List of tasks: T015.

## 2026-12-03 — T016: audience package accepted

T016 (Implement `audience` package — `Audience`; acceptance: unit tests + JSON round-trip, FR-11) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 14 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; the JSON round-trip test proves lossless persistence). Accepted decisions:

- New package `audience`: `Audience{Expertise float64; Goals []string; Language string; Constraints []string}` (raw.md §3.2) with JSON tags `expertise`/`goals`/`language`/`constraints` (FR-11), so an Audience persists and reloads without loss.
- TDD note: the RED was a build failure (the new package had no non-test source), the expected failure for a brand-new package (same pattern as T008/T015).
- Wire format: `Expertise` persists as a float; `Goals` and `Constraints` as arrays (null when empty), consistent with the other slice fields.
- Open/deferred: `Audience` is not yet a field of `prompt.Prompt` (wiring is T021); P8 `Testable()` is not implemented, consistent with the other component packages.

List of tasks: T016.

## 2026-12-03 — T017: examples package accepted

T017 (Implement the `examples` package — `Example`, `AntiExample`, `Coverage`; acceptance: unit tests) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 15 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; the JSON round-trip tests prove lossless persistence). Accepted decisions:

- New package `examples`: `Example{In, Out string; Tags []string}` (JSON `in`/`out`/`tags`) and `AntiExample{Text, Why string; Tags []string}` (JSON `text`/`why`/`tags`), per raw.md §3.2, so both persist and reload without loss (FR-11).
- `Coverage(candidate, reference []string) float64` returns the fraction of the distinct reference tags present in the candidate set, in [0,1]: `|distinct(ref) ∩ distinct(cand)| / |distinct(ref)|`. It is the v0.1 heuristic behind L_E = 1 − Coverage(E, E*) and L_N = 1 − Coverage(N, N*) (raw.md §4.3). Pure and deterministic (P7).
- Accepted deviation: raw.md's notation `Coverage(E, E*)`/`Coverage(N, N*)` takes the example sets; since `Example` and `AntiExample` are distinct types whose only shared coverage mechanism is `Tags`, the function is defined over the tag slices (candidate, reference). The T022 `L_E`/`L_N` measures will extract tags from the sets.
- Accepted convention: an empty reference yields `Coverage = 1.0` (nothing to cover ⇒ L_E = L_N = 0), mirroring the `constraints.Loss` empty-set convention; an empty candidate against a non-empty reference yields 0.0. Candidate tags beyond the reference are not penalised (a superset scores 1.0); duplicates and order never affect the result.
- TDD note: the RED was a build failure (the new package had no non-test source), the expected failure for a brand-new package (same pattern as T008/T015/T016).
- Open/deferred: v0.1 coverage is tag-only and does not compare `In`/`Out`/`Text` content; content-based coverage is a separate, additive change. `Example`/`AntiExample` are not yet fields of `prompt.Prompt` (wiring is T021); P8 `Testable()` is not implemented, consistent with the other component packages.

List of tasks: T017.

## 2026-12-03 — T018: reasoning package accepted

T018 (Implement the `reasoning` package — `ReasoningLevel`; acceptance: unit tests + JSON round-trip, FR-11) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 16 packages; `go vet ./...` clean; `gofmt -l .` empty; the JSON round-trip test proves lossless persistence). Accepted decisions:

- New package `reasoning`: `ReasoningLevel int` ordinal enum with `ReasoningNone = 0`, `ReasoningBrief = 1`, `ReasoningFull = 2`, `ReasoningTree = 3` (raw.md §3.2, §4.1: R ∈ {0,1,2,3} = None/Brief/Full/Tree), plus a `String()` returning the lower-case canonical names ("none"/"brief"/"full"/"tree") and "unknown" for out-of-range values.
- Accepted deviation: `ReasoningNone` is the zero value, so the enum starts at 0 rather than 1. qi-lore-go-style's "enums should start at 1" rule is a should-rule and yields to the spec's explicit ordinal in §4.1; an unset zero value is intentionally indistinguishable from None, which is a real level. No separate Unknown sentinel is added; out-of-range values still surface as "unknown" via String().
- Wire format: `ReasoningLevel` persists as its integer (no JSON tag of its own), consistent with `task.Intent`, `output.Format` and `frame.FrameMode`; a `prompt.Prompt`-shaped `{"reasoning":3}` round-trips without loss (FR-11).
- TDD note: the RED was a build failure (the new package had no non-test source), the expected failure for a brand-new package (same pattern as T008/T015/T016/T017).
- Open/deferred: `Reasoning` is not yet a field of `prompt.Prompt` (wiring is T021); P8 `Testable()` is not implemented, consistent with the other component packages.

List of tasks: T018.

## 2026-12-03 — T019: fallback package accepted

T019 (Implement the `fallback` package — `FallbackPolicy`; acceptance: unit tests + JSON round-trip, FR-11) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 17 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; the JSON round-trip tests prove lossless persistence). Accepted decisions:

- New package `fallback`: `FallbackPolicy{OnMissing, OnAmbiguous, OnRefuse string}` (raw.md §3.2 line 128) with JSON tags `on_missing`/`on_ambiguous`/`on_refuse` (FR-11), so a FallbackPolicy persists and reloads without loss.
- JSON naming: lower snake_case chosen for the first multi-word fields in the repo; no prior precedent existed (`audience`/`frame` use single-word keys). Pinned in the round-trip test.
- Wire format: the three rule strings persist as-is; empty and populated values both round-trip.
- TDD note: the RED was a build failure (the new package had no non-test source), the expected failure for a brand-new package (same pattern as T008/T015/T016/T017/T018).
- Open/deferred: `Fallback` is not yet a field of `prompt.Prompt` (wiring is T021); the `L_B` measure/loss wiring is T022; P8 `Testable()` is not implemented, consistent with the other component packages.

List of tasks: T019.

## 2026-12-03 — T020: generation package accepted

T020 (Implement the `generation` package — `GenerationParams`; acceptance: unit tests + JSON round-trip, FR-11) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 18 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; the JSON round-trip tests prove lossless persistence). Accepted decisions:

- New package `generation`: `GenerationParams{Temperature, TopP, TopK, FrequencyPenalty, PresencePenalty float64; MaxTokens int; Stop []string}` (raw.md §3.2 line 129) with JSON tags `temperature`/`top_p`/`top_k`/`frequency_penalty`/`presence_penalty`/`max_tokens`/`stop` (FR-11), so a GenerationParams persists and reloads without loss.
- Accepted decision: `TopK` is typed `float64` strictly per the authoritative spec (§3.2), even though an integer would be more natural for a token-count bound; following the spec literally keeps the typed record faithful to raw.md. A later spec revision to `int` would be a breaking type change.
- Wire format: the scalars persist as numbers, MaxTokens as an integer, and Stop as a JSON array; empty and populated values both round-trip (`nil` Stop serialises as `null`).
- TDD note: the RED was a build failure (the new package had no non-test source), the expected failure for a brand-new package (same pattern as T008/T015–T019).
- Open/deferred: `Generation` is not yet a field of `prompt.Prompt` (wiring is T021); the `L_Theta` measure/loss wiring is T022; P8 `Testable()` is not implemented, consistent with the other component packages.

List of tasks: T020.

## 2026-12-03 — Housekeeping: move the project drafts under .opencode/docs

Moved the two source drafts — `constitution-draft.md` (the constitution source)
and `raw.md` (the project spec) — from the repository root into `.opencode/docs/`,
so the docs tree holds the specification next to the constitution, plan and task
registry. The plans, `application.md` and the code comments reference these files
by bare name (`raw.md §3.1`), not by path, so no references needed updating. Pure
relocation: no code, task or behaviour change.

## 2026-12-03 — T021: full typed prompt record accepted

T021 (Extend `prompt.Prompt` with the remaining components — Frame, Audience, Constraints, Examples, Negative, Reasoning, Fallback, Generation; acceptance: FR-01 + JSON round-trip, FR-11) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 18 packages; `go vet ./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; `TestPromptFields` pins the 14 §3.1 fields and tags; `TestPromptJSONRoundTrip` proves lossless persistence). Accepted decisions:

- `prompt.Prompt` now composes all 14 `raw.md` §3.1 components in spec order: Task, Context, Frame, Audience, Style, Tone, Constraints, Output, Examples, Negative, Reasoning, Fallback, Generation, Meta; each field keeps its §3.1 JSON tag (FR-11), completing FR-01.
- Field types use the existing in-repo packages: `frame.Frame`, `audience.Audience`, `[]constraints.Predicate`, `[]examples.Example`, `[]examples.AntiExample`, `reasoning.ReasoningLevel`, `fallback.FallbackPolicy`, `generation.GenerationParams`; `context` stays import-aliased `ctxpkg` (stdlib collision).
- No import cycle: none of the composed component packages imports `prompt` (or `measure`).
- FR-01 is pinned by `TestPromptFields` (reflects over `Prompt`: exactly the 14 §3.1 fields, in order, each with its exact JSON tag); FR-11 by the extended `TestPromptJSONRoundTrip` populated with every component.
- Accepted test technique: `constraints.Predicate` carries an `Eval func(string) bool`; `reflect.DeepEqual` never equates two non-nil funcs and a nil `Eval` is rebuilt to non-nil on unmarshal, so the round-trip test compares the record with predicate funcs normalized to their persisted `Name`, then separately asserts each restored predicate's `Name` matches and its `Eval` is non-nil. The persisted representation (the registry name) round-trips faithfully; the check is not weakened.
- TDD note: the RED was a build failure (the struct literal named the not-yet-existent fields), the expected failure for this additive change.
- Open/deferred: T022 (per-component measures L_F, L_A, L_E, L_N, L_R, L_B, L_Theta) and T023 (loss/Regularizer wiring, deriving |K|/|E| from the prompt) remain; P8 `Testable()` is not implemented, consistent with the other components.

List of tasks: T021.

## 2026-12-03 — T022: measure registry extended to the remaining components accepted

T022 (Extend the `measure` registry with the new component measures — L_F, L_A,
L_E, L_N, L_R, L_B, L_Theta; acceptance: table-driven tests) was implemented and
independently verified by the TeamLead (`gofmt -l .` empty; `go test ./...
-count=1` all green across 18 packages; `go vet ./...` clean; `make verify` exit
0, "0 issues."; only `measure/measure.go` and `measure/measure_test.go`
changed). Accepted decisions:

- Added seven registry keys — `NameFrame="frame"`, `NameAudience="audience"`,
  `NameExamples="examples"`, `NameNegative="negative"`, `NameReasoning="reasoning"`,
  `NameFallback="fallback"`, `NameGeneration="generation"` — each equal to the
  component's `prompt.Prompt` JSON tag, bringing the registry to 12 keys.
- Seven measures per spec §4.3, following the existing `measureFunc`/registry
  pattern (pure, deterministic, ctx-ignoring, descriptive nil-ref error naming
  the component): L_F = 1[F.Mode ≠ F*.Mode]; L_E = 1 − `examples.Coverage` over
  the concatenated example `Tags`; L_N = 1 − `examples.Coverage` over the
  concatenated anti-example `Tags`; L_R = |R − R*| / 3; L_B = 1[B ≠ B*]
  (structural equality of the string-only `FallbackPolicy`).
- Accepted deviation (L_A): §4.3 defines L_A = ‖A − A*‖₂ "on shared axes"; the
  v0.1 Audience has exactly one continuous axis (Expertise ∈ [0,1]), so this
  reduces to |A.Expertise − A*.Expertise|. The categorical Goals, Language and
  Constraints are not folded in and are deferred.
- Accepted deviation (L_Θ): the spec fixes only "e.g. |τ − τ*|"; implemented as
  the equally-weighted mean absolute difference over the six continuous scalars
  (Temperature, TopP, TopK, FrequencyPenalty, PresencePenalty, MaxTokens),
  (Σ|gᵢ − g*ᵢ|)/6; `Stop` is categorical and excluded.
- Open/deferred: the `constraints` component (response-conditioned L_K) has no
  prompt-vs-reference measure; loss wiring for every component (incl. deriving
  |K|/|E| from the prompt) remains T023.

List of tasks: T022.

## 2026-12-03 — T023: loss weights and regularizer extended to every component accepted

T023 (Extend `loss` Weights and Regularizer to every component — derive |K|, |E| from the prompt; acceptance: aggregate test) was implemented and independently verified by the TeamLead (`gofmt -l .` empty; `go build ./...` ok; `go test ./... -count=1` all green across 18 packages; `go vet ./...` clean; `make verify` exit 0, "0 issues."; only `loss/loss.go` and `loss/loss_test.go` changed). Accepted decisions:

- `loss.Weights` now carries one field per measure-registry key — the twelve components (task, context, frame, audience, style, tone, output, examples, negative, reasoning, fallback, generation) plus the two response-conditioned terms `format` (L_O) and `constraints` (L_K) — each tagged with its component's JSON name. `Validate()` resolves every registry name through a single `weightFor` mapping and rejects a negative weight naming the component, so the struct and the registry cannot drift apart.
- `Composite.Eval` now iterates the registry (`measure.Names()` → `measure.Lookup`) instead of a hardcoded four-name list, applying every weighted measure; the two response-conditioned terms remain (`format` → `p.Output.StructDist`, `constraints` → `constraints.Loss`). A zero weight still skips the measure, so a reference-dependent measure is never invoked — and never errors on a nil reference — unless its term is present.
- `Regularizer.Eval(p)` derives its inputs from the prompt itself: `Ω(P) = α·TokenCount(p) + β·len(p.Constraints) + γ·len(p.Examples)`; `TokenCount` is unchanged (still the documented NG3 proxy).
- Retired the T007 deviations: the `loss.Counts` type and the `Composite.Constraints` field are removed, so L_K now evaluates over `p.Constraints`. This is an intentional breaking change to the exported API — pre-1.0, a changed capability is a minor (§VI). The TeamLead confirmed no references remained outside `loss/`.
- The T007 acceptance was the AS-1..AS-3 aggregate; T023's stated acceptance is the aggregate test. `TestCompositeEvalAggregate` now pins a distinct weight on all fourteen components against the hand-computed `Σ wᵢ·Lᵢ + λ·Ω(P)`, and `TestCompositeEvalComponents` pins each weight to its own component.
- TDD note: the RED was the build failure of the new registry-wide test surface (the expected failure for this intentional breaking change), the same pattern as T008/T015/T021/T022.
- Open/deferred: response-conditioned wiring beyond the `format`/`constraints` terms remains deferred (the registry measures are the prompt-versus-reference analogs); the judge and the optimizer remain T009/T010.

List of tasks: T023.

## 2026-12-03 — T024: render projects every prompt section accepted

T024 (Extend `render/openai` to project every prompt section — acceptance: `RenderReport.Missing` empty) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all green across 18 packages; `go test ./... -race -count=1` green; `go vet ./...` clean; `gofmt -l .` empty; `golangci-lint run` "0 issues."). Accepted decisions:

- `render` gains the eight canonical component-name constants that were missing after the prompt record grew to fourteen fields — `NameFrame`, `NameAudience`, `NameConstraints`, `NameExamples`, `NameNegative`, `NameReasoning`, `NameFallback`, `NameGeneration` — each equal to its component's JSON tag and listed in the raw.md §3.1 order; the original six are unchanged.
- `render/openai` adds a section renderer for each of the eight components and wires them into `collectSections` in canonical order, so a fully-populated prompt projects all fourteen sections and `RenderReport.Missing` is empty (FR-09, US-4). Rendering stays deterministic (P7): map-backed axes are sorted and slice fields keep their order.
- Section formats: `Frame: mode=<mode>` plus indented rule bullets; `Audience: expertise=<e> goals=<g> language=<l> constraints=<c>`; `Constraints: <name>, <name>` (by name only, never evaluating `Eval`); `Examples:`/`Negative:` bulleted lists; `Reasoning: <level>`; `Fallback: on_missing=… on_ambiguous=… on_refuse=…`; `Generation:` scalars plus `stop=…`.
- Accepted convention: a zero scalar (`Audience.Expertise`, `ReasoningNone`, a zero `Generation` parameter) is treated as unset and omitted, mirroring `OutputSpec.MaxTokens != 0`.
- TDD note: the RED was the build failure of the new `render.Name*` surface, the expected failure for brand-new surface (as with T008/T015/T021/T022/T023).
- Open/deferred: the `render/anthro` adapter remains T025.

List of tasks: T024.

## 2026-12-03 — T026: pointer-receiver convention across the module

T026 (Use pointer receivers for every type that has methods, except non-compilable or anti-pattern cases) was implemented and independently verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` and `go test ./... -race -count=1` all green across 18 packages; `go vet ./...` clean; `gofmt -l .` empty; `golangci-lint run` "0 issues."). Accepted decisions:

- Every type in the module that has methods uses pointer receivers `(mt *MyType)`, except where a pointer receiver is not compilable or is an anti-pattern. Rationale: make the method-set shape uniform, since a few types already used pointer receivers while most used value receivers.
- Converted to pointer receivers: `vector.Vector`, `style.Style`, `tone.Tone`, `context.Context`, `output.OutputSpec`, `output.Schema`, `loss.Weights`, `loss.Regularizer`, `loss.Composite`. Two implementation notes: `Vector.Distance` dereferences its receiver for the free-function helpers, and `Context` — a named slice — copies the slice header (`facts := *c`) before ranging in `Sufficiency`.
- Deliberately kept as value receivers: the enum `String()` methods (`output.Format`, `frame.FrameMode`, `reasoning.ReasoningLevel`, `task.Intent`) — a pointer receiver would break `fmt.Stringer` for the value type and does not compile where called on conversions; `measure.measureFunc.Measure` — a pointer receiver would break the `map[string]Measure` registry and `var _ Measure = measureFunc(nil)`; and `constraints.Predicate.MarshalJSON` — the idiomatic value-receiver counterpart to its pointer `UnmarshalJSON` on a type persisted by value.
- No behaviour change and no exported API change beyond the receiver type; the one call site that needed an addressable receiver (`context/context_test.go`) was fixed.

List of tasks: T026.

## 2026-12-03 — T025: render/anthro adapter accepted

T025 (Implement the `render/anthro` Anthropic-style adapter — acceptance: implements `render.Renderer`) was implemented on branch `feature/t025-render-anthro-adapter` and independently verified by the TeamLead (`gofmt -l .` empty; `go build ./...` ok; `go vet ./...` clean; `go test ./... -count=1` all 18 packages ok; `go test ./... -race -count=1` all ok; `golangci-lint run` "0 issues."; `make verify` exit 0, "0 issues."). Changed files: `render/sections.go` (new), `render/anthro/anthro.go` (new), `render/anthro/anthro_test.go` (new), `render/openai/openai.go` (slimmed to consume the shared API; its test `render/openai/openai_test.go` was left unmodified). Accepted decisions:

- Shared prompt-section composition was extracted out of `render/openai` into the `render` package: exported `Section{Name, Fragment}` (JSON-tagged `name`/`fragment`), `Sections(prompt.Prompt) []Section`, `Join([]Section) string`, `BuildReport([]Section, string) RenderReport`, and a convenience `Project(prompt.Prompt) (string, RenderReport)`; the 14 per-component builders and helpers moved with it. Both `render/openai` and `render/anthro` now consume it.
- New package `render/anthro`: an Anthropic-style adapter whose `Render` emits the compiled prompt as a single `system` message (`RoleSystem = "system"`), `DefaultModel = "claude-3-5-sonnet-20241022"` (overridable via `WithModel`), with `var _ render.Renderer = (*Renderer)(nil)`; dependency-free (FR-12) and deterministic (P7).
- `render/openai` behaviour is unchanged (its test file is unmodified and still passes); public surface (`DefaultModel`, `RoleUser`, `New`, `WithModel`, `Option`, `Renderer`, `Render`) is unchanged.
- No import cycle: no component package imports `render`; `render` now imports the component packages to compose sections.
- TDD: RED was the build failure of the new `render/anthro` package (no non-test source), the expected failure for a brand-new package (same pattern as T008/T015–T024).
- TeamLead surgical fix during review: added JSON tags (`json:"name"`, `json:"fragment"`) to the exported `render.Section` fields to satisfy FR-11 (every public type's fields are JSON-tagged across the repo); no behaviour change.

List of tasks: T025.

## 2026-12-03 — Spec reformatted and renamed raw.md → spec.md

The project spec draft `.opencode/docs/raw.md` was reformatted and renamed to
`.opencode/docs/spec.md`. The mathematical formulation (§4) is now written in
LaTeX — inline `$…$` and display `$$…$$`, with `\begin{aligned}` for the
component-loss set — replacing the symbol-per-line dump produced from a rendered
source; the remaining sections use proper Markdown (fenced code blocks, tables).
Alongside the rename, references to the design document were cleaned out of the
code: comments are self-contained and test output no longer cites the spec. No
behaviour change — the typed model, requirements and program logic are unchanged.

Actions:

- Renamed `.opencode/docs/raw.md` → `.opencode/docs/spec.md` (content otherwise
  the reformatted draft).
- Updated the live reference to the spec in `application.md` (`raw.md` →
  `spec.md`).
- Renamed `raw.md` → `spec.md` in code comments (`prompt/prompt.go`,
  `prompt/prompt_test.go`).
- Removed document identifiers (§X.Y, FR-xx, AS-x) from test output —
  failure messages and subtest names (`constraints`, `loss`, `measure`,
  `prompt`) — so no test message or subtest name references the spec.
- Earlier entries in this log that cite `raw.md` are left as historical records
  of the name then in use; they denote the same file, now `spec.md`.

List of tasks: (none).

## 2026-12-03 — T009: judge adapter (interface + stub) accepted

T009 (Implement judge adapter (interface + stub); acceptance: Mock judge test) was
implemented on branch `feature/t009-judge-adapter` and independently verified by
the TeamLead (`gofmt -l .` empty; `go build ./...` ok; `go vet ./...` clean;
`go test ./... -count=1` all 20 packages ok; `go test ./... -race -count=1` ok;
`golangci-lint run` "0 issues."; `make verify` exit 0, "0 issues."). Changed
files: `judge/judge.go` (new), `judge/judge_test.go` (new). Accepted decisions:

- New package `judge`: the provider-agnostic `Judge` interface with the exact
  spec §5.1 signature `Score(ctx context.Context, p prompt.Prompt, response
  string) (map[string]float64, error)`, and a deterministic, dependency-free
  `Stub` (`NewStub(scores map[string]float64) *Stub`) that reports the same
  configured scores for every call, ignoring `p`, `response` and `ctx`
  (NG1/FR-12). Compile-time `var _ Judge = (*Stub)(nil)`; pointer receiver per
  T026.
- `NewStub` and `Score` both copy their map (`maps.Clone`), so neither the
  constructor argument nor a returned map aliases the stub's state; a nil config
  yields a stub that reports no scores. The Stub is immutable after construction
  and safe for concurrent use.
- The package doc records that a Judge may be impure (P7: evaluation is pure
  modulo the judge) while the Stub is pure; the library hosts no model call (NG1)
  and imports no provider SDK (FR-12).
- Acceptance ("Mock judge test") is `TestJudgeImplementable`: a `mockJudge`
  defined outside the package satisfies `judge.Judge` and its scores flow
  through unchanged.
- TDD: RED was the build failure of the new `judge` package (no non-test
  source), the expected failure for a brand-new package (same pattern as
  T008/T015–T025).
- Open/deferred: only `Judge` + `Stub` (YAGNI); no live LLM adapter (needs
  network/SDK, out of scope per NG1/FR-12) and no response-varying `Func` judge —
  if T011 needs response-varying scores it may add one.

List of tasks: T009.

## 2026-12-03 — T010: optimize/greedy reference optimizer accepted

T010 (Implement the `optimize/greedy` reference optimizer — acceptance: AS-5
passes) was implemented on branch `feature/t010-greedy-optimizer` and
independently verified by the TeamLead (`gofmt -l .` empty; `go build ./...` ok;
`go vet ./...` clean; `go test ./... -count=1` all 22 packages ok; `go test ./...
-race -count=1` all ok; `golangci-lint run` "0 issues."; `make verify` exit 0,
"0 issues."). Changed files: `optimize/optimize.go`, `optimize/optimize_test.go`,
`optimize/greedy/greedy.go`, `optimize/greedy/greedy_test.go` (all new; no
existing file touched). Accepted decisions:

- New package `optimize` defines the boundary verbatim from spec §5.1:
  `Optimizer.Run(ctx, prompt.Prompt, loss.Composite, Dataset) (prompt.Prompt,
  LossSnapshot, error)`, plus the two spec-referenced-but-undefined types:
  `Sample{Ref *prompt.Prompt; Response string}`, `Dataset{Samples []Sample}`, and
  `LossSnapshot{Initial, Final float64; Steps int}`. `Dataset.Loss` is the
  arithmetic mean of `l.Eval` over the samples (0 for an empty set), wrapping a
  per-sample error so an invalid weight or a nil reference fails fast.
- New package `optimize/greedy`: a deterministic greedy hill-climb. `New(opts...)`
  with functional options (`WithStep` default 0.1, `WithMaxSteps` default 100)
  that return errors for invalid arguments; pointer receiver; compile-time
  `var _ optimize.Optimizer = (*Optimizer)(nil)`. Each step proposes ±step on
  every coordinate — style axes (clamped [0,1]), tone axes (clamped [-1,1]),
  audience expertise (clamped [0,1]), reasoning level (±1) — evaluates all,
  adopts the single best strictly-improving move, and stops when none improves or
  the budget is hit. It clones shared maps so the caller's prompt is never
  mutated, never touches `Meta` (spec §7), and checks `ctx.Err()` each step.
- AS-5 is pinned by `TestRunImprovesLoss`: on a toy dataset (a reference prompt
  the candidate starts away from on style and tone, weighted Style=1, Tone=1) the
  returned snapshot has `Final < Initial`, and the snapshot final equals the
  recomputed loss of the returned prompt.
- Accepted deviation: the optimizer searches only the numeric coordinates (style,
  tone, audience expertise, reasoning level); generation parameters are not
  varied in v0.1 (no spec-defined ranges). T011's toy example is style/tone
  regression, which this covers.
- Design choice (spec under-specifies): the shapes of `Dataset` and
  `LossSnapshot` are the implementation's; both are JSON-tagged value types
  (FR-11).
- TDD: RED was the build failure of the new `optimize`/`optimize/greedy` packages
  (no non-test source), the expected failure for brand-new packages (same pattern
  as T008/T015–T025).
- Open/deferred: T011 (integration example) and T012 (godoc math.md) remain.

List of tasks: T010.

## 2026-12-03 — T011: integration example (style/tone regression) accepted

T011 (Write integration example: style/tone regression on toy dataset;
acceptance: CI green) was implemented on branch
`feature/t011-style-tone-regression-example` and independently verified by the
TeamLead (`gofmt -l .` empty; `go build ./...` ok; `go test ./... -count=1` all
22 packages ok; `go test ./... -race -count=1` all ok; `go vet ./...` clean;
`golangci-lint run` "0 issues."; `make verify` exit 0, "0 issues."; the runnable
example passes). Changed files: `optimize/greedy/example_test.go` (new; no
existing file touched). Accepted decisions:

- New runnable godoc example `ExampleOptimizer_Run` (package `greedy_test`) on a
  toy dataset: a reference prompt carrying style axes (unit range) and a tone
  axis (signed range), a seed prompt offset from it, run through
  `greedy.New().Run(ctx, seed, loss.Composite{Weights: loss.Weights{Style: 1,
  Tone: 1}}, dataset)`. It prints `initial=1.11 final=0.00` — a strict style/tone
  regression (`final < initial`), verified by the example's `// Output:` comment.
- Uniquely-named `exampleStyleOf`/`exampleToneOf` helpers avoid redeclaring the
  existing `styleOf`/`toneOf` helpers in `greedy_test.go` (same test package).
- Placement rationale: a runnable example beside the API it demonstrates; a
  module-root test-only package was rejected because it would leave the root
  with no buildable package and break `go doc ./...` clean (T012's acceptance).
- TDD: RED was the example's `// Output:` mismatch (the example ran, producing
  `initial=1.11 final=0.00`, against a deliberately wrong comment), then GREEN
  after correcting the comment to the observed output.
- Deterministic (P7): only `context.Background()` and pure in-memory loss, so the
  example output is stable.

List of tasks: T011.

## 2026-12-03 — T012: module-level godoc mathematics accepted

T012 (document the mathematical formulation in godoc — original registry
wording "Document `math.md` in godoc", where `spec.md` §4 is the section
titled "math.md — The mathematical formulation") was implemented on branch
`chore/docs-module-godoc-math` and independently verified by the TeamLead
(`gofmt -l .` empty; `go build ./...` ok; `go vet ./...` clean; `go test
./... -count=1` exit 0, all 22 packages ok; `golangci-lint run` "0 issues.";
`go doc github.com/qi-lore/qi-prompt` prints the module summary and the §4
math; `git status --short` shows only the new `doc.go`). Changed files:
`doc.go` (new; no existing file touched). Accepted decisions:

- New module-root `doc.go`, `package qiprompt`, comment-only (no
  declarations), carrying the module-level godoc: a brief summary of the
  library (typed, measurable, optimizable prompt record; provider-agnostic
  Renderer/Optimizer/Judge; Measure projections) followed by the full §4
  mathematics — the record P, the ideal-record shape table, the component
  losses L_T…L_Θ, the composite loss L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P), the
  optimization problem P* = arg min L(P) s.t. H(P) = ⊤, and the style/tone
  vector distance.
- Math is plain Unicode (Σ, ᵢ, ·, λ, Ω, ‖·‖, 𝒦, ℰ, 𝒩), matching the existing
  `loss` package doc style; no LaTeX. The doc is self-contained and describes
  the math as the library's own contract (no `spec §x.y` citations as source
  of truth, per the go-style skill); the Ω numeric example mirrors `loss`.
- Revised acceptance: the registry's literal "`go doc ./...` clean" is not a
  runnable command (`go doc` rejects the `...` pattern: "does not specify a
  single package"). The TeamLead confirmed the intended criterion as: the
  module root exposes documentation and `go doc github.com/qi-lore/qi-prompt`
  prints the math, with every existing package's `go doc <pkg>` still
  non-empty (all 22 packages already carry package comments). The user chose
  the root `doc.go` as the home for the module-level documentation (a
  module-root package now exists; the earlier T011 avoidance of a root
  package is superseded by this decision).
- The `qi-lore-go-style` "module-level comment / go.doc" requirement is
  satisfied by this root package comment; a separate non-Go `go.doc` artifact
  was not created (out of scope).
- TDD note: documentation-only change with no behaviour to test; the
  failing-first check was that `go doc github.com/qi-lore/qi-prompt`
  previously failed ("no required module provides package"), then prints the
  math after the change.

List of tasks: T012.

## 2026-12-03 — T027: README rewrite and supporting docs accepted

T027 (Rewrite `README.md` and create the project's other documentation) was
implemented on branch `chore/docs-rewrite-readme` and independently verified by
the TeamLead (`make verify` exit 0, all 22 packages ok, `go vet` clean,
`golangci-lint` "0 issues."). The README was rewritten by the user; the TeamLead
formatted its mathematics as LaTeX (display `$$…$$` and inline `$…$`, matching
`spec.md` §4) and rebuilt the `## TOC` with working chapter anchors. The
community-health files were mirrored from the `qi-lore/qi-json2` reference.

Actions:

- Rebuilt `README.md`: repaired a flattened math paste into display equations
  and a Markdown table, formatted every formula as LaTeX, and wrote a `## TOC`
  linking every `##` section.
- Added `CHANGELOG.md` (Keep a Changelog + SemVer; `[Unreleased]` and `[0.1.0]`).
- Added `CONTRIBUTING.md` (toolchain, real Make targets, mandatory TDD,
  Conventional Branch `dev`->`dev`, Conventional Commits, PR rules).
- Added `CODE_OF_CONDUCT.md` (Contributor Covenant v2.1, verbatim from the
  reference).
- Added `.github/pull_request_template.md` and YAML issue forms
  (`.github/ISSUE_TEMPLATE/bug_report.yml`, `feature_request.yml`) with
  `config.yml` (`blank_issues_enabled: false`).
- Deliberately omitted the reference's benchmark gate and commit-message CI
  claim, which do not exist in this project.

List of tasks: T027.

## 2026-12-03 — T028: test coverage raised to 99.4% accepted

T028 (Increase test coverage to >= 96%) was implemented on branch
`test/coverage` and independently verified by the TeamLead (`go tool cover
-func … | tail -1` total `99.4%`, up from `69.4%`; `render` 0% -> 100%;
`make verify` exit 0, "0 issues."; `make race` exit 0). Accepted decisions:

- Test-only change: no production source modified (`git diff --name-only`
  empty; only `*_test.go` files added).
- New white-box `render/sections_test.go` (package `render`) covers the shared
  section composition — `Sections`, `Join`, `BuildReport`, `Project`,
  `formatParams`, `formatFloat` and every per-component builder — pinning the
  exact fragment text, canonical component order, sorted axis/parameter order
  and empty-component omission (P7). The package goes from 0% to 100%.
- Remaining gaps closed with table-driven tests in `output`, `constraints`,
  `loss` and `optimize/greedy`.
- Four statements are left uncovered by design: defensive branches unreachable
  through the public API (`loss.Weights.Validate`/`Composite.Eval` via a
  `weightFor` miss; `optimize/greedy` post-`bestProposal` loss error on a fixed
  dataset).
- TDD note: this is a coverage-raising, test-only change with no behaviour to
  test; the RED was the coverage deficit (69.4% < 96% target) and the GREEN was
  the post-change total (99.4%). T028 was recorded completed in
  `.opencode/docs/tasks.md`.

List of tasks: T028.

## 2026-12-03 — Release v0.1.1

Released `v0.1.1` (patch; pre-1.0). `dev` carried only the T028 test-coverage
raise (69.4% → 99.4%, test-only) plus its task/plan records, so the change is a
backward-compatible patch per SemVer.

Actions:

- Promoted the `CHANGELOG.md` `[Unreleased]` entry to `[0.1.1] - 2026-12-03` and
  reopened an empty `[Unreleased]` section above it, with compare links.
- Updated the `README.md` version block to `v0.1.1` and refreshed the stale
  coverage badge (69.4% → 99.4%).
- Prepared on `dev` (never a feature branch); opened the `dev` → `main` PR for
  the user to merge; tagged the merge commit `v0.1.1` on `main` after the merge.

Release version: `v0.1.1`.

## 2026-12-05 — Complete-the-library plan: fix every review finding and rebuild the optimizer (target v0.2.0)

A full architecture / implementation / efficiency / usefulness review of `v0.1.1`
found the library well-layered, deterministic, exhaustively documented and
tested (99.4% coverage, race-clean, stdlib-only) — but with a gap between
several headline claims and the mechanisms that actually implement them, and
with an optimizer that searches only four numeric coordinates. This entry
records the decision to **close that gap completely** and to **replace the toy
optimizer with a real, record-wide search**, and schedules the work as
`T029`–`T049`.

Findings to fix (from the review):

- **A — README samples do not compile (High).** `measure.StyleCosine`,
  `measure.ToneCosine`, `measure.FormatValid`, `measure.ConstraintViolations`,
  `loss.LengthPenalty`, `optimize.Greedy{}` and `measure.Key` do not exist, and
  `Composite.Eval` is shown without its required `response` argument.
- **B — `RenderReport.Missing` is tautological (High).** `render.Project`
  computes the report from the very content it just built
  (`BuildReport(sections, Join(sections))`), so `Missing` is always empty; a
  truncating adapter still reports success. The "no section silently dropped"
  guarantee (US-4) is not enforced end to end.
- **C — no extension point for custom measures (High).** The `measure` registry
  is private and has no `Register`; `loss.Composite` is a concrete struct over
  exactly the 14 built-in terms, so US-5/G4 ("plug in custom components") is
  unmet.
- **D — `Judge` is orphaned (Medium).** `judge` is imported only by its own
  test; `Composite.Eval` consumes a raw `response string`, never judge scores,
  yet the package doc claims the signal is folded into the measures.
- **E — zero-is-unset ambiguity, applied inconsistently (Medium).**
  `Audience{Expertise: 0}` (a novice) renders to nothing while a style axis
  explicitly set to `0.0` is rendered; `Temperature: 0` (greedy) and
  `MaxTokens: 0` are indistinguishable from "unset" — a semantic correctness
  bug.
- **F — the optimizer is a toy (Medium).** `greedy` moves only four numeric
  coordinates and cannot edit any text, so it does not optimize prompts in any
  practical sense.
- **G — incommensurable measure scales (Medium).** "Commensurable projection"
  (P3/§4.7) holds only after weights are chosen; raw measures live on
  different, unnormalized scales.
- **H — Makefile `.PHONY` targets with no recipes (Low).** `generate`/`fuzz`/
  `bench` are declared but undefined; there are no benchmarks.
- **I — working-tree hygiene (Low).** `.ruff_cache/`, `.pnpm-debug.log`,
  `cover.out` sit in a pure-Go repo.
- **J — naming warts (Low).** The `context` package shadows the stdlib;
  `examples` holds component types while spec §5 reserved `examples/` for
  runnable examples; `TopK float64` for a token bound.
- **K — `Weights.Validate`/`measure.Names` allocated per `Eval` (Very low).**
  Measured 2–6 allocs/op — negligible, but repeated in the optimizer loop and
  untracked by any benchmark.
- **L — `L_O` binary; `FormatGrammar`/`MaxTokens` unenforced (Low, documented).**
- **M — `L_A`/`L_Θ`/`L_E`/`L_N`/`L_C` heuristics (Low, documented).**

Decision — the optimizer is redesigned, not patched. It becomes a record-wide
search over pluggable **proposers** and **strategies**:

- A dependency-free `optimize.Proposer` seam generates candidate prompts from
  `(Prompt, Dataset, Loss)`; the library ships deterministic proposers and never
  calls a model (NG1/FR-12 preserved). An **LLM-driven proposer is
  user-supplied**, so text edits become possible without the library importing a
  provider SDK.
- The library ships deterministic **movers over every mutable component** — task
  verb/object/params, context facts (add / reweight / drop), examples and
  negative examples (add / drop), constraints (add / remove registered
  predicates), style/tone axes, audience, frame, fallback, generation, output
  presence — not just the four scalars.
- Search strategies: the existing greedy hill-climb plus a stronger strategy
  (beam / random-restart / evolutionary), with a step budget, convergence,
  cancellation, and enforcement of the spec §4.5 **hard constraints `H(P)`** — a
  candidate violating `H` is rejected.
- The objective is **Judge-aware** (T033): when a `Judge` is configured its
  scores fold into the composite, so LLM-as-judge actually drives optimization.
  `LossSnapshot` gains a per-component breakdown. `Meta` stays immutable.
- Acceptance AS-5 is **strengthened** (T044): the optimizer must improve a prompt
  on a multi-sample dataset whose optimum requires a **text** edit.

Milestones, in execution order (dependencies in parentheses):

- Phase 1 — Truth & contracts: T029 (README truth), T030 (render report),
  T031 (spec/CHANGELOG/governance).
- Phase 2 — Extensibility & objective: T032 (custom measures) → T033 (Judge
  term; depends on T032) → T034 (normalization).
- Phase 3 — Representable semantics: T035 (optionality) → T036 (propagate;
  depends on T035).
- Phase 4 — Loss fidelity: T037 (graded L_O, MaxTokens/grammar), T038 (refine
  L_A/L_Θ/L_E/L_N/L_C); both after T036 to avoid churn.
- Phase 5 — Optimizer: T039 (Proposer) → T040 (full-record movers; depends on
  T039) → T041 (LLM seam; depends on T040) → T042 (strategies + `H(P)`; depends
  on T039) → T043 (Judge-aware + snapshot; depends on T033, T042) → T044
  (strengthened AS-5; depends on T040, T042).
- Phase 6 — Tooling / hygiene / release: T045 (Makefile), T046 (bench/coverage;
  depends on T042, T043), T047 (hygiene), T048 (naming), T049 (release; depends
  on all).

Each task runs on its own branch off `dev` — Conventional Branch, no AI prefix,
e.g. `docs/t029-readme-truth`, `fix/t030-render-report`,
`feature/t039-proposer` — and targets `dev`.

List of tasks: T029, T030, T031, T032, T033, T034, T035, T036, T037, T038, T039, T040, T041, T042, T043, T044, T045, T046, T047, T048, T049.

## 2026-12-05 — T029: README truth accepted

T029 (README/docs truth: rewrite samples to compile, add runnable Examples, align
claims — optimizer scope, render guarantee, extensibility; acceptance: samples
compile as an `Example`, no reference to non-existent symbols, claims match the
code) was implemented on branch `docs/t029-readme-truth` and independently
verified by the TeamLead (`go build ./...` ok; `go test ./... -count=1` all 23
packages green, the Examples execute and their `// Output:` is enforced; `go vet
./...` clean; `gofmt -l .` empty; `make verify` exit 0, "0 issues."; lint clean).
Changed files: `example_test.go` (new, module root, `package qiprompt_test`) and
`README.md` (rewritten). Accepted decisions:

- The work was **split**: the Coder authored the runnable Go Examples; the Keeper
  rewrote the README (docs are Keeper-owned).
- New `example_test.go` carries two runnable, output-pinned Examples: `Example()`
  (build a `prompt.Prompt` → `loss.Composite.Eval(ctx, p, ref, response)` →
  `openai.New().Render(ctx, p)`) and `Example_schemaScoring`
  (a response-conditioned format loss via `output.ParseSchema` +
  `output.FormatSchema`). Because they are Examples with `// Output:` blocks,
  `go test` enforces their output.
- **Phantom symbols removed** from `README.md`: `style.Vector`→`style.Style`,
  `tone.Vector`→`tone.Tone`, `style.Unit01`→`vector.Unit01`,
  `output.Spec`→`output.OutputSpec`, `output.JSONSchema`→`output.FormatSchema`,
  `generation.Params`→`generation.GenerationParams`,
  `Vector.Distance`→`(*style.Style).Distance`; the
  `map[measure.Key]float64` / `measure.StyleCosine` / `loss.LengthPenalty` score
  sample rewritten to `loss.Composite{Weights: loss.Weights{…}, Lambda,
  Regularizer}` + `.Eval(ctx, p, ref, response)`; the `optimize.Greedy{}.Run`
  sample rewritten to `greedy.New()` → `opt.Run(ctx, p, composite, dataset)`.
- **Claims aligned to the code as it is today:** (a) optimizer scope — the library
  ships one strategy (the deterministic greedy hill-climb in `optimize/greedy`
  moving numeric coordinates); the `Optimizer` interface is user-implementable,
  and the README no longer implies shipped Bayesian/LLM optimizers; (b) render —
  the README no longer claims an end-to-end "no section silently dropped"
  guarantee (the current `render.Project` computes `Missing` from the content it
  just built, so `Missing` is always empty — that is **T030**'s fix) and instead
  states truthfully that a `Renderer` returns a `RenderReport{Projected, Missing}`
  describing what the projection included; (c) no custom-measure/component
  extension claim (the registry is private — **T032**).
- Illustrative doc placeholders retained (e.g. `loadReferencePrompt() // a
  *prompt.Prompt`, `leaseDateSchema`); these are user-context, not library
  symbols.
- No version/badge/CHANGELOG change (release is T049).

List of tasks: T029.

## 2026-12-05 — T030: render report reflects the emitted payload accepted

T030 (Make `render.RenderReport` reflect the emitted payload; acceptance: a
truncating adapter yields non-empty `Missing`; full prompts yield empty `Missing`;
payload content unchanged) was implemented on branch
`fix/t030-render-report-emitted-payload` and independently verified by the
TeamLead (`make verify` exit 0, "0 issues."; `go build ./...` ok; `make race`
exit 0, all packages ok). Outcome: accepted.

- What changed: `render.Project` — which computed the report from the content it
  had just built (`BuildReport(sections, Join(sections))`), making `Missing`
  tautologically empty — was replaced by `render.Report(p, content)`, which
  reports against the content a renderer actually emits. `render/openai` and
  `render/anthro` now compose the payload first, then report against
  `payload.Messages[0].Content`. Emitted content is unchanged
  (`render.Join(render.Sections(p))`).
- Acceptance evidence: a truncating renderer now yields a non-empty `Missing`;
  a full prompt yields an empty `Missing`; payload content is byte-identical.
  `make verify`, `go build ./...` and `make race` are all green.
- BREAKING CHANGE (constitution VI, pre-1.0 minor): `render.Project` removed,
  replaced by `render.Report`; unused outside the render package/adapters.
- Commit: `fca3416` on branch `fix/t030-render-report-emitted-payload`.

List of tasks: T030.

## 2026-12-05 — T031: spec, changelog and governance aligned with the code accepted

T031 (Spec/CHANGELOG/governance alignment — spec §2.1 dated claim, §5 layout,
§3.2 TopK; constitution version note if amended; acceptance: docs reconciled with
the code, no code change) was implemented on branch
`docs/t031-spec-changelog-alignment` and independently verified by the TeamLead
(`git diff --name-only` shows only `.md` files, no `.go`; `go build ./...` ok;
`make verify` exit 0, "0 issues."). Outcome: accepted. Documentation-only change;
no production source touched.

- §2.1 rewritten: the dated "None unifies …" gap claim (and its
  string-oriented-only library list) replaced by the framing already recorded in
  `application.md` — typed prompting/optimization already exist in Go (`dspy-go`,
  `promptr`, `baml`), and the differentiation is the **typed record + composite
  per-component loss + optimizer-agnostic interface**, argued from that design
  rather than from "no Go library optimizes prompts".
- §3.1: `Style Vector` / `Tone Vector` → `style.Style` / `tone.Tone` (the T013
  rename).
- §3.2: Constraints row → `Predicate{Name string; Eval func(string) bool}`;
  Output row → `*output.Schema` (in-repo, dependency-free); Style/Tone rows named
  `Style` / `Tone`. `TopK` confirmed already aligned (`float64` in both the spec
  and `generation.GenerationParams`) — left unchanged.
- §3.3: `Distance`/`Normalize` receivers corrected to pointers (`*Vector`),
  matching the T026 pointer-receiver convention.
- §3.2 rendering defect repaired: the lost `[0,1]` intervals that rendered as
  empty backticks (Context `Sufficiency`, Style normalization, Tone "others")
  restored.
- §3.4: the illustrative `style.Measure … Cosine` sentence reconciled to the real
  `measure` registry and Euclidean metric
  (`Style.Distance(ref.Style, vector.Euclidean)`).
- §5: root `promptkit/` → the real module (`github.com/qi-lore/qi-prompt`,
  package `qiprompt`); added `vector/`; removed the duplicate `examples/` entry;
  corrected the `loss`/`render`/`judge`/`optimize` blurbs; and noted that runnable
  examples live beside the API (root `example_test.go`,
  `optimize/greedy/example_test.go`), not in an `examples/` directory.
- `CHANGELOG.md`: filled the empty `[Unreleased]` section — a `### Changed` entry
  recording T030's **BREAKING CHANGE** (`render.Project` → `render.Report`;
  `RenderReport` now reflects the emitted payload) and T031's docs alignment.
  Released sections untouched; T029 not re-listed (already in v0.1.2).
- Governance: `.opencode/docs/constitution.md` **unchanged, no amendment** — it
  does not depend on spec §2.1 (recorded in `plan.md` and `application.md`) and
  none of P1–P8/I–IX reference it; version stays `1.0.1`.
- Verification: `git diff --name-only` → `.opencode/docs/spec.md`, `CHANGELOG.md`
  only (no `.go`); `go list ./...` (23 packages) matches the §5 tree;
  `go build ./...` ok; `make verify` exit 0, "0 issues.".
- TDD note: documentation-only change with no behaviour to test; the
  "failing-first" check was the drift itself (stale symbols/claims that did not
  match the code), now reconciled.
- Out of scope / left as-is: nothing material — `application.md`, `plan.md` and
  `tasks.md` are records, not reconciled here.

List of tasks: T031.

## 2026-12-05 — T032: custom-measure extension point accepted

T032 (Add a custom-measure extension point to the composite loss — acceptance: a
caller-defined `Measure` can be weighted into `L(P)`; built-in registry drift
guard preserved; docs + tests) was implemented on branch
`feature/t032-custom-measure-extension` and independently verified by the
TeamLead (`gofmt -l .` empty; `go build ./...` ok; `go vet ./...` clean;
`go test ./... -count=1` all 23 packages ok; `go test ./... -race -count=1` all
ok; `make verify` exit 0, "0 issues."). Changed files: `loss/loss.go`,
`loss/loss_test.go`. Accepted decisions:

- New exported `loss.Term{Name string; Weight float64; Measure measure.Measure}`
  and `Composite.Terms []Term` (`json:"terms,omitempty"`) realize the US-5/G4
  extension point: a caller-defined `measure.Measure`, declared outside the
  `measure` package, is weighted into `L(P)` and folded into `Composite.Eval`
  after the built-in registry terms, in slice order (deterministic, P7).
- Accepted deviation from the brief's suggested global `measure.Register`: the
  seam is the explicit per-`Composite` `Terms` slice. A global registry would
  break the built-in drift guard (`Weights.Validate` iterates `measure.Names()`
  and requires a `weightFor` entry for every name, so any globally-registered
  name would fail validation for every existing `Composite`) and would add
  mutable global state and non-deterministic eval order (P5/P7). The slice keeps
  `measure` importable without cycles, dependency-free (FR-12) and deterministic.
- The built-in registry drift guard is preserved unchanged; `Term` is JSON-tagged
  (FR-11) with `Measure` deliberately `json:"-"` (code, not data), mirroring
  `constraints.Predicate.Eval`.
- `Eval` validates the Terms (`validateTerms`: non-nil `Measure`, non-negative
  `Weight`, naming the term) and skips a zero-weight term without invoking its
  measure, mirroring the built-in `evalMeasure`.
- TDD: RED was the build failure of the new `Term`/`Terms` surface (`unknown
  field Terms` / `undefined: loss.Term`), the expected failure for this additive
  change (same pattern as T008/T015–T025).
- Open/deferred: the Judge term (T033) and normalization (T034) remain.

List of tasks: T032.

## 2026-12-05 — Evolve qi-prompt into a prompt-engineering framework (target v1.0)

Decision: evolve qi-prompt from a typed prompt **IR** into a full prompt-engineering **framework** — a "DSPy for Go" compiler framework (Shape 2) with a prompt-ops layer (Shape 3). The typed `prompt.Prompt` record remains the IR and the dependency root; three new layers are added above it — composition, an execution seam, and behavioral evaluation — plus a prompt-ops layer. Both constitutional invariants are preserved: the library stays **stdlib-only** (FR-12) and **deterministic** (P7), because every new seam is an **interface** with a deterministic in-repo default, and the only impure component (a real model or judge) stays in caller-supplied code.

Decisions locked with the user on 2026-12-05:

1. Target shape — **Shape 2 (compiler framework) + Shape 3 (ops layer)**.
2. Execution seam — introduce an interface-only `llm.LanguageModel` despite the letter of NG1 (no provider SDK is imported; adapters live in user code).
3. Composition model — DSPy-style `Signature` + `Module` + `Program`.
4. Breadth — go all the way to a framework.

Structural analysis — why the current library is an IR, not yet a framework:

- **Evaluation model (the deepest gap).** `measure` projects **prompt-vs-reference**; the spec §4.3 losses are **response-conditioned**. `judge.Judge` exists but is orphaned — `loss.Composite.Eval` consumes a raw `response string` and never the judge's scores. Behavioral evaluation, the loop prompt engineering actually optimizes, is a side-wire (format + constraints only).
- **Composition.** No `Signature`/`Module`/`Program`: the record is a leaf, not a node. Nothing composes prompts into a system.
- **Execution.** No `LanguageModel` seam, so `optimize.Dataset.Sample{Ref, Response}` requires **pre-computed** responses; nothing closes the render → execute → evaluate loop.
- **Optimization.** `optimize/greedy` moves four numeric coordinates and cannot edit text; the dataset shape is a reference-prompt list, not an `{inputs, expected}` example set (T039–T044 address this).
- **Ops.** No registry/store, diff, eval harness, tracing/cost accounting, or CLI.

Target architecture (one-way dependencies; `prompt` stays the root):

- **L0 record/IR** — `prompt`, `task`, …, `measure`, `loss`, `render`, `output` (exists).
- **L1 compose** — `signature`, `module`, `program`.
- **L2 execute** — `llm.LanguageModel` (interface only; user adapters).
- **L3 evaluate** — `metric`, `eval`; `judge` promoted into the metric layer.
- **L4 optimize** — `Proposer` · `Mover` · `Strategy` · `Compile` · few-shot bootstrapping (evolves `optimize`).
- **L5 ops** — `registry`, `trace`/cost, eval gate, `cmd/qiprompt`.

Phased roadmap (ordered; each phase keeps the repo green and additive):

- **M0 — Fidelity:** T034–T038.
- **M1 — Composition:** T050, T051, T052.
- **M2 — Execution:** T053, T054.
- **M3 — Behavioral evaluation:** T033, T055, T056, T057.
- **M4 — Optimization:** T039–T044.
- **M5 — Ops & release:** T045–T049, T058–T062.

Actions: recorded this plan and seeded the new M1/M2/M3/M5 tasks T050–T062 in `.opencode/docs/tasks.md`. Documentation only; no code change.

List of tasks: T050, T051, T052, T053, T054, T055, T056, T057, T058, T059, T060, T061, T062.


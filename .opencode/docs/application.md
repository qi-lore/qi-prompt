# Application & positioning

What qi-prompt is for, how it is used, and how it relates to the surrounding
ecosystem. Design rationale and history live in `.opencode/docs/plan.md`; task
status lives in `.opencode/docs/tasks.md`.

## What it is

qi-prompt is a provider-agnostic Go library that models a prompt as a **typed,
measurable, optimizable record**. A prompt is not a string: it is a value of
`prompt.Prompt` whose fields are individually typed and independently measurable
(constitution P1–P3), rendered to a provider payload as a projection (P2), and
scored by a composite loss so it can be searched and improved.

The library is deliberately **not** an inference stack: it never hosts or proxies
model calls (NG1), ships no provider SDK (FR-12), no vector DB (NG2) and no
tokenizer (NG3). It is the middleware between a typed prompt and any
optimizer/provider.

## Practical application

The library turns prompt engineering into a measurable optimization loop. It
addresses the same jobs the broader LLM-engineering ecosystem works on today:

- **Prompt regression testing / evals in CI.** A prompt's per-component metrics
  are a baseline you diff across variants and gate in CI. qi-prompt's angle is the
  *typed, numeric baseline* rather than black-box test cases.
- **Automatic prompt tuning.** An optimizer consumes a dataset + a loss and
  returns an improved `Prompt` (AS-5) — the DSPy-style "compile against a metric"
  idea, over a typed record, in Go.
- **Structured-output reliability.** Enforce a JSON Schema / grammar on responses
  and quantify how far a response deviates (`L_O`) — for tool-calling and
  structured generation.
- **Evaluation pipelines.** A pluggable `Judge` (LLM-as-judge) plus deterministic
  validators (constraint predicates, schema) yield per-component scores.
- **Multi-provider portability.** One typed prompt renders to OpenAI-style /
  Anthropic-style adapters; `RenderReport` proves nothing was silently dropped.
- **Grounding / context quality.** `L_C = 1 − Sufficiency(C | T)` scores whether
  the supplied context is sufficient for the task.
- **Prompt governance.** Every public type is `json`-tagged (FR-11), so prompts
  are diffable, storable, versionable and reviewable artifacts.

## How it is used

The whole library is a loop over three pluggable interfaces (section 5.1 of the
spec) plus a per-component `Measure`:

```go
type Renderer  interface { Render(ctx, p prompt.Prompt) (Payload, RenderReport, error) }
type Judge     interface { Score(ctx, p prompt.Prompt, response string) (map[string]float64, error) }
type Optimizer interface { Run(ctx, p prompt.Prompt, l loss.Composite, d Dataset) (prompt.Prompt, LossSnapshot, error) }
type Measure   interface { Measure(ctx, p prompt.Prompt, ref *Prompt) (float64, error) }
```

End-to-end:

1. **Author** a typed `prompt.Prompt`.
2. **Render** it to a provider `Payload` plus a `RenderReport` listing which
   components were projected and which were missing.
3. **Call the model yourself** — the library never does (NG1, FR-12).
4. **Score the response**: deterministically (output-schema validation, constraint
   predicates, example/anti-example coverage) and/or via `Judge.Score`.
5. **Project & compose**: each component's `Measure` yields a scalar; the composite
   loss combines them with weights plus a regularizer `Ω(P)` to give
   `L(P) = Σ wᵢ·Lᵢ(P, P*) + λ·Ω(P)`.
6. **Optimize**: `Optimizer.Run` searches the space — the reference impl is a
   greedy hill-climb, but the interface is optimizer-agnostic, so Bayesian search,
   GEPA, or a custom loop can be plugged in without changing the model.
7. **Assert convergence** (AS-5: `loss(final) < loss(initial)`).

Each component maps to a loss term: `L_T` (intent), `L_C` (context sufficiency),
`L_F` (frame), `L_A` (audience), `L_S`/`L_K` (style / tone — two of many),
`L_𝒦` (fraction of violated constraint predicates), `L_O` (structural), `L_ℰ`/
`L_𝒩` (example / anti-example coverage), `L_R` (reasoning level), `L_B`
(fallback), `L_Θ` (generation parameters).

## Ecosystem / adjacent work

| Project | Language | Focus | Relationship |
|---|---|---|---|
| DSPy (`stanfordnlp/dspy`) | Python | Signatures + Modules + Optimizers | The paradigm mirrored here, in Go |
| GEPA (arXiv 2507.19457) | Python | Reflective evolutionary prompt optimizer; in DSPy and MLflow `optimize_prompts()` | A candidate optimizer for the search space |
| DSPy-Go (`XiaoConstantine/dspy-go`) | Go | Native DSPy port: Signatures, modules, optimizers incl. GEPA | Closest Go neighbor — a program abstraction, not a typed-prompt record + per-component loss |
| promptr (`zkrebbekx/promptr`) | Go | ".promptr DSL + schema-aligned parser" | Adjacent: types the *output*; qi-prompt types the *prompt* |
| BAML (`BoundaryML/baml`) | DSL → Go/Py/TS… | Typed LLM functions + schema-aligned parsing | Same structured-output space, different layer |
| dotprompt (`google/dotprompt`) | Go/Py/JS | Executable prompt template format | Templating; not a measurable record |
| gollm (`teilomillet/gollm`) | Go | Unified provider interface + prompt management | Provider wrapper |
| gollum (`stillmatic/gollum`) | Go | Provider abstraction, struct→JSONSchema, vector store | Provider / ops layer |
| promptfoo | TS/CLI | Eval / regression / red-team harness | The harness these metrics can feed |

## Differentiation

The bet is narrower than "no one else does this": model **the whole prompt as one
typed record whose every component has a commensurable scalar projection**, compose
those into a single loss, and expose an **optimizer-agnostic** interface. DSPy-Go
models a program of modules/signatures; promptr/BAML/dotprompt type the output or
the template; gollm/gollum wrap providers; promptfoo is the test harness. No Go
project owns "the typed prompt record + composite loss."

## Open point: the spec's §2.1 gap claim is dated

The problem statement in the spec (`spec.md` §2.1) asserts that no Go prompt
library unifies a typed record model, per-component measures, a composite loss and
optimizer-agnostic search, and lists only string-oriented libraries. As of 2026
this is **dated**: DSPy-Go already implements prompt optimization in Go (including
GEPA), and promptr/BAML already provide typed prompts / structured output in Go.

The differentiation above still holds, but it must be argued from the **typed
record + composite per-component loss** angle, not from "no Go library optimizes
prompts". `spec.md` §2.1 (and any scope rationale that leans on it) should be
revised the next time the spec is touched. The constitution does not depend on
§2.1 and is unaffected.

## Sources

- DSPy — https://dspy.ai ; https://github.com/stanfordnlp/dspy
- GEPA — https://arxiv.org/abs/2507.19457 ; https://gepa-ai.github.io/gepa
- DSPy-Go — https://github.com/XiaoConstantine/dspy-go ; https://xiaocui.me/dspy-go
- promptr — https://github.com/zkrebbekx/promptr
- BAML — https://github.com/BoundaryML/baml
- dotprompt — https://github.com/google/dotprompt
- gollm — https://github.com/teilomillet/gollm
- gollum — https://github.com/stillmatic/gollum
- promptfoo — https://www.promptfoo.dev

# qi-prompt

[![CI](https://github.com/qi-lore/qi-prompt/actions/workflows/ci.yml/badge.svg)](https://github.com/qi-lore/qi-prompt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/qi-lore/qi-prompt.svg)](https://pkg.go.dev/github.com/qi-lore/qi-prompt)
[![Go Version](https://img.shields.io/github/go-mod/go-version/qi-lore/qi-prompt)](go.mod)
[![Coverage](https://img.shields.io/badge/coverage-99.4%25-brightgreen)](https://github.com/qi-lore/qi-prompt/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/qi-lore/qi-prompt)](LICENSE)

`qi-prompt` is a provider-agnostic Go library that models a prompt as a typed,
measurable, and optimizable record rather than an opaque string.

A prompt is a `prompt.Prompt` value whose components are individually typed and
independently comparable. Every measurable component is projected onto a numeric
`Measure`, and those projections compose into a single weighted loss

$$
L(P) = \sum_{i \in I} w_i \, L_i(P, P^*) + \lambda \, \Omega(P)
$$

so that a prompt can be scored and compared, and — through the `Optimizer`
interface — improved. Rendering a prompt to a concrete provider payload is a
projection performed by a small `Renderer` interface, never the source of truth,
and the library depends on no provider SDK.

## Version

v0.1.2

## TOC

- [Version](#version)
- [Why this library exists](#why-this-library-exists)
- [Problems it solves (with the mechanism)](#problems-it-solves-with-the-mechanism)
- [Description](#description)
- [Install](#install)
- [The typed record (theoretical foundation)](#the-typed-record-theoretical-foundation)
- [Practical usage: from a prompt to a score](#practical-usage-from-a-prompt-to-a-score)
- [Typical scenarios](#typical-scenarios)

## Why this library exists

Most Go prompt utilities treat a prompt as a template string. That works for simple cases, but it breaks down the moment you need to answer questions like:

- Which of these two prompts is actually better — and by how much?
- Did the model’s style drift after I changed the temperature?
- Can I enforce that the output is valid JSON without writing a separate parser?
- How do I optimize a prompt against a dataset without rewriting it by hand?

`qi-prompt` answers these by making the prompt itself measurable. Instead of comparing strings, you compare numbers: distance to a target style profile, fraction of violated constraints, structural distance to a schema, and so on. The same typed value can be rendered, scored, and searched over without string manipulation.

## Problems it solves (with the mechanism)


| Practical problem | What qi-prompt gives you |
| :--- | :--- |
| **Prompt A/B testing is subjective** | Every component has a `Measure`; the composite loss $L(P)$ turns “feels better” into a number you can track across runs. |
| **Style and tone drift silently** | `Style` and `Tone` are continuous vectors over named axes; `(*style.Style).Distance` and `(*tone.Tone).Distance` report cosine or Euclidean drift from a target profile. |
| **Output format breaks downstream parsers** | `Output` carries a JSON Schema, grammar, or token ceiling; format violations become a numeric $L_{\text{format}}$, not a runtime panic. |
| **Constraints are buried in prose** | `Constraints` is a set of named boolean predicates evaluated against a candidate response; violations are counted, weighted, and optimized away. |
| **Optimization requires rewriting prompts by hand** | The `optimize.Optimizer` interface consumes a `prompt.Prompt`, a `loss.Composite` and an `optimize.Dataset` and returns an improved `prompt.Prompt`; the library ships one strategy, the deterministic greedy hill-climb in `optimize/greedy`. |
| **Rendering is opaque** | Every `Renderer` returns a `RenderReport{Projected, Missing []string}` describing which components the projection included; `report.Projected` lists them. |
| **Vendor lock-in in prompt tooling** | No provider SDK is imported; OpenAI-style and Anthropic-style adapters are just `Renderer` implementations. |


## Description

`qi-prompt` treats the ideal prompt as a structured record $P = (T, C, F, A, S, K, \mathcal{K}, O, \mathcal{E}, \mathcal{N}, R, B, \Theta)$ in which every component has a natural Go type:

- **Task** — a category (`Intent`) plus a parameter map.
- **Context** — a set of weighted facts with a scalar sufficiency score.
- **Frame** — an inference mode (analytic, creative, normative, empirical,
  adversarial, or neutral) plus optional inference rules.
- **Audience** — an expertise level, goals, language, and audience constraints.
- **Style** — a continuous vector over named axes, normalized to $[0,1]$,
  supporting cosine and Euclidean distance to a target profile.
- **Tone** — a continuous vector over named axes with per-axis ranges.
- **Constraints** — a set of named boolean predicates evaluated against a
  candidate response.
- **Output** — a JSON Schema, grammar, or token ceiling that constrains the
  response shape.
- **Examples** — a set of input/output pairs tagged for coverage.
- **Negative** — a set of anti-examples describing what to avoid.
- **Reasoning** — an ordinal reasoning level (none, brief, full, or tree).
- **Fallback** — a policy for missing, ambiguous, or refused inputs.
- **Generation** — explicit sampling parameters (temperature, top-p, top-k,
  penalties, max tokens, and stop sequences).
- **Meta** — identifying metadata (ID, version, and tags).

Because the record is typed and each part is measurable, the same value can be
rendered, scored, and searched over without string manipulation. Provider
adapters (for example, an OpenAI-style renderer or an Anthropic-style renderer)
implement the `Renderer` interface and return a `RenderReport` describing which
components the projection included.

## Install

```sh
go get github.com/qi-lore/qi-prompt
```

## The typed record (theoretical foundation)

`qi-prompt` treats the ideal prompt as a structured record

$$
P = (T, C, F, A, S, K, \mathcal{K}, O, \mathcal{E}, \mathcal{N}, R, B, \Theta)
$$

in which every component has a natural Go type:

| Symbol | Component | Go representation |
| :--- | :--- | :--- |
| $T$ | Task | Category (`Intent`) + parameter map |
| $C$ | Context | Set of weighted facts + scalar sufficiency score |
| $F$ | Frame | Inference mode (analytic, creative, normative, empirical, adversarial, neutral) + optional rules |
| $A$ | Audience | Expertise level, goals, language, constraints |
| $S$ | Style | Continuous vector over named axes, normalized to $[0,1]$; cosine/Euclidean distance |
| $K$ | Tone | Continuous vector over named axes with per-axis ranges |
| $\mathcal{K}$ | Constraints | Set of named boolean predicates evaluated against a response |
| $O$ | Output | JSON Schema, grammar, or token ceiling |
| $\mathcal{E}$ | Examples | Set of input/output pairs tagged for coverage |
| $\mathcal{N}$ | Negative | Set of anti-examples describing what to avoid |
| $R$ | Reasoning | Ordinal level: none, brief, full, tree |
| $B$ | Fallback | Policy for missing, ambiguous, or refused inputs |
| $\Theta$ | Generation | Explicit sampling parameters (temperature, top-p, top-k, penalties, max tokens, stop sequences) |
| — | Meta | Identifying metadata: ID, version, tags |

The composite loss is

$$
L(P) = \sum_{i \in I} w_i \, L_i(P, P^*) + \lambda \, \Omega(P)
$$

where $I$ indexes the measurable components, $P^*$ is the reference prompt, and $\Omega(P)$ is a regularizer penalizing length, redundancy, or schema complexity.

## Practical usage: from a prompt to a score

### 1. Build a typed prompt

```go
p := prompt.Prompt{
    Task: task.Task{
        Intent: task.IntentExtract,
        Verb:   "Extract",
        Object: "lease dates",
    },
    Style: style.Style{
        Axes: map[string]float64{
            "formality":    0.7,
            "technicality": 0.8,
            "brevity":      0.6,
        },
        Range: vector.Unit01,
    },
    Tone: tone.Tone{
        Axes: map[string]float64{
            "valence":    0.3,
            "empathy":    0.5,
            "confidence": 0.8,
        },
        Range: vector.UnitPM1,
    },
    Output: output.OutputSpec{
        Format: output.FormatSchema,
        Schema: leaseDateSchema, // an *output.Schema, e.g. from output.ParseSchema
    },
    Generation: generation.GenerationParams{
        Temperature: 0.2,
        MaxTokens:   512,
    },
}
```

### 2. Score it against a reference

```go
ref := loadReferencePrompt() // a *prompt.Prompt
response := "…the candidate response…"

composite := loss.Composite{
    Weights: loss.Weights{
        Style:       1.0,
        Tone:        1.0,
        Format:      2.0,
        Constraints: 1.5,
    },
    Lambda:      1.0,
    Regularizer: loss.Regularizer{Alpha: 0.01},
}

score, err := composite.Eval(ctx, p, ref, response)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("composite loss: %.4f\n", score)
```

`score` is now a single number you can log, compare across prompt versions, or feed to an optimizer.

### 3. Render to a provider payload

```go
payload, report, err := openai.New().Render(ctx, p)
if err != nil {
    return err
}
// report.Projected lists the components the projection included.
fmt.Println(strings.Join(report.Projected, ", "))
// payload.Messages[0].Content is the provider-ready string
```

This is the same pattern shown in the repository usage example. The `RenderReport` describes which components the projection included, so rendering a prompt is observable rather than opaque.

### 4. Optimize against a dataset

```go
opt, err := greedy.New()
if err != nil {
    return err
}

improved, snapshot, err := opt.Run(ctx, p, composite, dataset)
if err != nil {
    return err
}
fmt.Printf("initial loss: %.4f → final loss: %.4f (%d steps)\n",
    snapshot.Initial, snapshot.Final, snapshot.Steps)
```

The library ships one strategy: the deterministic greedy hill-climb in `optimize/greedy`, which moves the prompt's numeric coordinates — the style and tone axes, the audience expertise and the reasoning level — to lower the dataset loss. The `optimize.Optimizer` interface is deliberately narrow and user-implementable: it takes a prompt, a `loss.Composite` and a dataset, and returns an improved prompt plus a `LossSnapshot`, so other strategies can be added without changing the rest of the pipeline.


## Typical scenarios

### Scenario A — “Make the assistant more formal without breaking JSON.”

Set `Style.Axes["formality"]` to a target value, keep `Output.Schema` fixed, and let the optimizer minimize $L_{\text{style}} + L_{\text{format}}$. The format loss prevents the optimizer from trading schema validity for style.

### Scenario B — “We changed the system prompt and outputs started drifting.”

Store the previous `prompt.Prompt` as $P^*$, compute $L(P)$ for the new one, and compare the per-component breakdown. You immediately see whether the drift is style, tone, constraint violations, or something else.

### Scenario C — “Different providers, same prompt.”

Use `RenderReport.Projected` to compare which components the OpenAI adapter and the Anthropic adapter both projected for the same prompt.

### Scenario D — “We need a numeric quality gate in CI.”

Freeze a reference prompt and a dataset, run `loss.Composite.Eval` on every pull request, and fail the build if the composite loss increases. The library gives you the number; your CI gives you the policy.

See the package documentation (`go doc ./...`) for the full API.

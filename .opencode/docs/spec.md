# spec.md

## 2.1 Problem statement

Typed prompting and prompt optimization already exist in Go. `XiaoConstantine/dspy-go`
ports the DSPy program/optimizer model (including GEPA); `zkrebbekx/promptr` and
`BoundaryML/baml` provide typed prompts / structured output. The remaining Go
prompt libraries type the template or wrap a provider: `google/dotprompt` (a
template format), `teilomillet/gollm` (a provider interface) and
`stillmatic/gollum` (a provider / ops layer).

The unclaimed layer is the prompt record itself: one typed record whose every
component carries a commensurable scalar projection, composed into a single loss
and searched by an optimizer-agnostic loop. qi-prompt occupies it:

- a typed record model of prompt components,
- natural representations (vectors, sets, predicates, schemas, policies) per component,
- a composite loss function $L(P) = \sum_i w_i \, L_i$,
- vector-space style and tone with cosine/euclidean distance to a target profile,
- optimizer-agnostic search over that space (feeding into DSPy-Go, GEPA, Bayesian, or custom optimizers).

The differentiation is the **typed record + composite per-component loss +
optimizer-agnostic interface** — argued from what that design adds, not from
whether any Go library optimizes prompts, which is now established. See
`.opencode/docs/application.md` (§ Differentiation, § Ecosystem / adjacent work)
for the competitive framing.

## 2.2 Goals

**G1**. Define `prompt.Prompt` as the canonical typed representation.

**G2**. Define natural Go types for every component of the ideal prompt.

**G3**. Define a `Measure` interface returning numeric projections.

**G4**. Define a `Loss` composition with pluggable weights.

**G5**. Define a `Renderer` interface to compile to provider payloads.

**G6**. Define an `Optimizer` interface consuming (`Prompt`, `Loss`, `Dataset`).

**G7**. Ship a reference implementation of style/tone as vectors with cosine distance.

**G8**. Ship a reference LLM-judge adapter and a regex/validator for format loss.

## 2.3 Non-goals (v0.1)

**NG1**. Hosting or proxying model calls.

**NG2**. Implementing a vector DB (delegate to `sqvect/kektordb`).

**NG3**. Implementing BPE tokenization for MaxTokens (delegate to provider).

## 2.4 User stories

**US-1**. Structured authoring. As a developer, I can construct a prompt with separate fields for task, context, style, tone, format and parameters, so that each field can be changed independently.

**US-2**. Measurable prompt. As a developer, I can ask a prompt for a Report containing a numeric value for each measurable component, so I can compare two prompt variants.

**US-3**. Style/tone as vectors. As a developer, I can set style and tone as normalized vectors on named axes and compute distance to a reference profile.

**US-4**. Rendering. As a developer, I can compile a Prompt to a provider-specific payload via Renderer, and know that no field was silently dropped.

**US-5**. Loss composition. As a developer, I can define a weighted loss L(P) and plug in custom components (e.g. "format validity", "constraint violations").

**US-6**. Optimization. As a developer, I can run an optimizer over a dataset that minimizes L(P) and get back improved Prompt values.

**US-7**. Schema-bound output. As a developer, I can attach a JSON Schema or a Go struct to Output.Format and have the library validate outputs and compute a numeric L_format.

**US-8**. Fallback policy. As a developer, I can specify a fallback policy for missing information and assert it is honored on sampling.

## 2.5 Functional requirements

| ID | Requirement |
| :--- | :--- |
| **FR-01** | `prompt.Prompt` SHALL be a struct with a field per component described in §3. |
| **FR-02** | Every component SHALL have a natural Go type as specified in §3. |
| **FR-03** | Every measurable component SHALL implement `Measure(ctx) (float64, error)`. |
| **FR-04** | `Prompt.Loss(ref, weights) float64` SHALL be a pure composition over components. |
| **FR-05** | Style and tone SHALL be representable as `Vector` with named axes and normalization in `` or `[-1,1]`. |
| **FR-06** | `Vector.Distance(target) float64` SHALL support cosine and euclidean. |
| **FR-07** | Output format SHALL be representable as `Schema` (JSON Schema, Go struct, or grammar). |
| **FR-08** | Constraints SHALL be representable as a `[]Predicate` evaluated against candidate responses. |
| **FR-09** | Renderers SHALL emit a `RenderReport` listing each component and whether it was projected. |
| **FR-10** | Optimizers SHALL accept `Dataset`, `Loss`, and return `(Prompt, LossSnapshot)`. |
| **FR-11** | All public types SHALL be `json:"..."`-tagged for persistence. |
| **FR-12** | Library SHALL NOT import any provider SDK. |


## 2.6 Acceptance scenarios

**AS-1**. Given a prompt with style {formality:0.7, technicality:0.8} and a reference {formality:0.5, technicality:0.5}, L_style returns the L2 distance ≈ 0.36.

**AS-2**. Given a prompt with `Output.Format` set to a JSON schema and a response that violates it, L_format returns 1.0; a valid response returns 0.0.

**AS-3**. Given a prompt with Constraints = ["no_hedging", "must_cite"] and a response using "perhaps", L_constraints returns 0.5.

**AS-4**. `Prompt.Render`(`openaiRenderer`) returns a payload whose messages[0].content contains all non-empty sections, and RenderReport.Missing is empty.

**AS-5**. `optimizer.Run(p, loss, dataset)` returns a prompt with loss(final) < loss(initial) on a toy dataset.

## 3. data-model.md — The typed prompt

### 3.1 Root type

```go
package prompt

type Prompt struct {
    Task        Task              `json:"task"`
    Context     Context           `json:"context"`
    Frame       Frame             `json:"frame"`
    Audience    Audience          `json:"audience"`
    Style       style.Style       `json:"style"`
    Tone        tone.Tone         `json:"tone"`
    Constraints []Predicate       `json:"constraints"`
    Output      OutputSpec        `json:"output"`
    Examples    []Example         `json:"examples"`
    Negative    []AntiExample     `json:"negative"`
    Reasoning   ReasoningLevel    `json:"reasoning"`
    Fallback    FallbackPolicy    `json:"fallback"`
    Generation  GenerationParams  `json:"generation"`
    Meta        Meta              `json:"meta"` // id, version, tags
}
```

###  3.2 Component representations (natural types)

| Component | Type | Natural representation |
| :--- | :--- | :--- |
| **Task** | `struct{ Intent Intent; Verb string; Object string; Params map[string]string }` | Category + parameter map. `Intent` is an enum (`Extract`, `Classify`, `Generate`, `Compare`, `Transform`, `Reason`, `Plan`, `Evaluate`). |
| **Context** | `[]Fact{Text string; Weight float64; Source string; Freshness time.Time}` | Set of weighted facts. `Sufficiency()` gives a scalar in `[0,1]`. |
| **Frame** | `Frame{Mode FrameMode; Rules []InferenceRule}` | Category (`Analytic`, `Creative`, `Normative`, `Empirical`, `Adversarial`, `Neutral`) + optional rule set. |
| **Audience** | `Audience{Expertise float64; Goals []string; Language string; Constraints []string}` | Profile vector + categorical. |
| **Style** | `Style{Axes map[string]float64}` normalized to `[0,1]` | Continuous vector. |
| **Tone** | `Tone{Axes map[string]float64}` with mixed ranges (`[-1,1]` for valence, `[0,1]` for others) | Continuous vector. |
| **Constraints** | `[]Predicate` where `Predicate{Name string; Eval func(string) bool}` | Set of boolean predicates. |
| **Output** | `OutputSpec{Format Format; Schema *output.Schema; Grammar string; MaxTokens int}` | Schema / grammar / size. |
| **Examples** | `[]Example{In string; Out string; Tags []string}` | Set of pairs with coverage tags. |
| **Negative** | `[]AntiExample{Text string; Why string; Tags []string}` | Set of anti-patterns. |
| **Reasoning** | `ReasoningLevel` (`None`, `Brief`, `Full`, `Tree`) | Ordinal. |
| **Fallback** | `FallbackPolicy{OnMissing string; OnAmbiguous string; OnRefuse string}` | Policy (categorical rules). |
| **Generation** | `GenerationParams{Temperature, TopP, TopK, FrequencyPenalty, PresencePenalty float64; MaxTokens int; Stop []string}` | Scalars / categoricals. |
| **Meta** | `Meta{ID, Version string; Tags []string}` | Identifier. |

### 3.3 Vector

```go
type Vector struct {
    Axes     map[string]float64 `json:"axes"`
    Range    Range              `json:"range"` // Unit01 | UnitPM1
}
func (v *Vector) Distance(o Vector, m Metric) (float64, error)
func (v *Vector) Normalize() Vector
```

Canonical axes are suggested, not enforced (extensibility). A Schema for the style axes can be supplied via StyleSchema in Meta.Tags.

### 3.4 Measure interface

```go
type Measure interface {
    Measure(ctx context.Context, p Prompt, ref *Prompt) (float64, error)
}
```

Each component has a default `Measure` in the `measure` registry, e.g. the
`style` entry returns the Euclidean distance between the candidate and reference
style vectors (`Style.Distance(ref.Style, vector.Euclidean)`).

## 4. math.md — The mathematical formulation

### 4.1 The ideal prompt as a typed record

Let

$$
P = (T, C, F, A, S, K, \mathcal{K}, O, \mathcal{E}, \mathcal{N}, R, B, \Theta)
$$

where:

- $T$ — task (category + params),
- $C = \{(f_i, w_i)\}_{i=1}^{n}$ — weighted context facts,
- $F$ — frame (mode + inference rules),
- $A$ — audience profile,
- $S \in [0,1]^d$ — style vector,
- $K \in \prod_j R_j$ — tone vector with per-axis ranges,
- $\mathcal{K} = \{k_1, \ldots, k_m\}$ — constraint predicates $k_j : \Sigma^* \to \{0,1\}$,
- $O$ — output specification (schema / grammar / size),
- $\mathcal{E} = \{(e_i^{\text{in}}, e_i^{\text{out}})\}$ — examples,
- $\mathcal{N} = \{n_j\}$ — anti-examples,
- $R \in \{0,1,2,3\}$ — reasoning level (None/Brief/Full/Tree),
- $B$ — fallback policy,
- $\Theta = (\tau, p, k, \phi_f, \phi_p, L, \text{stop})$ — generation parameters.

### 4.2 Natural representation of each component

- $T$: categorical + map.
- $C$: set of weighted facts.
- $F$: categorical + rule set.
- $A$: vector + categorical.
- $S, K$: continuous vectors.
- $\mathcal{K}$: set of boolean predicates.
- $O$: schema/grammar (structural).
- $\mathcal{E}, \mathcal{N}$: sets of pairs / anti-patterns.
- $R$: ordinal.
- $B$: policy (categorical).
- $\Theta$: scalars.

### 4.3 Component-level losses

For a candidate response $y$ and a reference prompt $P^*$, define:

$$
\begin{aligned}
L_T &= \mathbf{1}[\mathrm{intent}(y) \neq T.\mathrm{Intent}] \\
L_C &= 1 - \mathrm{Sufficiency}(C \mid T) \\
L_F &= \mathbf{1}[F.\mathrm{mode} \neq F^*.\mathrm{mode}] \\
L_A &= \lVert A - A^* \rVert_2 \quad \text{on shared axes} \\
L_S &= \mathrm{dist}(S, S^*) \quad (\text{cosine or L2}) \\
L_K &= \mathrm{dist}(K, K^*) \\
L_{\mathcal{K}} &= \frac{1}{m} \sum_{j=1}^{m} \mathbf{1}[\neg k_j(y)] \\
L_O &= \mathrm{struct\_dist}(O, y) \in [0,1] \\
L_{\mathcal{E}} &= 1 - \mathrm{Coverage}(\mathcal{E}, \mathcal{E}^*) \\
L_{\mathcal{N}} &= 1 - \mathrm{Coverage}(\mathcal{N}, \mathcal{N}^*) \\
L_R &= |R - R^*| / 3 \\
L_B &= \mathbf{1}[B \neq B^*] \\
L_\Theta &= \text{regression on } \Theta \text{ (optional, e.g. } |\tau - \tau^*|)
\end{aligned}
$$

### 4.4 Composite loss

$$
L(P) = \sum_{i \in I} w_i \, L_i(P, P^*) + \lambda \, \Omega(P)
$$

where $I = \{T, C, F, A, S, K, \mathcal{K}, O, \mathcal{E}, \mathcal{N}, R, B, \Theta\}$, weights $w_i \geq 0$, and $\Omega(P)$ is a regularizer penalizing length, redundancy or schema complexity (e.g. $\Omega(P) = \alpha \cdot \mathrm{tokens}(P) + \beta \cdot |\mathcal{K}| + \gamma \cdot |\mathcal{E}|$).

### 4.5 Optimization problem

$$
P^* = \arg\min_{P \in \mathcal{P}} L(P) \quad \text{s.t.} \quad H(P) = \top
$$

where $H(P)$ are hard constraints that must hold regardless of weights:

- $\mathcal{K}$ contains at least one constraint per non-negotiable policy;
- $O.\mathrm{Format}$ is renderable by the target provider;
- $R = \mathrm{Full}$ is not combined with $\Theta.\mathrm{max\_tokens} < \mathrm{threshold}$;
- $B$ is non-empty when the task is open-domain.

4.6 Style/tone as a vector
For a target profile $S^*$:

$$
L_S(S) = 1 - \frac{S \cdot S^*}{\lVert S \rVert \, \lVert S^* \rVert} \in [0, 2]
$$

or $\lVert S - S^* \rVert_2$. The vector is interpretable: axis $a$ means "how much formality", etc.

4.7 The ideal prompt, restated
The ideal prompt is the typed record $P$ minimizing $L(P)$ subject to hard constraints $H$, where each component is represented in its natural type (vector, set, predicate, schema, policy, scalar) and each measurable component contributes a commensurable scalar projection.

## 5. plan.md — Package layout

```text
github.com/qi-lore/qi-prompt   (module root: package qiprompt — doc.go, example_test.go)
├── prompt/          // Prompt struct, Meta
├── vector/          // shared Vector, Range, Metric
├── task/            // Task, Intent
├── context/         // Fact, Sufficiency
├── frame/           // Frame, InferenceRule
├── audience/        // Audience
├── style/           // Style (over vector.Vector), canonical axes
├── tone/            // Tone (over vector.Vector), canonical axes
├── constraints/     // Predicate, predicates registry
├── output/          // OutputSpec, Schema, Grammar, structural distance
├── examples/        // Example, AntiExample, Coverage
├── reasoning/       // ReasoningLevel
├── fallback/        // FallbackPolicy
├── generation/      // GenerationParams
├── measure/         // Measure interface + per-component impls
├── loss/            // Composite, Weights, Regularizer
├── render/          // Renderer interface, RenderReport, Sections
├── render/openai/   // OpenAI-style adapter
├── render/anthro/   // Anthropic-style adapter
├── judge/           // Judge interface, Stub
├── optimize/        // Optimizer interface, Dataset, Sample
└── optimize/greedy/ // Greedy hill-climb reference optimizer
```

Runnable examples live beside the API, not in a directory of their own: the
module root `example_test.go` (`package qiprompt_test`) and
`optimize/greedy/example_test.go`.

### 5.1 Interfaces

```go
type Renderer interface {
    Render(ctx context.Context, p prompt.Prompt) (Payload, RenderReport, error)
}

type Optimizer interface {
    Run(ctx context.Context, p prompt.Prompt, l loss.Composite, d Dataset) (prompt.Prompt, LossSnapshot, error)
}

type Judge interface {
    Score(ctx context.Context, p prompt.Prompt, response string) (map[string]float64, error)
}
```

## 6. tasks.md — Ordered build plan for the agent

| # | Task | Acceptance |
| :--- | :--- | :--- |
| **1** | Implement `style.Vector`, `tone.Vector`, `Distance` (cosine/L2), `Normalize` | AS-1 passes |
| **2** | Implement `Task`, `Intent`, `Context.Fact`, `Sufficiency` | Unit tests |
| **3** | Implement `OutputSpec`, JSON-schema validation, `struct_dist` | AS-2 passes |
| **4** | Implement `constraints.Predicate` and registry (`no_hedging`, `must_cite`, ...) | AS-3 passes |
| **5** | Implement `prompt.Prompt` root type with JSON tags | `json.RoundTrip` test |
| **6** | Implement `measure.Measure` for every component | Table-driven tests |
| **7** | Implement `loss.Composite` and `Regularizer` | AS-1..AS-3 aggregate |
| **8** | Implement `render.Renderer` + OpenAI adapter + `RenderReport` | AS-4 passes |
| **9** | Implement judge adapter (interface + stub) | Mock judge test |
| **10** | Implement `optimize/greedy` reference optimizer | AS-5 passes |
| **11** | Write integration example: style/tone regression on toy dataset | CI green |
| **12** | Document `math.md` in godoc | `go doc ./...` clean |

## 7. open-questions

- Should Style/Tone share a single Vector type or be distinct? Decision: distinct types, shared underlying Vector.
- Should Measure be attached to components or to prompt.Prompt? Decision: to prompt.Prompt via a registry, so components stay pure data.
- Is Sufficiency(C) computable without an LLM? v0.1: heuristic (length + source diversity + freshness), replaceable via Judge.
- What is the canonical vocabulary of style/tone axes? v0.1: suggested list, user-extensible; see style/axes.go.
- Should the optimizer be allowed to modify Meta? No — Meta is immutable during optimization.

## Summary

This specification turns the earlier discussion into an agent-buildable project: a typed prompt record $P = (T, C, F, A, S, K, \mathcal{K}, O, \mathcal{E}, \mathcal{N}, R, B, \Theta)$, natural per-component Go types, per-component Measure projections, a composite loss $L(P) = \sum_i w_i \, L_i + \lambda \, \Omega(P)$, a hard-constraint set $H$, a Renderer/Optimizer/Judge triad of interfaces, and a 12-step ordered task list. It is deliberately provider-agnostic, dependency-light, and structurally aligned with the mathematical formulation so that each Go type is a direct witness to a component of the formula.

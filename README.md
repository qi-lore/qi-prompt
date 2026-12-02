# qi-prompt

`qi-prompt` is a provider-agnostic Go library that models a prompt as a typed,
measurable, and optimizable record rather than an opaque string.

A prompt is a `prompt.Prompt` value whose components are individually typed and
independently comparable. Every measurable component is projected onto a numeric
`Measure`, and those projections compose into a single weighted loss

```
L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P)
```

so that a prompt can be scored and compared, and — through the `Optimizer`
interface — improved. Rendering a prompt to a concrete provider payload is a
projection performed by a small `Renderer` interface, never the source of truth,
and the library depends on no provider SDK.

## Version

v0.1.0

## TOC

- [Description](#description)
- [Install](#install)
- [Usage](#usage)

## Description

`qi-prompt` treats the ideal prompt as a structured record
`P = (T, C, F, A, S, K, 𝒦, O, ℰ, 𝒩, R, B, Θ)` in which every component has a
natural Go type:

- **Task** — a category (`Intent`) plus a parameter map.
- **Context** — a set of weighted facts with a scalar sufficiency score.
- **Frame** — an inference mode (analytic, creative, normative, empirical,
  adversarial, or neutral) plus optional inference rules.
- **Audience** — an expertise level, goals, language, and audience constraints.
- **Style** — a continuous vector over named axes, normalized to `[0,1]`,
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
adapters (for example, an OpenAI-style renderer) implement the `Renderer`
interface and report which components they projected, so no section is silently
dropped.

## Install

```sh
go get github.com/qi-lore/qi-prompt
```

## Usage

```go
import (
	"context"
	"fmt"

	"github.com/qi-lore/qi-prompt/prompt"
	"github.com/qi-lore/qi-prompt/render/openai"
)

func render(ctx context.Context, p prompt.Prompt) (string, error) {
	payload, report, err := openai.New().Render(ctx, p)
	if err != nil {
		return "", err
	}
	if len(report.Missing) != 0 {
		return "", fmt.Errorf("render dropped sections: %v", report.Missing)
	}
	return payload.Messages[0].Content, nil
}
```

See the package documentation (`go doc ./...`) for the full API.

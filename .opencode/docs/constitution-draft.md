constitution.md
Core principles
Prompt as typed record. A prompt is not a string. It is a value of a single Go type prompt.Prompt whose fields are individually typed and independently measurable.

Structure over syntax. Rendering to a provider string (OpenAI, Anthropic, etc.) is a projection, not the source of truth. The source of truth is the typed value.

Measurability. Every component exposes at least one measurable projection (Measure(ctx) Metric). A prompt can be scored, compared and optimized.

Composability. Components are first-class values that can be built, merged, overridden and versioned without string surgery.

No hidden state. Generation parameters (Θ) are explicit, versioned fields, not implicit env vars.

Provider-agnostic. The library never assumes a specific LLM vendor; adapters implement a small Renderer interface.

Deterministic evaluation. Given a prompt, a target profile and a judge, evaluation is a pure function (modulo the judge).

Testability. Every component has a Testable() view returning a struct that can be asserted in unit tests.

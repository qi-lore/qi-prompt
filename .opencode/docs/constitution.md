# qi-prompt Constitution

**Project**: qi-prompt — a provider-agnostic Go library that models a prompt as a
typed, measurable, and optimizable record.

**Goal**: Define a canonical typed prompt representation; give every component a
natural Go type and a numeric `Measure` projection; compose per-component losses
into a single weighted objective; and expose provider-agnostic `Renderer`,
`Optimizer`, and `Judge` interfaces.

## Preamble

This constitution defines the non-negotiable engineering, protocol, quality, and
workflow principles for qi-prompt. Every specification, plan, task, pull
request, and implementation MUST comply with it. When a proposed change conflicts
with this constitution, the constitution prevails unless it is formally amended.

## Project Principles

These principles are the **primary source** for qi-prompt: they govern the
product's design and take precedence wherever they bear on how the library is
modelled.

### P1. Prompt as typed record

A prompt is not a string. It is a value of a single Go type `prompt.Prompt` whose
fields are individually typed and independently measurable.

### P2. Structure over syntax

Rendering to a provider string (OpenAI, Anthropic, etc.) is a projection, not the
source of truth. The source of truth is the typed value.

### P3. Measurability

Every component exposes at least one measurable projection
(`Measure(ctx) Metric`). A prompt can be scored, compared and optimized.

### P4. Composability

Components are first-class values that can be built, merged, overridden and
versioned without string surgery.

### P5. No hidden state

Generation parameters (Θ) are explicit, versioned fields, not implicit env vars.

### P6. Provider-agnostic

The library never assumes a specific LLM vendor; adapters implement a small
`Renderer` interface.

### P7. Deterministic evaluation

Given a prompt, a target profile and a judge, evaluation is a pure function
(modulo the judge).

### P8. Testability

Every component has a `Testable()` view returning a struct that can be asserted
in unit tests.

## Core Principles

### I. Spec First

The test suite is the authoritative specification: it pins the grammar, the exact
error messages and the 1-based positions; the implementation follows the contract
those tests enforce.

### II. Test-Driven Development (NON-NEGOTIABLE)

Tests MUST be written before production code. The red-green-refactor cycle is
mandatory:

1. Write or update a failing test that expresses the requirement.
2. Confirm the test fails for the expected reason.
3. Implement the minimum code required to make the test pass.
4. Refactor without changing behavior.
5. Re-run all affected tests.

Critical paths MUST have integration tests.

### III. Go Coding Standard (NON-NEGOTIABLE)

All Go code MUST follow the `qi-lore-go-style` skill
(`~/.config/opencode/skills/qi-lore-go-style`), which takes precedence over the
Uber Go Style Guide wherever they disagree. See that skill for the full rules.

### IV. Simplicity

Start simple (YAGNI). Justify complexity; prefer the smallest correct change.

### V. Observability

Text I/O for debuggability; structured logging where it matters.

### VI. Versioning & Breaking Changes

Semantic Versioning. Pre-1.0: a backward-compatible fix or documentation change
is a patch; a new or changed capability is a minor. Breaking changes MUST be
called out explicitly.

### VII. Documentation

Every module documents itself; public APIs document ownership, concurrency
safety, and lifecycle expectations. Prefer references to skills over duplicated
prose.

### VIII. Task Iteration Protocol (MANDATORY)

All agents MUST obey the Task Iteration Protocol defined in the
`qi-iteration-protocol` skill: one task per iteration, a concise report, then
stop and wait for the user. Do not begin the next task or open a pull request on
your own initiative.

### IX. Git Policy (MANDATORY)

All git and GitHub operations MUST follow the `qi-git-policy` skill. In
particular, pull requests MUST follow its **Pull requests** section (the PR
format). Feature/fix branches target `dev`; only the `dev` → `main` integration
PR may merge into `main`.

## Security Requirements

- Never commit or expose secrets (`.env*`, `*.key`, `*.pem`, credentials).
- Validate at boundaries; fail fast; make illegal states unrepresentable.

## Development Workflow

- Tests → format → vet → lint must pass before work is accepted.
- Reviews verify compliance with this constitution.

## Governance

This constitution supersedes all other practices. Amendments require
documentation, approval, and a migration note. Any pull request or review MUST
verify compliance with it. Complexity must be justified.

**Version**: 1.0.1 | **Ratified**: 2026-12-02 | **Last Amended**: 2026-12-02

# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.2] - 2026-12-05

### Changed

- Made the README code samples compile against the real API and aligned the
  optimizer-scope, render-report and extensibility claims with the code. Added
  `example_test.go` with two runnable, output-pinned Examples: the end-to-end
  build -> `loss.Composite.Eval` -> `openai.Render` flow and a
  response-conditioned schema-scoring example. Documentation and tests only;
  no production source changed.

## [0.1.1] - 2026-12-03

### Changed

- Raised statement test coverage from 69.4% to 99.4%, adding white-box tests
  for the `render` package (0% to 100%) and table-driven tests in `output`,
  `constraints`, `loss` and `optimize/greedy`. Test-only; no production source
  changed.

## [0.1.0] - 2026-12-03

### Added

- A typed, measurable, and optimizable prompt record: `prompt.Prompt` composes
  `task`, `context`, `frame`, `audience`, `style`, `tone`, `constraints`,
  `output`, `examples` (including anti-examples), `reasoning`, `fallback`,
  `generation`, and identifying metadata.
- Continuous `style` and `tone` vectors over named axes, with cosine and
  Euclidean `Distance` and axis `Normalize`.
- A `measure` projection for every component, composed into a single weighted
  `loss.Composite` objective with regularizers.
- A provider-agnostic `render.Renderer` interface with OpenAI-style
  (`render/openai`) and Anthropic-style (`render/anthro`) adapters, and a
  `RenderReport` that names every component an adapter did not project.
- A provider-agnostic `judge.Judge` interface with a deterministic `Stub`.
- An `optimize.Optimizer` interface with a reference `optimize/greedy`
  hill-climb.
- JSON-Schema (subset) validation and structural distance in `output`.
- Module-level godoc documenting the mathematical formulation (root `doc.go`).
- A GitHub Actions Go quality-gate workflow and a developer `Makefile`.

[Unreleased]: https://github.com/qi-lore/qi-prompt/compare/v0.1.2...HEAD
[0.1.2]: https://github.com/qi-lore/qi-prompt/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/qi-lore/qi-prompt/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/qi-lore/qi-prompt/releases/tag/v0.1.0

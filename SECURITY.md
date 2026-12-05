# Security Policy

## Supported versions

qi-prompt is pre-1.0. Security fixes are applied to the latest released line and
to the `dev` integration branch.

| Version | Supported |
| :--- | :--- |
| latest release (v0.1.x) | ✅ |
| `dev` | ✅ |
| older releases | ❌ |

## Reporting a vulnerability

Do **not** open a public issue for a security problem. Report it privately through
GitHub's [private vulnerability reporting](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability)
("Report a vulnerability" under the repository's **Security** tab), or by
contacting the maintainers listed on the repository profile.

Please include:

- a description of the issue and its impact,
- a minimal reproduction (a failing test or a small Go program),
- the affected version or commit,
- any suggested fix.

We aim to acknowledge a report within 5 working days and to provide a remediation
timeline after triage.

## Scope

qi-prompt is a **pure Go library** with an intentionally small attack surface:

- **Standard library only** — no third-party dependency is imported in the runtime
  path (there is no `go.sum`), so there is no dependency-supply-chain surface.
- **No network I/O and no model calls** — the library never hosts, proxies or
  contacts an LLM and imports no provider SDK. Adapters that do (a `Renderer`, a
  `Judge`, or a caller-supplied `LanguageModel`) are provided by the caller and
  are out of scope for this repository.
- **No secrets** — the library stores no credentials and reads no environment
  variables; all configuration is explicit data.
- **Deterministic evaluation** — evaluation is a pure function of its inputs; the
  library consults neither the wall clock, randomness nor I/O.

In scope: memory-safety and correctness defects in parsing and validation (for
example the in-repo JSON-Schema subset in `output`), denial of service via
pathological inputs (unbounded recursion or allocation in schema validation or
vector maths), and any accidental secret exposure.

Out of scope: vulnerabilities in a caller-supplied adapter (provider SDKs,
network clients, custom judges or optimizers), and misuse of the library outside
its documented contracts.

## Disclosure

We follow coordinated disclosure: we will credit reporters who wish to be named
and publish an advisory once a fix is available.

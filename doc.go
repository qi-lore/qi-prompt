// Package qiprompt is a provider-agnostic Go library that models a prompt as a
// typed, measurable and optimizable record.
//
// A prompt is not a string. It is a value built from individually typed
// components — task, context, frame, audience, style, tone, constraints,
// output specification, examples, anti-examples, reasoning, fallback and
// generation parameters — each of which is independently measurable through a
// Measure projection. Rendering to a provider's wire format (OpenAI, Anthropic
// and others) is a projection of that value, never the source of truth. The
// library exposes provider-agnostic Renderer, Optimizer and Judge interfaces so
// that a prompt can be scored, compared and optimized without committing to any
// particular vendor.
//
// # The ideal prompt as a typed record
//
// A prompt is the record
//
//	P = (T, C, F, A, S, K, 𝒦, O, ℰ, 𝒩, R, B, Θ)
//
// where:
//
//   - T — task (category plus parameters),
//   - C = {(fᵢ, wᵢ)}ᵢ₌₁ⁿ — weighted context facts,
//   - F — frame (mode plus inference rules),
//   - A — audience profile,
//   - S ∈ [0,1]ᵈ — style vector,
//   - K ∈ ∏ⱼ Rⱼ — tone vector with per-axis ranges,
//   - 𝒦 = {k₁, …, kₘ} — constraint predicates kⱼ : Σ* → {0,1},
//   - O — output specification (schema / grammar / size),
//   - ℰ = {(eᵢⁱⁿ, eᵢᵒᵘᵗ)} — examples,
//   - 𝒩 = {nⱼ} — anti-examples,
//   - R ∈ {0,1,2,3} — reasoning level (None, Brief, Full, Tree),
//   - B — fallback policy,
//   - Θ = (τ, p, k, φ_f, φ_p, L, stop) — generation parameters.
//
// Each component keeps its natural Go shape: categorical plus map for task,
// a set of weighted facts for context, a rule set for frame, a vector plus
// categorical for audience, continuous vectors for style and tone, a set of
// boolean predicates for constraints, a structural schema/grammar for the
// output, sets of pairs and anti-patterns for examples and anti-examples, an
// ordinal for reasoning, a policy for fallback, and scalars for generation.
//
// # Component-level losses
//
// For a candidate response y and a reference prompt P*, each component
// contributes a commensurable scalar loss:
//
//	L_T = 1{intent(y) ≠ T.Intent}
//	L_C = 1 − Sufficiency(C | T)
//	L_F = 1{F.mode ≠ F*.mode}
//	L_A = ‖A − A*‖₂  on shared axes
//	L_S = dist(S, S*)   (cosine or L2)
//	L_K = dist(K, K*)
//	L_𝒦 = (1/m) Σⱼ 1{¬kⱼ(y)}
//	L_O = struct_dist(O, y) ∈ [0,1]
//	L_ℰ = 1 − Coverage(ℰ, ℰ*)
//	L_𝒩 = 1 − Coverage(𝒩, 𝒩*)
//	L_R = |R − R*| / 3
//	L_B = 1{B ≠ B*}
//	L_Θ = regression on Θ   (optional, e.g. |τ − τ*|)
//
// The registry measures cover the twelve prompt-versus-reference components
// (task, context, frame, audience, style, tone, output, examples, negative,
// reasoning, fallback, generation); two response-conditioned terms are wired
// alongside them: the format loss L_O (struct_dist) and the constraint loss
// L_𝒦.
//
// # Composite loss
//
// The component losses are combined into a single weighted objective:
//
//	L(P) = Σᵢ wᵢ·Lᵢ(P, P*) + λ·Ω(P)
//
// where the index set is i ∈ {T, C, F, A, S, K, 𝒦, O, ℰ, 𝒩, R, B, Θ}, the
// weights are wᵢ ≥ 0, and Ω(P) is a regularizer that penalizes length,
// redundancy or schema complexity, e.g.
//
//	Ω(P) = α·tokens(P) + β·|𝒦| + γ·|ℰ|
//
// with |𝒦| and |ℰ| read from the prompt's own constraint and example sets.
//
// # The optimization problem
//
// The ideal prompt minimizes the composite loss subject to hard constraints:
//
//	P* = arg min_{P ∈ 𝒫} L(P)   s.t.   H(P) = ⊤
//
// where H(P) must hold regardless of the weights:
//
//   - 𝒦 contains at least one constraint per non-negotiable policy;
//   - O.Format is renderable by the target provider;
//   - R = Full is not combined with Θ.max_tokens below the required threshold;
//   - B is non-empty when the task is open-domain.
//
// The ideal prompt is therefore the typed record P minimizing L(P) subject to
// H, where every component is represented in its natural type and every
// measurable component contributes a commensurable scalar projection.
//
// # Style and tone as vectors
//
// Style and tone are continuous vectors, so their loss is a vector distance.
// For a target style profile S* the cosine form is
//
//	L_S(S) = 1 − (S · S*) / (‖S‖ · ‖S*‖) ∈ [0, 2]
//
// with the Euclidean distance ‖S − S*‖₂ as the alternative. The axes are
// interpretable: axis a means "how much formality", and so on.
//
// Every value in this library is a pure, deterministic function of its inputs:
// evaluation never consults the wall clock, randomness or I/O, so results are
// reproducible run to run and safe for concurrent use.
package qiprompt

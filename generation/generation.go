// Package generation models the generation component of a prompt: the explicit
// decoding parameters (Θ) that steer how the model samples its answer.
//
// GenerationParams holds the continuous scalars — Temperature, TopP, TopK,
// FrequencyPenalty and PresencePenalty — alongside the discrete MaxTokens cap
// and the Stop sequences that end generation. Making these parameters explicit
// fields rather than implicit environment variables keeps a prompt's behaviour
// versioned and reproducible (P5). Every field carries a JSON tag, so a
// GenerationParams persists and reloads without loss (FR-11).
//
// GenerationParams is a value type. It is safe for concurrent reads as long as
// its Stop slice is not mutated after construction.
package generation

// GenerationParams is the generation component of a prompt: the explicit
// sampling parameters (Θ) that steer how the model produces its answer.
type GenerationParams struct {
	// Temperature scales the randomness of sampling: 0 is greedy and
	// deterministic, higher values are more exploratory.
	Temperature float64 `json:"temperature"`
	// TopP is the nucleus-sampling threshold in [0,1]: the smallest set of
	// tokens whose cumulative probability reaches TopP.
	TopP float64 `json:"top_p"`
	// TopK limits sampling to the K most likely tokens. It is a float64 to match
	// the spec's parameter record (§3.2) exactly.
	TopK float64 `json:"top_k"`
	// FrequencyPenalty scales a penalty on tokens by how often they have already
	// appeared, in [-2,2].
	FrequencyPenalty float64 `json:"frequency_penalty"`
	// PresencePenalty scales a flat penalty on tokens that have already
	// appeared, in [-2,2].
	PresencePenalty float64 `json:"presence_penalty"`
	// MaxTokens caps the number of tokens in the generated answer.
	MaxTokens int `json:"max_tokens"`
	// Stop are the sequences at which generation halts. The slice must not be
	// mutated after the GenerationParams is shared.
	Stop []string `json:"stop"`
}

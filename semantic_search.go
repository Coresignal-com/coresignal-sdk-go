package coresignal

// SemanticSearchResult is the body of a semantic search response.
type SemanticSearchResult struct {
	// Metadata says what semantic search did to the query.
	Metadata *SemanticSearchMetadata `json:"metadata,omitempty"`
	// Results holds the IDs of the matching records.
	Results []int64 `json:"results,omitempty"`
}

// SemanticSearchMetadata says what semantic search did to the query.
type SemanticSearchMetadata struct {
	// Threshold is the minimum confidence score a synonym needed.
	Threshold *float64 `json:"threshold,omitempty"`
	// SynonymsInjected lists the synonyms that were added.
	SynonymsInjected []InjectedSynonym `json:"synonyms_injected,omitempty"`
}

// InjectedSynonym is a synonym that semantic search added to the query.
type InjectedSynonym struct {
	// Field is the field the synonym was added to.
	Field *string `json:"field,omitempty"`
	// Original is the term in the query.
	Original *string `json:"original,omitempty"`
	// Synonym is the synonym that was added.
	Synonym *string `json:"synonym,omitempty"`
	// Score is how confident the match is, from 0 to 1.
	Score *float64 `json:"score,omitempty"`
	// Boosted is whether the score was boosted.
	Boosted *bool `json:"boosted,omitempty"`
}

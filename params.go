package coresignal

// SearchESDSLParams holds the parameters of a search with an Elasticsearch Query DSL query. A nil *SearchESDSLParams
// sends none.
type SearchESDSLParams struct {
	// Sort lists the fields to sort by, for example "_score" or "id".
	Sort []string `json:"sort,omitempty"`
	// ItemsPerPage is how many IDs to return per page, from 1 to 1000.
	ItemsPerPage *int `url:"items_per_page"`
	// After is the cursor for the next page, from NextPageAfter of the previous response.
	After *string `url:"after"`
}

// SearchESDSLPreviewParams holds the parameters of a search preview with an Elasticsearch Query DSL query. A nil
// *SearchESDSLPreviewParams sends none.
type SearchESDSLPreviewParams struct {
	// Sort lists the fields to sort by, for example "_score" or "id".
	Sort []string `json:"sort,omitempty"`
	// Page is the page to return, from 1 to 50.
	Page *int `url:"page"`
	// Snapshot set to true on page 1 keeps later pages consistent; the response then carries a SnapshotToken.
	Snapshot *bool `url:"snapshot"`
	// SnapshotToken is the token from a previous response, to page through the same results.
	SnapshotToken *string `url:"snapshot_token"`
}

// SearchFilterParams holds the parameters of a search with field filters. A nil *SearchFilterParams sends none.
type SearchFilterParams struct {
	// ItemsPerPage is how many IDs to return per page, from 1 to 1000.
	ItemsPerPage *int `url:"items_per_page"`
	// After is the cursor for the next page, from NextPageAfter of the previous response.
	After *string `url:"after"`
	// Sort is the field to sort by, such as "id" or "last_updated".
	Sort *string `url:"sort"`
}

// SearchFilterPreviewParams holds the parameters of a search preview with field filters. A nil
// *SearchFilterPreviewParams sends none.
type SearchFilterPreviewParams struct {
	// Page is the page to return, from 1 to 50.
	Page *int `url:"page"`
	// Snapshot set to true on page 1 keeps later pages consistent; the response then carries a SnapshotToken.
	Snapshot *bool `url:"snapshot"`
	// SnapshotToken is the token from a previous response, to page through the same results.
	SnapshotToken *string `url:"snapshot_token"`
}

// SemanticSearchESDSLParams holds the parameters of a semantic search with an Elasticsearch Query DSL query. A nil
// *SemanticSearchESDSLParams sends none.
type SemanticSearchESDSLParams struct {
	// Sort lists the fields to sort by, for example "_score" or "id".
	Sort []string `json:"sort,omitempty"`
	// ItemsPerPage is how many IDs to return per page, from 1 to 1000.
	ItemsPerPage *int `url:"items_per_page"`
	// After is the cursor for the next page, from NextPageAfter of the previous response.
	After *string `url:"after"`
	// Threshold is the minimum confidence score, from 0 to 1, for a synonym to be added. Keep it the same on every
	// page.
	Threshold *float64 `url:"threshold"`
	// Boost is the score boost, from 0 to 1, added to a synonym's confidence when its seniority level matches the
	// original phrase. Keep it the same on every page.
	Boost *float64 `url:"boost"`
}

// IterSearchESDSLPreviewParams holds the parameters of a preview search that pages by itself. A nil
// *IterSearchESDSLPreviewParams sends no sort and requests up to 50 pages.
type IterSearchESDSLPreviewParams struct {
	// Sort lists the fields to sort by, for example "_score" or "id".
	Sort []string
	// MaxPages is the most pages to request, from 1 to 50. Up to 50 pages are requested when it is nil.
	MaxPages *int
}

// IterSearchFilterPreviewParams holds the parameters of a preview search by filters that pages by itself. A nil
// *IterSearchFilterPreviewParams requests up to 50 pages.
type IterSearchFilterPreviewParams struct {
	// MaxPages is the most pages to request, from 1 to 50. Up to 50 pages are requested when it is nil.
	MaxPages *int
}

// BulkCollectIDsParams holds the parameters of a Bulk Collect request by IDs. A nil *BulkCollectIDsParams sends none.
type BulkCollectIDsParams struct {
	// WebhookURL is a URL to get notified at when the data request is ready.
	WebhookURL *string
}

// BulkCollectESDSLParams holds the parameters of a Bulk Collect request with an Elasticsearch Query DSL query. A nil
// *BulkCollectESDSLParams sends none.
type BulkCollectESDSLParams struct {
	// Limit is the most records to collect, up to 10,000. Every match is collected when it is nil.
	Limit *int
	// WebhookURL is a URL to get notified at when the data request is ready.
	WebhookURL *string
}

type esDSLBody struct {
	Query map[string]any `json:"query"`
	Sort  []string       `json:"sort,omitempty"`
}

func esDSL(query map[string]any, sort []string) ([]byte, error) {
	if query == nil {
		return nil, invalidArgument("the query must not be nil")
	}
	return jsonBody(esDSLBody{Query: query, Sort: sort})
}

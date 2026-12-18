package coresignal

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"
)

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

// PostCollectParams holds the query parameters of Collect of CompanyPost and EmployeePost. A nil *PostCollectParams
// sends none.
type PostCollectParams struct {
	// Fields lists the fields to return. All fields are returned when it is empty.
	Fields []string `url:"fields"`
}

// PostCollectManyParams holds the parameters of CollectMany of CompanyPost and EmployeePost. A nil
// *PostCollectManyParams returns all fields and sets no credit limit.
type PostCollectManyParams struct {
	// Fields lists the fields to return for each post. All fields are returned when it is empty.
	Fields []string
	// MaxCredits is the most credits the run may be charged, added up from the x-credits-charged header of each
	// collect. The run stops before a collect that would go over it, judged by the charge of the last collect, and
	// returns a *CreditLimitError as StoppedBy. The first collect is always sent. Nil sets no limit.
	MaxCredits *int
}

func (p *PostCollectManyParams) parts() (*PostCollectParams, *int) {
	if p == nil {
		return nil, nil
	}
	return &PostCollectParams{Fields: p.Fields}, p.MaxCredits
}

// PostSearchAndCollectParams holds the settings of a Posts SearchAndCollect or SearchFilterAndCollect run, such as
// CompanyPost.SearchAndCollect. A nil *PostSearchAndCollectParams sends up to 5 requests per second, returns every
// field, sets no credit limit and starts a new search.
type PostSearchAndCollectParams struct {
	// RequestsPerSecond is the most requests to send per second, searches and collects together. Set it to your plan's
	// rate limit. It is 5 when nil.
	RequestsPerSecond *float64
	// MaxCredits is the most credits the run may be charged, added up from the x-credits-charged header of each
	// collect. The run stops before a collect that would go over it, judged by the charge of the last collect, and
	// returns a *CreditLimitError as StoppedBy. The first collect is always sent. Nil sets no limit.
	MaxCredits *int
	// Fields lists the fields to return for each post. All fields are returned when it is empty.
	Fields []string
	// Resume is the Resume of an earlier result, to carry on where that run stopped. Pass the same query or filters
	// and sort as that run. A nil Resume starts a new search.
	Resume *PostSearchAndCollectResume
}

func (p *PostSearchAndCollectParams) parts() (*PostCollectParams, collectSettings[string]) {
	if p == nil {
		return nil, collectSettings[string]{}
	}
	return &PostCollectParams{Fields: p.Fields},
		collectSettings[string]{requestsPerSecond: p.RequestsPerSecond, maxCredits: p.MaxCredits, resume: p.Resume}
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

// IterBulkCollectIDsParams holds the settings of a Bulk Collect in one call by IDs, such as
// CompanyMultiSource.IterBulkCollectIDs. A nil *IterBulkCollectIDsParams checks a request's files every 10 seconds for
// up to 30 minutes.
type IterBulkCollectIDsParams struct {
	// PollInterval is the time between two checks of a request's files. It is 10 seconds when nil.
	PollInterval *time.Duration
	// MaxWait is the time to wait for a request's files before giving up. It is 30 minutes when nil.
	MaxWait *time.Duration
	// OnProgress is called with a WaitProgress after each check that finds a request's files not ready yet, unless it
	// is nil. The time it takes counts toward MaxWait, which does not interrupt it. An error it returns ends the wait
	// and comes back wrapped with the request's ID, like any other error after the request started.
	OnProgress func(WaitProgress) error
}

// IterBulkCollectESDSLParams holds the parameters of a Bulk Collect in one call with an Elasticsearch Query DSL query,
// such as CompanyMultiSource.IterBulkCollectESDSL. A nil *IterBulkCollectESDSLParams collects every match and checks
// the request's files every 10 seconds for up to 30 minutes.
type IterBulkCollectESDSLParams struct {
	// Limit is the most records to collect, up to 10,000. Every match is collected when it is nil.
	Limit *int
	// PollInterval is the time between two checks of the request's files. It is 10 seconds when nil.
	PollInterval *time.Duration
	// MaxWait is the time to wait for the request's files before giving up. It is 30 minutes when nil.
	MaxWait *time.Duration
	// OnProgress is called with a WaitProgress after each check that finds the request's files not ready yet, unless
	// it is nil. The time it takes counts toward MaxWait, which does not interrupt it. An error it returns ends the
	// wait and comes back wrapped with the request's ID, like any other error after the request started.
	OnProgress func(WaitProgress) error
}

type esDSLBody struct {
	Query map[string]any `json:"query"`
	Sort  []string       `json:"sort,omitempty"`
}

func checkedQuery(query map[string]any) error {
	if query == nil {
		return invalidArgument("the query must not be nil")
	}
	if _, wrapped := query["query"]; wrapped {
		return invalidArgument(`the query has a top-level "query" key: pass the query inside it, the value of ` +
			`that key, not the whole request body; a "sort" in that body goes in the sort parameter of the search ` +
			`functions`)
	}
	return nil
}

const (
	maxQueryBytes  = 15_000
	minPlainNumber = 1e-5
	maxPlainNumber = 1e16
)

const (
	recordsByIDs = "; to get records by their IDs, use CollectManyByID, or BulkCollectIDs for a long list"
	postsByIDs   = "; to get posts by their IDs, use CollectMany"
)

func searchedQuery(query map[string]any) error {
	return checkedQuerySize(query, recordsByIDs)
}

func checkedQuerySize(query map[string]any, byIDs string) error {
	if err := checkedQuery(query); err != nil {
		return err
	}
	body, err := jsonBody(query)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var parsed any
	if err := decoder.Decode(&parsed); err != nil {
		return invalidArgument("the query cannot be read back as JSON: " + err.Error())
	}
	canonical, err := jsonBody(parsed)
	if err != nil {
		return err
	}
	size := apiQuerySize(canonical) + numberSizeDifference(parsed)
	if size <= maxQueryBytes {
		return nil
	}
	limit := thousands(maxQueryBytes)
	message := "the query is too long: " + thousands(size) + " bytes as compact UTF-8 JSON, over " + limit +
		"; the API limits a query to " + limit + " characters, and a character outside ASCII counts as two to four"
	if idListSize(parsed)*2 > size {
		message += byIDs
	}
	return invalidArgument(message)
}

func apiQuerySize(body []byte) int {
	size := len(body)
	for index := 0; index < len(body); index++ {
		if body[index] != '\\' {
			continue
		}
		escape := body[index+1:]
		if bytes.HasPrefix(escape, []byte("u2028")) || bytes.HasPrefix(escape, []byte("u2029")) {
			size -= len(`\u2028`) - len("\u2028")
		}
		index++
	}
	return size
}

func numberSizeDifference(value any) int {
	difference := 0
	switch typed := value.(type) {
	case json.Number:
		text := string(typed)
		if text == "-0" {
			difference = len("0") - len(text)
		} else if number, err := typed.Float64(); err == nil && strings.ContainsAny(text, ".eE") {
			difference = len(apiFloat(number)) - len(text)
		}
	case map[string]any:
		for _, item := range typed {
			difference += numberSizeDifference(item)
		}
	case []any:
		for _, item := range typed {
			difference += numberSizeDifference(item)
		}
	}
	return difference
}

func apiFloat(number float64) string {
	if size := math.Abs(number); number == 0 || (size >= minPlainNumber && size < maxPlainNumber) {
		text := strconv.FormatFloat(number, 'f', -1, 64)
		if !strings.Contains(text, ".") {
			text += ".0"
		}
		return text
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(number, 'e', -1, 64), "e")
	return mantissa + "e" + exponent[:1] + strings.TrimLeft(exponent[1:], "0")
}

func thousands(number int) string {
	text := strconv.Itoa(number)
	for index := len(text) - 3; index > 0; index -= 3 {
		text = text[:index] + "," + text[index:]
	}
	return text
}

func idListSize(value any) int {
	size := 0
	switch typed := value.(type) {
	case map[string]any:
		if terms, isObject := typed["terms"].(map[string]any); isObject {
			if ids, onID := terms["id"]; onID {
				if encoded, err := jsonBody(ids); err == nil {
					size += len(encoded)
				}
			}
		}
		for _, item := range typed {
			size += idListSize(item)
		}
	case []any:
		for _, item := range typed {
			size += idListSize(item)
		}
	}
	return size
}

func esDSL(query map[string]any, sort []string) ([]byte, error) {
	return checkedESDSL(query, sort, recordsByIDs)
}

func checkedESDSL(query map[string]any, sort []string, byIDs string) ([]byte, error) {
	if err := checkedQuerySize(query, byIDs); err != nil {
		return nil, err
	}
	return jsonBody(esDSLBody{Query: query, Sort: sort})
}

package coresignal

import (
	"context"
	"fmt"
	"iter"
)

// CompanyMultiSource holds the functions of Multi-source Company Data, one per endpoint. Use it as
// Client.CompanyMultiSource.
//
// A parameter left nil is not sent, so the API's own default applies. In the filters of SearchFilter and
// SearchFilterPreview, a filter set with Null finds the companies that have no value for it; exclude_ filters do not
// accept null. The Data of a record holds the fields MultiSourceCompanyResponseModel knows; Body has the whole record
// as the API sent it, with any field added since.
type CompanyMultiSource struct {
	dataset dataset[MultiSourceCompanyResponseModel, MultiSourceCompanyPreview, CompanyCollectParams]
}

// Format prints only the group's name, so printing it with any fmt verb never shows the API key.
func (CompanyMultiSource) Format(state fmt.State, _ rune) {
	_, _ = fmt.Fprint(state, "coresignal.CompanyMultiSource")
}

// CompanyCollectParams holds the query parameters of CollectByID, Collect, EnrichByWebsite and EnrichBySocialURL. A
// nil *CompanyCollectParams sends none.
type CompanyCollectParams struct {
	// Fields lists the fields to return. All fields are returned when it is empty.
	Fields []string `url:"fields"`
	// Bundle lists the bundles of fields to return and be charged for. The whole record is returned when it is empty.
	Bundle []MultiSourceCompanyBundle `url:"bundle"`
}

// CollectByID gets one company record by its numeric ID.
//
// The error wraps ErrInvalidArgument when id is negative, and is a *NotFoundError when no company has this ID.
func (m *CompanyMultiSource) CollectByID(
	ctx context.Context, id int64, params *CompanyCollectParams, options ...RequestOption,
) (*Response[MultiSourceCompanyResponseModel], error) {
	return m.dataset.collectByID(ctx, id, params, options)
}

// Collect gets one company record by its profile URL, its shorthand name (the last part of that URL) or its ID
// written as text. A # fragment in the URL is ignored.
//
// The error wraps ErrInvalidArgument when company is empty or has a . or .. path segment, and is a *NotFoundError when
// no company matches.
func (m *CompanyMultiSource) Collect(
	ctx context.Context, company string, params *CompanyCollectParams, options ...RequestOption,
) (*Response[MultiSourceCompanyResponseModel], error) {
	return m.dataset.collect(ctx, company, params, options)
}

// EnrichByWebsite finds one company record by its website, as a full URL or a domain. Spaces around it are removed.
//
// The error wraps ErrInvalidArgument when website is blank, and is a *NotFoundError when no company matches.
func (m *CompanyMultiSource) EnrichByWebsite(
	ctx context.Context, website string, params *CompanyCollectParams, options ...RequestOption,
) (*Response[MultiSourceCompanyResponseModel], error) {
	return m.dataset.enrich(ctx, "website", website, params, options)
}

// EnrichBySocialURL finds one company record by a full URL of its social media profile. Spaces around it are removed.
//
// The error wraps ErrInvalidArgument when socialURL is blank, and is a *NotFoundError when no company matches.
func (m *CompanyMultiSource) EnrichBySocialURL(
	ctx context.Context, socialURL string, params *CompanyCollectParams, options ...RequestOption,
) (*Response[MultiSourceCompanyResponseModel], error) {
	return m.dataset.enrich(ctx, "social_url", socialURL, params, options)
}

// SearchESDSL searches companies with an Elasticsearch Query DSL query and returns the IDs of the matches, one page
// per call.
//
// NextPageAfter of the response is the cursor for the next page, or nil on the last page, and TotalResults counts all
// matches. The error wraps ErrInvalidArgument when query is nil, has a top-level "query" key, is longer than 15,000
// bytes as compact UTF-8 JSON or cannot be written as JSON.
func (m *CompanyMultiSource) SearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption,
) (*Response[[]int64], error) {
	return m.dataset.searchESDSL(ctx, query, params, options)
}

// SearchESDSLPreview searches companies with an Elasticsearch Query DSL query and returns a short preview of each
// match, one page per call.
//
// The error wraps ErrInvalidArgument when query is nil, has a top-level "query" key, is longer than 15,000 bytes as
// compact UTF-8 JSON or cannot be written as JSON.
func (m *CompanyMultiSource) SearchESDSLPreview(
	ctx context.Context, query map[string]any, params *SearchESDSLPreviewParams, options ...RequestOption,
) (*Response[[]MultiSourceCompanyPreview], error) {
	return m.dataset.searchESDSLPreview(ctx, query, params, options)
}

// SearchFilter searches companies by field filters and returns the IDs of the matches, one page per call.
//
// Set the filters to search by, such as HQCountryISO2: Value("US"); the filters left unset are not sent.
// NextPageAfter of the response is the cursor for the next page, or nil on the last page, and TotalResults counts all
// matches. The error wraps ErrInvalidArgument when a filter cannot be written as JSON, such as a number that is not
// finite.
func (m *CompanyMultiSource) SearchFilter(
	ctx context.Context, filters MultiSourceCompanyFilters, params *SearchFilterParams, options ...RequestOption,
) (*Response[[]int64], error) {
	return m.dataset.searchFilter(ctx, filters, params, options)
}

// SearchFilterPreview searches companies by field filters and returns a short preview of each match, one page per
// call.
//
// Set the filters to search by, such as HQCountryISO2: Value("US"); the filters left unset are not sent. The error
// wraps ErrInvalidArgument when a filter cannot be written as JSON, such as a number that is not finite.
func (m *CompanyMultiSource) SearchFilterPreview(
	ctx context.Context, filters MultiSourceCompanyFilters, params *SearchFilterPreviewParams, options ...RequestOption,
) (*Response[[]MultiSourceCompanyPreview], error) {
	return m.dataset.searchFilterPreview(ctx, filters, params, options)
}

// SemanticSearchESDSL searches companies with an Elasticsearch Query DSL query, with synonyms added to some of its
// phrases, and returns the IDs of the matches, one page per call.
//
// Synonyms are injected only into a match_phrase on the field itself, for the fields
// active_job_postings.job_posting_title, business_areas and offerings. Every other part of the query runs unchanged.
// Synonyms for business_areas and offerings score lower, so those queries usually need a lower Threshold, and Boost
// applies to active_job_postings.job_posting_title only. Data holds the IDs under Results and the synonyms that were
// added under Metadata. The error wraps ErrInvalidArgument when query is nil, has a top-level "query" key, is longer
// than 15,000 bytes as compact UTF-8 JSON or cannot be written as JSON, or when Threshold or Boost is not a finite
// number.
func (m *CompanyMultiSource) SemanticSearchESDSL(
	ctx context.Context, query map[string]any, params *SemanticSearchESDSLParams, options ...RequestOption,
) (*Response[SemanticSearchResult], error) {
	return m.dataset.semanticSearchESDSL(ctx, query, params, options)
}

// CompanySearchAndCollectParams holds the parameters of SearchAndCollect and SearchFilterAndCollect. A nil
// *CompanySearchAndCollectParams returns all fields, spaces the requests to 5 per second and sets no credit limit.
type CompanySearchAndCollectParams struct {
	// RequestsPerSecond is the most requests to send per second, searches and collects together. Set it to your plan's
	// rate limit. It is 5 when nil.
	RequestsPerSecond *float64
	// MaxCredits is the most credits the run may be charged, added up from the x-credits-charged header of each
	// collect. The run stops before a collect that would go over it, judged by the charge of the last collect, and
	// returns a *CreditLimitError as StoppedBy. The first collect is always sent. Nil sets no limit.
	MaxCredits *int
	// Fields lists the fields to return for each record. All fields are returned when it is empty.
	Fields []string
	// Bundle lists the bundles of fields to return and be charged for, as in CollectByID.
	Bundle []MultiSourceCompanyBundle
	// Resume is the Resume of an earlier result, to carry on where that run stopped. Pass the same query or filters
	// and sort as that run. A nil Resume starts a new search.
	Resume *SearchAndCollectResume
}

func (p *CompanySearchAndCollectParams) parts() (*CompanyCollectParams, collectSettings[int64]) {
	if p == nil {
		return nil, collectSettings[int64]{}
	}
	return &CompanyCollectParams{Fields: p.Fields, Bundle: p.Bundle},
		collectSettings[int64]{requestsPerSecond: p.RequestsPerSecond, maxCredits: p.MaxCredits, resume: p.Resume}
}

// IterSearchESDSL searches companies with an Elasticsearch Query DSL query and goes through the IDs of every match,
// page by page, in a range loop: for id, err := range client.CompanyMultiSource.IterSearchESDSL(ctx, query, nil).
//
// Each page is one SearchESDSL request with params. The next request continues from the previous page's
// NextPageAfter, until the API sends no cursor, an empty page or the cursor it was given; params.After sets the cursor
// to start from. A request is sent only when the loop needs its page, so leaving the loop sends no more. A page that
// fails gives its error after the IDs of the pages before it, and ends the loop. Each loop starts again from the first
// page.
func (m *CompanyMultiSource) IterSearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption,
) iter.Seq2[int64, error] {
	return m.dataset.iterSearchESDSL(ctx, query, params, options)
}

// IterSearchESDSLPreview searches companies with an Elasticsearch Query DSL query and goes through a short preview of
// every match, page by page, in a range loop.
//
// Page 1 asks for a snapshot and later pages send its token, so every page comes from the same results. Paging stops
// after the page that reaches TotalResults, at an empty page, or after page 50 or params.MaxPages. Each loop starts
// again from page 1 and requests its pages again, and each preview page is charged. The loop gives an error wrapping
// ErrInvalidArgument, before any request, when MaxPages is not from 1 to 50.
func (m *CompanyMultiSource) IterSearchESDSLPreview(
	ctx context.Context, query map[string]any, params *IterSearchESDSLPreviewParams, options ...RequestOption,
) iter.Seq2[MultiSourceCompanyPreview, error] {
	return m.dataset.iterSearchESDSLPreview(ctx, query, params, options)
}

// IterSearchFilter searches companies by field filters and goes through the IDs of every match, page by page, in a
// range loop. It pages as IterSearchESDSL does, with SearchFilter requests.
func (m *CompanyMultiSource) IterSearchFilter(
	ctx context.Context, filters MultiSourceCompanyFilters, params *SearchFilterParams, options ...RequestOption,
) iter.Seq2[int64, error] {
	return m.dataset.iterSearchFilter(ctx, filters, params, options)
}

// IterSearchFilterPreview searches companies by field filters and goes through a short preview of every match, page by
// page, in a range loop. It pages as IterSearchESDSLPreview does, with SearchFilterPreview requests: each loop
// requests its pages again, and each preview page is charged.
func (m *CompanyMultiSource) IterSearchFilterPreview(
	ctx context.Context, filters MultiSourceCompanyFilters, params *IterSearchFilterPreviewParams,
	options ...RequestOption,
) iter.Seq2[MultiSourceCompanyPreview, error] {
	return m.dataset.iterSearchFilterPreview(ctx, filters, params, options)
}

// IterSemanticSearchESDSL searches companies with synonyms added, as SemanticSearchESDSL does, and goes through the IDs
// of every match, page by page, in a range loop. It pages as IterSearchESDSL does, with the same Threshold and Boost
// on every page. The synonyms that were added are in each page's Metadata, which SemanticSearchESDSL returns.
func (m *CompanyMultiSource) IterSemanticSearchESDSL(
	ctx context.Context, query map[string]any, params *SemanticSearchESDSLParams, options ...RequestOption,
) iter.Seq2[int64, error] {
	return m.dataset.iterSemanticSearchESDSL(ctx, query, params, options)
}

// CompanyCollectManyParams holds the parameters of CollectManyByID and CollectMany. A nil *CompanyCollectManyParams
// returns all fields and sets no credit limit.
type CompanyCollectManyParams struct {
	// Fields lists the fields to return for each record. All fields are returned when it is empty.
	Fields []string
	// Bundle lists the bundles of fields to return and be charged for, as in CollectByID.
	Bundle []MultiSourceCompanyBundle
	// MaxCredits is the most credits the run may be charged, added up from the x-credits-charged header of each
	// collect. The run stops before a collect that would go over it, judged by the charge of the last collect, and
	// returns a *CreditLimitError as StoppedBy. The first collect is always sent. Nil sets no limit.
	MaxCredits *int
}

func (p *CompanyCollectManyParams) parts() (*CompanyCollectParams, *int) {
	if p == nil {
		return nil, nil
	}
	return &CompanyCollectParams{Fields: p.Fields, Bundle: p.Bundle}, p.MaxCredits
}

// CollectManyByID collects many company records by their numeric IDs, one CollectByID request each, in the order
// given. Each ID is collected once, even when it is given more than once, and a negative ID is in Errors without a
// request. CollectManyResult says which errors stop the run.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used or MaxCredits is
// less than 1.
func (m *CompanyMultiSource) CollectManyByID(
	ctx context.Context, ids []int64, params *CompanyCollectManyParams, options ...RequestOption,
) (*CollectManyResult[int64, MultiSourceCompanyResponseModel], error) {
	collect, maxCredits := params.parts()
	return m.dataset.collectManyByID(ctx, ids, collect, maxCredits, options)
}

// CollectMany collects many company records by their profile URLs, shorthand names or IDs written as text, one Collect
// request each, in the order given. Keys that send the same request, such as a URL with and without a # fragment, are
// collected once, and a key Collect refuses, such as an empty one, is in Errors without a request.
// CollectManyResult says which errors stop the run.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used or MaxCredits is
// less than 1.
func (m *CompanyMultiSource) CollectMany(
	ctx context.Context, companies []string, params *CompanyCollectManyParams, options ...RequestOption,
) (*CollectManyResult[string, MultiSourceCompanyResponseModel], error) {
	collect, maxCredits := params.parts()
	return m.dataset.collectMany(ctx, companies, collect, maxCredits, options)
}

// SearchAndCollect searches companies with an Elasticsearch Query DSL query and collects each match's full record, in
// the order of sort, until it has maxRecords records.
//
// It pages through the IDs of the matches with SearchESDSL, sorted by sort, such as "_score" for the best matches
// first or "id", and collects them one CollectByID request each. Requests are spaced to params.RequestsPerSecond. A
// record that cannot be collected, such as one removed since the search, is in Errors and the next match is taken
// instead. An error that stops the run is in StoppedBy, with what was collected so far; pass Resume as params.Resume
// to carry on, from the records that failed last. A record whose request may have reached the API before the
// connection failed is in Errors instead, so a resumed run does not send it again. Each collected record is charged
// like CollectByID.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used, query is nil, has
// a top-level "query" key or its own sort, is longer than 15,000 bytes as compact UTF-8 JSON, sort is blank, maxRecords
// or MaxCredits is less than 1, RequestsPerSecond is not greater than 0, or Resume comes from another query or sort. It
// is a *RequestValidationError when the API does not accept the query, the sort or the params before any record was
// collected; later, that stops the run instead.
func (m *CompanyMultiSource) SearchAndCollect(
	ctx context.Context, query map[string]any, sort string, maxRecords int, params *CompanySearchAndCollectParams,
	options ...RequestOption,
) (*SearchAndCollectResult[MultiSourceCompanyResponseModel], error) {
	collect, settings := params.parts()
	return m.dataset.searchAndCollect(ctx, query, sort, maxRecords, collect, settings, options)
}

// SearchFilterAndCollect searches companies by field filters and collects each match's full record, in the order of
// sort, "id" or "last_updated", until it has maxRecords records. It works as SearchAndCollect does, with SearchFilter
// requests.
func (m *CompanyMultiSource) SearchFilterAndCollect(
	ctx context.Context, filters MultiSourceCompanyFilters, sort string, maxRecords int,
	params *CompanySearchAndCollectParams, options ...RequestOption,
) (*SearchAndCollectResult[MultiSourceCompanyResponseModel], error) {
	collect, settings := params.parts()
	return m.dataset.searchFilterAndCollect(ctx, filters, sort, maxRecords, collect, settings, options)
}

// BulkCollectIDs starts a Bulk Collect request for company records by ID, up to 10,000 in one request.
//
// The API prepares the records as files: pass the RequestID it returns to Client.DataRequests.WaitForFiles, then save
// each file with Client.DataRequests.Download. Each call starts a new request, which is charged even when the same IDs
// were sent before. The status is 201. The error wraps ErrInvalidArgument, before any request, when an ID is less than
// 1. It is a *PaymentRequiredError when the account does not have enough credits, and a *RequestValidationError when
// there are more than 10,000 IDs or an ID is given twice.
func (m *CompanyMultiSource) BulkCollectIDs(
	ctx context.Context, ids []int64, params *BulkCollectIDsParams, options ...RequestOption,
) (*Response[DataRequestCreated], error) {
	return m.dataset.bulkCollectIDs(ctx, ids, params, options)
}

// BulkCollectESDSL starts a Bulk Collect request for the companies an Elasticsearch Query DSL query matches.
//
// It takes the same query as SearchESDSL. The API prepares the matching records as files: pass the RequestID it returns
// to Client.DataRequests.WaitForFiles, then save each file with Client.DataRequests.Download. A request that matches
// more than 10,000 records fails, so set params.Limit for a broad query. The status is 201. The error wraps
// ErrInvalidArgument, before any request, when query is nil, has a top-level "query" key or cannot be written as JSON.
// It is a *PaymentRequiredError when the account does not have enough credits, and an *APIError with status 409 while
// an identical request, with the same query, Limit and WebhookURL, is still in progress; the same request sent after
// that one has finished starts a new request, which is charged again.
func (m *CompanyMultiSource) BulkCollectESDSL(
	ctx context.Context, query map[string]any, params *BulkCollectESDSLParams, options ...RequestOption,
) (*Response[DataRequestCreated], error) {
	return m.dataset.bulkCollectESDSL(ctx, query, params, options)
}

// IterBulkCollectIDs collects company records by their numeric IDs with Bulk Collect, and goes through them in a range
// loop: for company, err := range client.CompanyMultiSource.IterBulkCollectIDs(ctx, ids, nil).
//
// It does in one call what BulkCollectIDs and Client.DataRequests do in steps: it starts the request, waits for its
// files, downloads each file to a temporary file, deleted after, and gives the records in it, each as a BulkRecord:
// Data with the fields its type knows, and Body with the record exactly as the API sent it, with the same fields as
// CollectByID. Each ID is collected once, even when it is given more than once. More than 10,000 IDs are sent as
// several requests of up to 10,000, one after another: the next starts only once the loop has gone through the records
// of the one before, so leaving the loop early starts no more requests. Each request is charged when it starts, for the
// records it matches, and one that matched no records is skipped. Each range loop over the sequence starts the requests
// again, and they are charged again.
//
// The loop gives an error wrapping ErrInvalidArgument, before any request, when an ID is less than 1 or PollInterval or
// MaxWait is not greater than 0. Any other error ends the loop after the records of the requests before it: a
// *PaymentRequiredError when the account does not have enough credits for a request. When none of the requests matched
// any records, the error matches ErrNoRecords with errors.Is and wraps the API's *NotFoundError, so errors.As and
// errors.AsType with *NotFoundError match it. Once a request has started, its other errors name it, so
// Client.DataRequests can still wait for it and download its files, and wrap the error: ErrFilesNotReady when its files
// are not ready after MaxWait, a plain *NotFoundError when one of its files is not found, after the records before it,
// the context's error when ctx is done, or the error of a download.
func (m *CompanyMultiSource) IterBulkCollectIDs(
	ctx context.Context, ids []int64, params *IterBulkCollectIDsParams, options ...RequestOption,
) iter.Seq2[BulkRecord[MultiSourceCompanyResponseModel], error] {
	return m.dataset.iterBulkCollectIDs(ctx, ids, params, options)
}

// IterBulkCollectESDSL collects the companies an Elasticsearch Query DSL query matches with Bulk Collect, and goes
// through them in a range loop: for company, err := range client.CompanyMultiSource.IterBulkCollectESDSL(ctx, query,
// nil).
//
// It does in one call what BulkCollectESDSL and Client.DataRequests do in steps: it starts the request, waits for its
// files, downloads each file to a temporary file, deleted after, and gives the records in it, each as a BulkRecord:
// Data with the fields its type knows, and Body with the record exactly as the API sent it, with the same fields as
// CollectByID. The request is charged when it starts, for the records it matches. A request that matches more than
// 10,000 records fails, so set params.Limit for a broad query. Each range loop over the sequence starts the request
// again, and it is charged again.
//
// The loop gives an error wrapping ErrInvalidArgument, before any request, when query is nil, has a top-level "query"
// key or cannot be written as JSON, or PollInterval or MaxWait is not greater than 0. Any other error ends the loop: a
// *PaymentRequiredError when the account does not have enough credits, or an *APIError with status 409 while an
// identical request, with the same query and Limit, is still in progress. When the query matched no records, the error
// matches ErrNoRecords with errors.Is and wraps the API's *NotFoundError, so errors.As and errors.AsType with
// *NotFoundError match it. Once the request has started, its other errors name it, so Client.DataRequests can still
// wait for it and download its files, and wrap the error: a *RequestValidationError when it matched more than 10,000,
// ErrFilesNotReady when its files are not ready after MaxWait, a plain *NotFoundError when one of its files is not
// found, after the records before it, the context's error
// when ctx is done, or the error of a download.
func (m *CompanyMultiSource) IterBulkCollectESDSL(
	ctx context.Context, query map[string]any, params *IterBulkCollectESDSLParams, options ...RequestOption,
) iter.Seq2[BulkRecord[MultiSourceCompanyResponseModel], error] {
	return m.dataset.iterBulkCollectESDSL(ctx, query, params, options)
}

package coresignal

import (
	"context"
	"fmt"
	"iter"
)

// JobMultiSource holds the functions of Multi-source Jobs Data, one per endpoint. Use it as Client.JobMultiSource.
//
// A parameter left nil is not sent, so the API's own default applies. The Data of a record holds the fields
// MultiSourceJobResponseModel knows; Body has the whole record as the API sent it, with any field added since.
type JobMultiSource struct {
	dataset dataset[MultiSourceJobResponseModel, MultiSourceJobPreview, JobCollectParams]
}

// Format prints only the group's name, so printing it with any fmt verb never shows the API key.
func (JobMultiSource) Format(state fmt.State, _ rune) {
	_, _ = fmt.Fprint(state, "coresignal.JobMultiSource")
}

// JobCollectParams holds the query parameters of CollectByID. A nil *JobCollectParams sends none.
type JobCollectParams struct {
	// Fields lists the fields to return. All fields are returned when it is empty.
	Fields []string `url:"fields"`
}

// CollectByID gets one job record by its numeric ID. A job can be collected only by its ID.
//
// The error wraps ErrInvalidArgument when id is less than 1, and is a *NotFoundError when no job has this ID.
func (m *JobMultiSource) CollectByID(
	ctx context.Context, id int64, params *JobCollectParams, options ...RequestOption,
) (*Response[MultiSourceJobResponseModel], error) {
	if _, err := jobIDSegment(id); err != nil {
		return nil, err
	}
	return m.dataset.collectByID(ctx, id, params, options)
}

func jobIDSegment(id int64) (string, error) {
	if id < 1 {
		return "", invalidArgument("a job ID must be 1 or greater")
	}
	return idSegment(id)
}

// SearchESDSL searches jobs with an Elasticsearch Query DSL query and returns the IDs of the matches, one page per
// call.
//
// NextPageAfter of the response is the cursor for the next page, or nil on the last page, and TotalResults counts all
// matches. The error wraps ErrInvalidArgument when query is nil or cannot be written as JSON.
func (m *JobMultiSource) SearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption,
) (*Response[[]int64], error) {
	return m.dataset.searchESDSL(ctx, query, params, options)
}

// SearchESDSLPreview searches jobs with an Elasticsearch Query DSL query and returns a short preview of each match,
// one page per call.
//
// The error wraps ErrInvalidArgument when query is nil or cannot be written as JSON.
func (m *JobMultiSource) SearchESDSLPreview(
	ctx context.Context, query map[string]any, params *SearchESDSLPreviewParams, options ...RequestOption,
) (*Response[[]MultiSourceJobPreview], error) {
	return m.dataset.searchESDSLPreview(ctx, query, params, options)
}

// SemanticSearchESDSL searches jobs with an Elasticsearch Query DSL query, with synonyms added to some of its phrases,
// and returns the IDs of the matches, one page per call.
//
// Synonyms are injected only into a match_phrase on title. Every other part of the query runs unchanged. Data holds
// the IDs under Results and the synonyms that were added under Metadata. The error wraps ErrInvalidArgument when query
// is nil or cannot be written as JSON, or when Threshold or Boost is not a finite number.
func (m *JobMultiSource) SemanticSearchESDSL(
	ctx context.Context, query map[string]any, params *SemanticSearchESDSLParams, options ...RequestOption,
) (*Response[SemanticSearchResult], error) {
	return m.dataset.semanticSearchESDSL(ctx, query, params, options)
}

// JobSearchAndCollectParams holds the parameters of SearchAndCollect. A nil *JobSearchAndCollectParams returns all
// fields and spaces the requests to 5 per second.
type JobSearchAndCollectParams struct {
	// RequestsPerSecond is the most requests to send per second, searches and collects together. Set it to your plan's
	// rate limit. It is 5 when nil.
	RequestsPerSecond *float64
	// Fields lists the fields to return for each record. All fields are returned when it is empty.
	Fields []string
	// Resume is the Resume of an earlier result, to carry on where that run stopped. Pass the same query and sort as
	// that run. A nil Resume starts a new search.
	Resume *SearchAndCollectResume
}

func (p *JobSearchAndCollectParams) parts() (*JobCollectParams, collectSettings) {
	if p == nil {
		return nil, collectSettings{}
	}
	return &JobCollectParams{Fields: p.Fields},
		collectSettings{requestsPerSecond: p.RequestsPerSecond, resume: p.Resume}
}

// IterSearchESDSL searches jobs with an Elasticsearch Query DSL query and goes through the IDs of every match, page by
// page, in a range loop: for id, err := range client.JobMultiSource.IterSearchESDSL(ctx, query, nil).
//
// Each page is one SearchESDSL request with params. The next request continues from the previous page's
// NextPageAfter, until the API sends no cursor, an empty page or the cursor it was given; params.After sets the cursor
// to start from. A request is sent only when the loop needs its page, so leaving the loop sends no more. A page that
// fails gives its error after the IDs of the pages before it, and ends the loop. Each loop starts again from the first
// page.
func (m *JobMultiSource) IterSearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption,
) iter.Seq2[int64, error] {
	return m.dataset.iterSearchESDSL(ctx, query, params, options)
}

// IterSearchESDSLPreview searches jobs with an Elasticsearch Query DSL query and goes through a short preview of every
// match, page by page, in a range loop.
//
// Page 1 asks for a snapshot and later pages send its token, so every page comes from the same results. Paging stops
// after the page that reaches TotalResults, at an empty page, or after page 50 or params.MaxPages. Each loop starts
// again from page 1 and requests its pages again, and each preview page is charged. The loop gives an error wrapping
// ErrInvalidArgument, before any request, when MaxPages is not from 1 to 50.
func (m *JobMultiSource) IterSearchESDSLPreview(
	ctx context.Context, query map[string]any, params *IterSearchESDSLPreviewParams, options ...RequestOption,
) iter.Seq2[MultiSourceJobPreview, error] {
	return m.dataset.iterSearchESDSLPreview(ctx, query, params, options)
}

// IterSemanticSearchESDSL searches jobs with synonyms added, as SemanticSearchESDSL does, and goes through the IDs of
// every match, page by page, in a range loop. It pages as IterSearchESDSL does, with the same Threshold and Boost on
// every page. The synonyms that were added are in each page's Metadata, which SemanticSearchESDSL returns.
func (m *JobMultiSource) IterSemanticSearchESDSL(
	ctx context.Context, query map[string]any, params *SemanticSearchESDSLParams, options ...RequestOption,
) iter.Seq2[int64, error] {
	return m.dataset.iterSemanticSearchESDSL(ctx, query, params, options)
}

// CollectManyByID collects many job records by their numeric IDs, one CollectByID request each, in the order given.
// Each ID is collected once, even when it is given more than once, and an ID below 1 is in Errors without a request.
// CollectManyResult says which errors stop the run.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil or an option cannot be used.
func (m *JobMultiSource) CollectManyByID(
	ctx context.Context, ids []int64, params *JobCollectParams, options ...RequestOption,
) (*CollectManyResult[int64, MultiSourceJobResponseModel], error) {
	if err := m.dataset.ready(ctx, options); err != nil {
		return nil, err
	}
	return collectMany(ctx, ids, jobIDSegment, func(id int64) (*Response[MultiSourceJobResponseModel], error) {
		return m.dataset.collectByID(ctx, id, params, options)
	}), nil
}

// SearchAndCollect searches jobs with an Elasticsearch Query DSL query and collects each match's full record, in the
// order of sort, until it has maxRecords records.
//
// It pages through the IDs of the matches with SearchESDSL, sorted by sort, such as "_score" for the best matches
// first or "id", and collects them one CollectByID request each. Requests are spaced to params.RequestsPerSecond. A
// record that cannot be collected, such as one removed since the search, is in Errors and the next match is taken
// instead. An error that stops the run is in StoppedBy, with what was collected so far; pass Resume as params.Resume
// to carry on, from the records that failed last. A record whose request may have reached the API before the
// connection failed is in Errors instead, so a resumed run does not send it again. Each collected record is charged
// like CollectByID.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used, query is nil or
// has its own sort, sort is blank, maxRecords is less than 1, RequestsPerSecond is not greater than 0, or Resume comes
// from another query or sort. It is a *RequestValidationError when the API does not accept the query, the sort or the
// params before any record was collected; later, that stops the run instead.
func (m *JobMultiSource) SearchAndCollect(
	ctx context.Context, query map[string]any, sort string, maxRecords int, params *JobSearchAndCollectParams,
	options ...RequestOption,
) (*SearchAndCollectResult[MultiSourceJobResponseModel], error) {
	collect, settings := params.parts()
	return m.dataset.searchAndCollect(ctx, query, sort, maxRecords, collect, settings, options)
}

// BulkCollectIDs starts a Bulk Collect request for job records by ID, up to 10,000 in one request.
//
// The API prepares the records as files: pass the RequestID it returns to Client.DataRequests.WaitForFiles, then save
// each file with Client.DataRequests.Download. Each call starts a new request, which is charged even when the same IDs
// were sent before. The status is 201. The error wraps ErrInvalidArgument, before any request, when an ID is less than
// 1. It is a *PaymentRequiredError when the account does not have enough credits, and a *RequestValidationError when
// there are more than 10,000 IDs or an ID is given twice.
func (m *JobMultiSource) BulkCollectIDs(
	ctx context.Context, ids []int64, params *BulkCollectIDsParams, options ...RequestOption,
) (*Response[DataRequestCreated], error) {
	return m.dataset.bulkCollectIDs(ctx, ids, params, options)
}

// BulkCollectESDSL starts a Bulk Collect request for the jobs an Elasticsearch Query DSL query matches.
//
// It takes the same query as SearchESDSL. The API prepares the matching records as files: pass the RequestID it
// returns to Client.DataRequests.WaitForFiles, then save each file with Client.DataRequests.Download. A request that
// matches more than 10,000 records fails, so set params.Limit for a broad query. The status is 201. The error wraps
// ErrInvalidArgument, before any request, when query is nil or cannot be written as JSON. It is a
// *PaymentRequiredError when the account does not have enough credits, and an *APIError with status 409 while an
// identical request, with the same query, Limit and WebhookURL, is still in progress; the same request sent after that
// one has finished starts a new request, which is charged again.
func (m *JobMultiSource) BulkCollectESDSL(
	ctx context.Context, query map[string]any, params *BulkCollectESDSLParams, options ...RequestOption,
) (*Response[DataRequestCreated], error) {
	return m.dataset.bulkCollectESDSL(ctx, query, params, options)
}

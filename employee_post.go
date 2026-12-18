package coresignal

import (
	"context"
	"fmt"
	"iter"
)

// EmployeePost holds the functions of Employee Posts, one per endpoint. Use it as Client.EmployeePost.
//
// Post IDs are long numbers. The searches return them as strings, as the API sends them, and Collect and CollectMany
// take them as those strings. A parameter left nil is not sent, so the API's own default applies. The Data of a post
// holds the fields PostEmployeeResponseModel knows, with its ID as an int64; Body has the whole post as the API sent
// it, with any field added since. Employee Posts have no preview and no Bulk Collect.
type EmployeePost struct {
	posts postDataset[PostEmployeeResponseModel]
}

// Format prints only the group's name, so printing it with any fmt verb never shows the API key.
func (EmployeePost) Format(state fmt.State, _ rune) {
	_, _ = fmt.Fprint(state, "coresignal.EmployeePost")
}

// Collect gets one employee post by its ID: the digits of the number, as the searches return it, such as
// "7535547851901280123". Spaces around it and leading zeros are removed.
//
// The error wraps ErrInvalidArgument when postID is not the digits of a whole number of 1 or greater, and is a
// *NotFoundError when no post has this ID.
func (p *EmployeePost) Collect(
	ctx context.Context, postID string, params *PostCollectParams, options ...RequestOption,
) (*Response[PostEmployeeResponseModel], error) {
	return p.posts.collect(ctx, postID, params, options)
}

// SearchESDSL searches employee posts with an Elasticsearch Query DSL query and returns the IDs of the matches as
// strings, one page per call.
//
// NextPageAfter of the response is the cursor for the next page, or nil on the last page, and TotalResults counts all
// matches. The error wraps ErrInvalidArgument when query is nil, has a top-level "query" key, is longer than 15,000
// bytes as compact UTF-8 JSON or cannot be written as JSON.
func (p *EmployeePost) SearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption,
) (*Response[[]string], error) {
	return p.posts.searchESDSL(ctx, query, params, options)
}

// SearchFilter searches employee posts by field filters and returns the IDs of the matches as strings, one page per
// call.
//
// Set the filters to search by, such as CommentsBody: Value("congratulations"); the filters left unset are not sent.
// Sort, in params, is "id" or "last_updated". NextPageAfter of the response is the cursor for the next page, or nil on
// the last page, and TotalResults counts all matches. A filter set with Null gives an error wrapping ErrInvalidArgument
// before any request.
func (p *EmployeePost) SearchFilter(
	ctx context.Context, filters PostEmployeeFilters, params *SearchFilterParams, options ...RequestOption,
) (*Response[[]string], error) {
	return p.posts.searchFilter(ctx, filters, params, options)
}

// IterSearchESDSL searches employee posts with an Elasticsearch Query DSL query and goes through the IDs of every
// match, page by page, in a range loop: for postID, err := range client.EmployeePost.IterSearchESDSL(ctx, query, nil).
//
// Each page is one SearchESDSL request with params. The next request continues from the previous page's
// NextPageAfter, until the API sends no cursor, an empty page or the cursor it was given; params.After sets the cursor
// to start from. A request is sent only when the loop needs its page, so leaving the loop sends no more. A page that
// fails gives its error after the IDs of the pages before it, and ends the loop. Each loop starts again from the first
// page.
func (p *EmployeePost) IterSearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options ...RequestOption,
) iter.Seq2[string, error] {
	return p.posts.iterSearchESDSL(ctx, query, params, options)
}

// IterSearchFilter searches employee posts by field filters and goes through the IDs of every match, page by page, in
// a range loop. It pages as IterSearchESDSL does, with SearchFilter requests.
func (p *EmployeePost) IterSearchFilter(
	ctx context.Context, filters PostEmployeeFilters, params *SearchFilterParams, options ...RequestOption,
) iter.Seq2[string, error] {
	return p.posts.iterSearchFilter(ctx, filters, params, options)
}

// CollectMany collects many employee posts by their IDs, one Collect request each, in the order given, such as the
// Data of a search page. IDs that send the same request, such as "0123" and "123", are collected once, and an ID
// Collect refuses is in Errors without a request. CollectManyResult says which errors stop the run.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used or MaxCredits is
// less than 1.
func (p *EmployeePost) CollectMany(
	ctx context.Context, postIDs []string, params *PostCollectManyParams, options ...RequestOption,
) (*CollectManyResult[string, PostEmployeeResponseModel], error) {
	return p.posts.collectMany(ctx, postIDs, params, options)
}

// SearchAndCollect searches employee posts with an Elasticsearch Query DSL query and collects each matching post, in
// the order of sort, until it has maxRecords posts. It works as CompanyMultiSource.SearchAndCollect does, with
// SearchESDSL and Collect requests, and keeps the post IDs as the strings the search returns.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used, query is nil, has
// a top-level "query" key or its own sort, is longer than 15,000 bytes as compact UTF-8 JSON, sort is blank, maxRecords
// or MaxCredits is less than 1, RequestsPerSecond is not greater than 0, or Resume comes from another query or sort or
// holds a pending ID that is not a post ID. It is a *RequestValidationError when the API does not accept the query, the
// sort or the params before any post was collected; later, that stops the run instead.
func (p *EmployeePost) SearchAndCollect(
	ctx context.Context, query map[string]any, sort string, maxRecords int, params *PostSearchAndCollectParams,
	options ...RequestOption,
) (*PostSearchAndCollectResult[PostEmployeeResponseModel], error) {
	return p.posts.searchAndCollect(ctx, query, sort, maxRecords, params, options)
}

// SearchFilterAndCollect searches employee posts by field filters and collects each matching post, in the order of
// sort, "id" or "last_updated", until it has maxRecords posts. It works as SearchAndCollect does, with SearchFilter
// requests, and the error also wraps ErrInvalidArgument, before any request, when a filter is set with Null.
func (p *EmployeePost) SearchFilterAndCollect(
	ctx context.Context, filters PostEmployeeFilters, sort string, maxRecords int, params *PostSearchAndCollectParams,
	options ...RequestOption,
) (*PostSearchAndCollectResult[PostEmployeeResponseModel], error) {
	return p.posts.searchFilterAndCollect(ctx, filters, sort, maxRecords, params, options)
}

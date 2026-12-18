package coresignal

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

type dataset[Record, Preview, Params any] struct {
	client *Client
	path   string
}

func (d dataset[Record, Preview, Params]) collectByID(
	ctx context.Context, id int64, params *Params, options []RequestOption,
) (*Response[Record], error) {
	segment, err := idSegment(id)
	if err != nil {
		return nil, err
	}
	return d.record(ctx, "/collect/"+segment, params, nil, options)
}

func (d dataset[Record, Preview, Params]) collect(
	ctx context.Context, key string, params *Params, options []RequestOption,
) (*Response[Record], error) {
	segment, err := pathSegment(key)
	if err != nil {
		return nil, err
	}
	return d.record(ctx, "/collect/"+segment, params, nil, options)
}

func (d dataset[Record, Preview, Params]) enrich(
	ctx context.Context, name, value string, params *Params, options []RequestOption,
) (*Response[Record], error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return nil, invalidArgument("the " + name + " to enrich by must not be blank")
	}
	return d.record(ctx, "/enrich", params, url.Values{name: {text}}, options)
}

func (d dataset[Record, Preview, Params]) record(
	ctx context.Context, path string, params any, query url.Values, options []RequestOption,
) (*Response[Record], error) {
	call := exchange{method: http.MethodGet, path: d.path + path, params: params, query: query}
	return request[Record](ctx, d.client, call, options)
}

func (d dataset[Record, Preview, Params]) post(path string, params any, body []byte) exchange {
	return exchange{method: http.MethodPost, path: d.path + path, params: params, body: body}
}

func (d dataset[Record, Preview, Params]) searchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options []RequestOption,
) (*Response[[]int64], error) {
	var sort []string
	if params != nil {
		sort = params.Sort
	}
	body, err := esDSL(query, sort)
	if err != nil {
		return nil, err
	}
	return request[[]int64](ctx, d.client, d.post("/search/es_dsl", params, body), options)
}

func (d dataset[Record, Preview, Params]) searchESDSLPreview(
	ctx context.Context, query map[string]any, params *SearchESDSLPreviewParams, options []RequestOption,
) (*Response[[]Preview], error) {
	var sort []string
	if params != nil {
		sort = params.Sort
	}
	body, err := esDSL(query, sort)
	if err != nil {
		return nil, err
	}
	return request[[]Preview](ctx, d.client, d.post("/search/es_dsl/preview", params, body), options)
}

func (d dataset[Record, Preview, Params]) searchFilter(
	ctx context.Context, filters any, params *SearchFilterParams, options []RequestOption,
) (*Response[[]int64], error) {
	body, err := jsonBody(filters)
	if err != nil {
		return nil, err
	}
	return request[[]int64](ctx, d.client, d.post("/search/filter", params, body), options)
}

func (d dataset[Record, Preview, Params]) searchFilterPreview(
	ctx context.Context, filters any, params *SearchFilterPreviewParams, options []RequestOption,
) (*Response[[]Preview], error) {
	body, err := jsonBody(filters)
	if err != nil {
		return nil, err
	}
	return request[[]Preview](ctx, d.client, d.post("/search/filter/preview", params, body), options)
}

func (d dataset[Record, Preview, Params]) semanticSearchESDSL(
	ctx context.Context, query map[string]any, params *SemanticSearchESDSLParams, options []RequestOption,
) (*Response[SemanticSearchResult], error) {
	var sort []string
	if params != nil {
		sort = params.Sort
	}
	body, err := esDSL(query, sort)
	if err != nil {
		return nil, err
	}
	return request[SemanticSearchResult](ctx, d.client, d.post("/semantic_search/es_dsl", params, body), options)
}

func (d dataset[Record, Preview, Params]) iterSearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options []RequestOption,
) iter.Seq2[int64, error] {
	var page SearchESDSLParams
	if params != nil {
		page = *params
	}
	return pagesAfter(func(after *string) (*Response[[]int64], error) {
		call := page
		call.After = after
		return d.searchESDSL(ctx, query, &call, options)
	}, searchIDs, page.After)
}

func (d dataset[Record, Preview, Params]) iterSearchESDSLPreview(
	ctx context.Context, query map[string]any, params *IterSearchESDSLPreviewParams, options []RequestOption,
) iter.Seq2[Preview, error] {
	var settings IterSearchESDSLPreviewParams
	if params != nil {
		settings = *params
	}
	return previewPages(settings.MaxPages, func(page int, snapshot *bool, token *string) (*Response[[]Preview], error) {
		call := SearchESDSLPreviewParams{Sort: settings.Sort, Page: &page, Snapshot: snapshot, SnapshotToken: token}
		return d.searchESDSLPreview(ctx, query, &call, options)
	})
}

func (d dataset[Record, Preview, Params]) iterSearchFilter(
	ctx context.Context, filters any, params *SearchFilterParams, options []RequestOption,
) iter.Seq2[int64, error] {
	var page SearchFilterParams
	if params != nil {
		page = *params
	}
	return pagesAfter(func(after *string) (*Response[[]int64], error) {
		call := page
		call.After = after
		return d.searchFilter(ctx, filters, &call, options)
	}, searchIDs, page.After)
}

func (d dataset[Record, Preview, Params]) iterSearchFilterPreview(
	ctx context.Context, filters any, params *IterSearchFilterPreviewParams, options []RequestOption,
) iter.Seq2[Preview, error] {
	var maxPages *int
	if params != nil {
		maxPages = params.MaxPages
	}
	return previewPages(maxPages, func(page int, snapshot *bool, token *string) (*Response[[]Preview], error) {
		call := SearchFilterPreviewParams{Page: &page, Snapshot: snapshot, SnapshotToken: token}
		return d.searchFilterPreview(ctx, filters, &call, options)
	})
}

func (d dataset[Record, Preview, Params]) iterSemanticSearchESDSL(
	ctx context.Context, query map[string]any, params *SemanticSearchESDSLParams, options []RequestOption,
) iter.Seq2[int64, error] {
	var page SemanticSearchESDSLParams
	if params != nil {
		page = *params
	}
	return pagesAfter(func(after *string) (*Response[SemanticSearchResult], error) {
		call := page
		call.After = after
		return d.semanticSearchESDSL(ctx, query, &call, options)
	}, semanticIDs, page.After)
}

func (d dataset[Record, Preview, Params]) ready(ctx context.Context, options []RequestOption) error {
	if d.client == nil {
		return groupWithoutClient()
	}
	if ctx == nil {
		return invalidArgument("the context must not be nil")
	}
	_, _, err := applied(options).request(d.client.timeout, d.client.maxRetries)
	return err
}

func (d dataset[Record, Preview, Params]) collectManyByID(
	ctx context.Context, ids []int64, params *Params, maxCredits *int, options []RequestOption,
) (*CollectManyResult[int64, Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	return collectMany(ctx, ids, idSegment, maxCredits, func(id int64) (*Response[Record], error) {
		return d.collectByID(ctx, id, params, options)
	})
}

func (d dataset[Record, Preview, Params]) collectMany(
	ctx context.Context, keys []string, params *Params, maxCredits *int, options []RequestOption,
) (*CollectManyResult[string, Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	return collectMany(ctx, keys, pathSegment, maxCredits, func(key string) (*Response[Record], error) {
		return d.collect(ctx, key, params, options)
	})
}

func (d dataset[Record, Preview, Params]) searchAndCollect(
	ctx context.Context, query map[string]any, sort string, maxRecords int, params *Params,
	settings collectSettings[int64], options []RequestOption,
) (*SearchAndCollectResult[Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	if err := checkedQuery(query); err != nil {
		return nil, err
	}
	if _, sorted := query["sort"]; sorted {
		return nil, invalidArgument("the query has its own sort: pass the sort as the sort argument instead")
	}
	if err := searchedQuery(query); err != nil {
		return nil, err
	}
	return searchAndCollect(ctx, query, sort, maxRecords, settings,
		func(after *string, pageSize int) (*Response[[]int64], error) {
			call := SearchESDSLParams{Sort: []string{sort}, ItemsPerPage: &pageSize, After: after}
			return d.searchESDSL(ctx, query, &call, options)
		},
		func(id int64) (*Response[Record], error) { return d.collectByID(ctx, id, params, options) })
}

func (d dataset[Record, Preview, Params]) searchFilterAndCollect(
	ctx context.Context, filters any, sort string, maxRecords int, params *Params, settings collectSettings[int64],
	options []RequestOption,
) (*SearchAndCollectResult[Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	return searchAndCollect(ctx, filters, sort, maxRecords, settings,
		func(after *string, pageSize int) (*Response[[]int64], error) {
			call := SearchFilterParams{ItemsPerPage: &pageSize, After: after, Sort: &sort}
			return d.searchFilter(ctx, filters, &call, options)
		},
		func(id int64) (*Response[Record], error) { return d.collectByID(ctx, id, params, options) })
}

type postDataset[Record any] struct {
	dataset dataset[Record, struct{}, PostCollectParams]
}

func newPostDataset[Record any](client *Client, path string) postDataset[Record] {
	return postDataset[Record]{dataset: dataset[Record, struct{}, PostCollectParams]{client: client, path: path}}
}

func postIDSegment(postID string) (string, error) {
	digits := strings.TrimSpace(postID)
	notDigit := func(character rune) bool { return character < '0' || character > '9' }
	if digits == "" || strings.ContainsFunc(digits, notDigit) || strings.Trim(digits, "0") == "" {
		return "", invalidArgument(`a post ID must be the digits of a whole number of 1 or greater, such as ` +
			`"7535541960690840123"`)
	}
	return strings.TrimLeft(digits, "0"), nil
}

func (d postDataset[Record]) collect(
	ctx context.Context, postID string, params *PostCollectParams, options []RequestOption,
) (*Response[Record], error) {
	segment, err := postIDSegment(postID)
	if err != nil {
		return nil, err
	}
	return d.dataset.record(ctx, "/collect/"+segment, params, nil, options)
}

func (d postDataset[Record]) searchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options []RequestOption,
) (*Response[[]string], error) {
	var sort []string
	if params != nil {
		sort = params.Sort
	}
	body, err := checkedESDSL(query, sort, postsByIDs)
	if err != nil {
		return nil, err
	}
	return request[[]string](ctx, d.dataset.client, d.dataset.post("/search/es_dsl", params, body), options)
}

func (d postDataset[Record]) searchFilter(
	ctx context.Context, filters any, params *SearchFilterParams, options []RequestOption,
) (*Response[[]string], error) {
	body, err := checkedPostFilters(filters)
	if err != nil {
		return nil, err
	}
	return request[[]string](ctx, d.dataset.client, d.dataset.post("/search/filter", params, body), options)
}

func checkedPostFilters(filters any) ([]byte, error) {
	body, err := jsonBody(filters)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("%w: the filters must be written as a JSON object: %w", ErrInvalidArgument, err)
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if string(fields[key]) == "null" {
			return nil, invalidArgument(key + " is set with Null, but a Posts filter does not take null: " +
				"leave it unset to search without it")
		}
	}
	return body, nil
}

func (d postDataset[Record]) iterSearchESDSL(
	ctx context.Context, query map[string]any, params *SearchESDSLParams, options []RequestOption,
) iter.Seq2[string, error] {
	var page SearchESDSLParams
	if params != nil {
		page = *params
	}
	return pagesAfter(func(after *string) (*Response[[]string], error) {
		call := page
		call.After = after
		return d.searchESDSL(ctx, query, &call, options)
	}, searchPostIDs, page.After)
}

func (d postDataset[Record]) iterSearchFilter(
	ctx context.Context, filters any, params *SearchFilterParams, options []RequestOption,
) iter.Seq2[string, error] {
	var page SearchFilterParams
	if params != nil {
		page = *params
	}
	return pagesAfter(func(after *string) (*Response[[]string], error) {
		call := page
		call.After = after
		return d.searchFilter(ctx, filters, &call, options)
	}, searchPostIDs, page.After)
}

func (d postDataset[Record]) searchAndCollect(
	ctx context.Context, query map[string]any, sort string, maxRecords int, params *PostSearchAndCollectParams,
	options []RequestOption,
) (*PostSearchAndCollectResult[Record], error) {
	if err := d.dataset.ready(ctx, options); err != nil {
		return nil, err
	}
	if err := checkedQuery(query); err != nil {
		return nil, err
	}
	if _, sorted := query["sort"]; sorted {
		return nil, invalidArgument("the query has its own sort: pass the sort as the sort argument instead")
	}
	if _, err := checkedESDSL(query, []string{sort}, postsByIDs); err != nil {
		return nil, err
	}
	params, err := checkedPostParams(params)
	if err != nil {
		return nil, err
	}
	collect, settings := params.parts()
	return searchAndCollect(ctx, query, sort, maxRecords, settings,
		func(after *string, pageSize int) (*Response[[]string], error) {
			call := SearchESDSLParams{Sort: []string{sort}, ItemsPerPage: &pageSize, After: after}
			return d.searchESDSL(ctx, query, &call, options)
		},
		func(postID string) (*Response[Record], error) { return d.collect(ctx, postID, collect, options) })
}

func (d postDataset[Record]) searchFilterAndCollect(
	ctx context.Context, filters any, sort string, maxRecords int, params *PostSearchAndCollectParams,
	options []RequestOption,
) (*PostSearchAndCollectResult[Record], error) {
	if err := d.dataset.ready(ctx, options); err != nil {
		return nil, err
	}
	if _, err := checkedPostFilters(filters); err != nil {
		return nil, err
	}
	params, err := checkedPostParams(params)
	if err != nil {
		return nil, err
	}
	collect, settings := params.parts()
	return searchAndCollect(ctx, filters, sort, maxRecords, settings,
		func(after *string, pageSize int) (*Response[[]string], error) {
			call := SearchFilterParams{ItemsPerPage: &pageSize, After: after, Sort: &sort}
			return d.searchFilter(ctx, filters, &call, options)
		},
		func(postID string) (*Response[Record], error) { return d.collect(ctx, postID, collect, options) })
}

func checkedPostParams(params *PostSearchAndCollectParams) (*PostSearchAndCollectParams, error) {
	if params == nil || params.Resume == nil {
		return params, nil
	}
	resume := *params.Resume
	resume.Pending = make([]string, 0, len(params.Resume.Pending))
	for _, postID := range params.Resume.Pending {
		segment, err := postIDSegment(postID)
		if err != nil {
			return nil, invalidArgument(fmt.Sprintf("Resume.Pending holds %q, which is not a post ID", postID))
		}
		resume.Pending = append(resume.Pending, segment)
	}
	checked := *params
	checked.Resume = &resume
	return &checked, nil
}

func (d postDataset[Record]) collectMany(
	ctx context.Context, postIDs []string, params *PostCollectManyParams, options []RequestOption,
) (*CollectManyResult[string, Record], error) {
	if err := d.dataset.ready(ctx, options); err != nil {
		return nil, err
	}
	collect, maxCredits := params.parts()
	return collectMany(ctx, postIDs, postIDSegment, maxCredits, func(postID string) (*Response[Record], error) {
		return d.collect(ctx, postID, collect, options)
	})
}

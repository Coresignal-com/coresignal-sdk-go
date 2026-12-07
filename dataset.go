package coresignal

import (
	"context"
	"iter"
	"net/http"
	"net/url"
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
	ctx context.Context, ids []int64, params *Params, options []RequestOption,
) (*CollectManyResult[int64, Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	return collectMany(ctx, ids, idSegment, func(id int64) (*Response[Record], error) {
		return d.collectByID(ctx, id, params, options)
	}), nil
}

func (d dataset[Record, Preview, Params]) collectMany(
	ctx context.Context, keys []string, params *Params, options []RequestOption,
) (*CollectManyResult[string, Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	return collectMany(ctx, keys, pathSegment, func(key string) (*Response[Record], error) {
		return d.collect(ctx, key, params, options)
	}), nil
}

func (d dataset[Record, Preview, Params]) searchAndCollect(
	ctx context.Context, query map[string]any, sort string, maxRecords int, params *Params, settings collectSettings,
	options []RequestOption,
) (*SearchAndCollectResult[Record], error) {
	if err := d.ready(ctx, options); err != nil {
		return nil, err
	}
	if query == nil {
		return nil, invalidArgument("the query must not be nil")
	}
	if _, sorted := query["sort"]; sorted {
		return nil, invalidArgument("the query has its own sort: pass the sort as the sort argument instead")
	}
	return searchAndCollect(ctx, query, sort, maxRecords, settings,
		func(after *string, pageSize int) (*Response[[]int64], error) {
			call := SearchESDSLParams{Sort: []string{sort}, ItemsPerPage: &pageSize, After: after}
			return d.searchESDSL(ctx, query, &call, options)
		},
		func(id int64) (*Response[Record], error) { return d.collectByID(ctx, id, params, options) })
}

func (d dataset[Record, Preview, Params]) searchFilterAndCollect(
	ctx context.Context, filters any, sort string, maxRecords int, params *Params, settings collectSettings,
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

# Coresignal Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/Coresignal-com/coresignal-sdk-go.svg)](https://pkg.go.dev/github.com/Coresignal-com/coresignal-sdk-go)
[![Go version](https://img.shields.io/github/go-mod/go-version/Coresignal-com/coresignal-sdk-go)](https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/LICENSE)

[![20% off Coresignal's B2B Data and Agentic Search APIs with promo code SDK20](https://cdn.prod.website-files.com/65cdf74a7bd27bfabec90175/6b111a5d554109b643a04de7_Python%20SDK_GitHub%20banner_F2%20midnight%20navy%20%282%29.png)](https://dashboard.coresignal.com/sign-up?utm_source=sdk_readme&utm_medium=referral&utm_campaign=sdk_launch_go&utm_content=promo_banner)

The official Go SDK for the
[Coresignal API](https://docs.coresignal.com/?utm_source=sdk_readme&utm_medium=referral&utm_campaign=sdk_launch_go&utm_content=docs).
Access multi-source company, employee, and jobs data, company and employee posts, plus Agentic Search, without
writing the plumbing yourself.

- One simple function for every API request
- Responses as Go types, with the JSON exactly as the API sent it
- Automatic retries and clear error messages
- Big searches and bulk record collection handled for you

## Table of contents

- [Installation](#installation)
- [Authentication](#authentication)
- [Quick start](#quick-start)
- [Recipes](#recipes)
- [Datasets](#datasets)
- [Responses](#responses)
- [Paging](#paging)
- [Searching and collecting](#searching-and-collecting)
- [Agentic Search](#agentic-search)
- [Collecting many records](#collecting-many-records)
- [Credit limit](#credit-limit)
- [Bulk Collect](#bulk-collect)
- [Errors and retries](#errors-and-retries)
- [Debug log](#debug-log)
- [Versioning](#versioning)
- [Support](#support)
- [About Coresignal](#about-coresignal)
- [License](#license)

## Installation

```bash
go get github.com/Coresignal-com/coresignal-sdk-go
```

The SDK needs Go 1.26 or newer, and nothing outside Go's standard library. Import it as:

```go
import coresignal "github.com/Coresignal-com/coresignal-sdk-go"
```

## Authentication

You need a Coresignal API key.
[Sign up](https://dashboard.coresignal.com/sign-up?utm_source=sdk_readme&utm_medium=referral&utm_campaign=sdk_launch_go&utm_content=auth_signup)
for free to get one, or find it in
[your dashboard](https://dashboard.coresignal.com/?utm_source=sdk_readme&utm_medium=referral&utm_campaign=sdk_launch_go&utm_content=auth_dashboard).

Pass your Coresignal API key with `WithAPIKey`, or set the `CORESIGNAL_API_KEY` environment variable:

```go
client, err := coresignal.NewClient(coresignal.WithAPIKey("your-api-key"))
client, err = coresignal.NewClient() // reads CORESIGNAL_API_KEY
```

Create one client and reuse it: it keeps a pool of open connections and is safe for concurrent use. Call
`client.CloseIdleConnections()` when you no longer need it. Printing a client never shows its API key.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	coresignal "github.com/Coresignal-com/coresignal-sdk-go"
)

func main() {
	client, err := coresignal.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	company, err := client.CompanyMultiSource.Collect(context.Background(), "example-inc",
		&coresignal.CompanyCollectParams{Fields: []string{"id", "company_name", "website"}})
	if err != nil {
		log.Fatal(err)
	}
	if company.Data.CompanyName != nil {
		fmt.Println(*company.Data.CompanyName)
	}
	if company.CreditsRemaining != nil {
		fmt.Println(*company.CreditsRemaining)
	}
}
```

## Recipes

Complete programs for common tasks, in [`examples/`][examples]:

- [List building][list-building]: search companies by filters, collect each match and write the list to a CSV file.
- [CSV enrichment][csv-enrichment]: read a CSV file of company websites, add each company's data and write a new CSV
  file.
- [Bulk export][bulk-export]: run a Bulk Collect with an Elasticsearch DSL query and save every record as a JSON line.

Each one reads the API key from `CORESIGNAL_API_KEY`. Run one from a clone of this repository with `-h` to see its
arguments, such as `go run ./examples/listbuilding -h`.

The searches are free. List building and CSV enrichment collect the Core Company Data bundle, 10 credits a company.
CSV enrichment makes one request for each row with a website, and a website that matches no company costs nothing.
Bulk export collects full records, 20 credits a company, and at most 100 companies unless `-limit` says otherwise.
See [Pricing][pricing]. CSV enrichment looks each website up once, and list building with `-resume-file` carries on
where the last run stopped instead of paying again for the companies already written.

[examples]: https://github.com/Coresignal-com/coresignal-sdk-go/tree/main/examples
[list-building]: https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/examples/listbuilding/main.go
[csv-enrichment]: https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/examples/csvenrichment/main.go
[bulk-export]: https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/examples/bulkexport/main.go
[pricing]: https://docs.coresignal.com/pricing

## Datasets

Each dataset has its own group on the client, with one function per endpoint. Every function takes a
`context.Context` first, and a pointer to a struct of the API's parameters: pass `nil` for none. A field you leave
`nil` is not sent, so the API's default applies. Every function also takes `coresignal.WithTimeout` and
`coresignal.WithMaxRetries` last, for that one request.

Each endpoint function returns a `*Response`: `Data` is the response body decoded into Go types, `Body` is the JSON
exactly as the API sent it, and its other fields hold what came with it, such as `TotalResults` or `CreditsRemaining`
(see [Responses](#responses)). The helpers that send several requests, such as `IterSearchESDSL`, `CollectManyByID`
and `SearchAndCollect`, return their own results.

An Elasticsearch DSL query is the query itself, such as the `match` map in the examples below, not the whole request
body: a query with a top-level `query` key gives an error wrapping `coresignal.ErrInvalidArgument` before any request.

The API limits a query to 15,000 characters. The search functions, their iterators and `SearchAndCollect` count the
query as compact JSON in UTF-8 bytes, so a character outside ASCII counts as two to four, and give an error wrapping
`coresignal.ErrInvalidArgument` before any request for a longer one; `BulkCollectESDSL` does not check the length. To
get records by ID, use `CollectManyByID`, or `BulkCollectIDs` for a long list, not a `terms` query on `id`.

Every function returns an error last. The examples below leave out checking it, to stay short; check it after every
call. Search filters are fields of a filters struct, set with `coresignal.Value`, `coresignal.Values` for a filter
that takes a list, or `coresignal.Null` to find the records without a value; `exclude_` filters and the Posts
filters do not take `Null`.

### Multi-source Company Data

```go
companies := client.CompanyMultiSource

// Collect one record
company, err := companies.CollectByID(ctx, 12345, nil)            // by ID
company, err = companies.Collect(ctx, "example-inc", nil)         // by shorthand name or profile URL
company, err = companies.CollectByID(ctx, 12345, &coresignal.CompanyCollectParams{
	Fields: []string{"id", "company_name", "website"},
})
company, err = companies.CollectByID(ctx, 12345, &coresignal.CompanyCollectParams{
	Bundle: []coresignal.MultiSourceCompanyBundle{
		coresignal.MultiSourceCompanyBundleCoreCompanyData, coresignal.MultiSourceCompanyBundleFinancialInformation,
	},
})
company, err = companies.EnrichByWebsite(ctx, "example.com", nil)
company, err = companies.EnrichBySocialURL(ctx, "https://social.example.com/example-inc", nil)

// Search with an Elasticsearch DSL query
query := map[string]any{"match": map[string]any{"company_name": "Example"}}
ids, err := companies.SearchESDSL(ctx, query, nil)                // the IDs of the matches, a page at a time
ids, err = companies.SearchESDSL(ctx, query, &coresignal.SearchESDSLParams{
	ItemsPerPage: new(100),
	Sort:         []string{"id"},
})
previews, err := companies.SearchESDSLPreview(ctx, query, nil)    // a short preview of each match

// Search with filters
filters := coresignal.MultiSourceCompanyFilters{
	HQCountryISO2:     coresignal.Value("US"),
	Industry:          coresignal.Value("Software Development"),
	EmployeesCountGte: coresignal.Value[int64](200),
}
ids, err = companies.SearchFilter(ctx, filters, nil)
previews, err = companies.SearchFilterPreview(ctx, filters, nil)
ids, err = companies.SearchFilter(ctx, coresignal.MultiSourceCompanyFilters{
	HQCountryISO2: coresignal.Value("US"),
	Industry:      coresignal.Null[string](),                       // US companies without an industry
}, nil)

// Semantic search: synonyms are added to a match_phrase on the fields the docs list
semanticQuery := map[string]any{
	"match_phrase": map[string]any{"active_job_postings.job_posting_title": "data engineer"},
}
found, err := companies.SemanticSearchESDSL(ctx, semanticQuery, &coresignal.SemanticSearchESDSLParams{
	Threshold: new(0.8),
})
matches := found.Data.Results                                      // the IDs of the matches
if found.Data.Metadata != nil {
	synonyms := found.Data.Metadata.SynonymsInjected               // the synonyms that were added
}

// Every search, page after page (see Paging)
for id, err := range companies.IterSearchESDSL(ctx, query, nil) {
	// one ID at a time
}
for id, err := range companies.IterSearchFilter(ctx, filters, nil) {
}
for id, err := range companies.IterSemanticSearchESDSL(ctx, semanticQuery, nil) {
}
for preview, err := range companies.IterSearchESDSLPreview(ctx, query,
	&coresignal.IterSearchESDSLPreviewParams{MaxPages: new(2)}) {
}
for preview, err := range companies.IterSearchFilterPreview(ctx, filters,
	&coresignal.IterSearchFilterPreviewParams{MaxPages: new(2)}) {
}

// Search and collect the full records in one call (see Searching and collecting)
result, err := companies.SearchAndCollect(ctx, query, "_score", 10, nil)
result, err = companies.SearchFilterAndCollect(ctx, filters, "last_updated", 10, nil)

// Collect many records (see Collecting many records)
collected, err := companies.CollectManyByID(ctx, []int64{12345, 12346, 12347}, nil)
byName, err := companies.CollectMany(ctx, []string{"example-inc", "example-labs"}, nil)

// Bulk Collect: the API prepares the records as files (see Bulk Collect)
started, err := companies.BulkCollectIDs(ctx, []int64{12345, 12346, 12347}, nil)
started, err = companies.BulkCollectESDSL(ctx, query, &coresignal.BulkCollectESDSLParams{Limit: new(1000)})

// Bulk Collect in one call: the records, one by one (see Bulk Collect)
for company, err := range companies.IterBulkCollectIDs(ctx, []int64{12345, 12346, 12347}, nil) {
}
for company, err := range companies.IterBulkCollectESDSL(ctx, query,
	&coresignal.IterBulkCollectESDSLParams{Limit: new(1000)}) {
}
```

### Multi-source Employee Data

```go
employees := client.EmployeeMultiSource

// Collect one record
employee, err := employees.CollectByID(ctx, 67890, nil)           // by ID
employee, err = employees.Collect(ctx, "jane-doe", nil)           // by shorthand name or profile URL
employee, err = employees.CollectByID(ctx, 67890, &coresignal.EmployeeCollectParams{
	Fields: []string{"id", "full_name", "headline"},
})
employee, err = employees.CollectByID(ctx, 67890, &coresignal.EmployeeCollectParams{
	Bundle: []coresignal.MultiSourceEmployeeBundle{
		coresignal.MultiSourceEmployeeBundleCoreEmployeeData, coresignal.MultiSourceEmployeeBundleCareerIntelligence,
	},
})
employee, err = employees.EnrichBySocialURL(ctx, "https://www.example.com/in/jane-doe", nil)

// Search with an Elasticsearch DSL query
query := map[string]any{"match_phrase": map[string]any{"headline": "data engineer"}}
ids, err := employees.SearchESDSL(ctx, query, nil)
previews, err := employees.SearchESDSLPreview(ctx, query, nil)

// Search with filters
filters := coresignal.MultiSourceEmployeeFilters{
	LocationCountry:       coresignal.Value("Lithuania"),
	ActiveExperienceTitle: coresignal.Value("Data Engineer"),
}
ids, err = employees.SearchFilter(ctx, filters, nil)
previews, err = employees.SearchFilterPreview(ctx, filters, nil)

// Semantic search
semanticQuery := map[string]any{"match_phrase": map[string]any{"active_experience_title": "data engineer"}}
found, err := employees.SemanticSearchESDSL(ctx, semanticQuery, nil)

// Every search, page after page
for id, err := range employees.IterSearchESDSL(ctx, query, nil) {
}
for id, err := range employees.IterSearchFilter(ctx, filters, nil) {
}
for id, err := range employees.IterSemanticSearchESDSL(ctx, semanticQuery, nil) {
}
for preview, err := range employees.IterSearchESDSLPreview(ctx, query,
	&coresignal.IterSearchESDSLPreviewParams{MaxPages: new(2)}) {
}
for preview, err := range employees.IterSearchFilterPreview(ctx, filters,
	&coresignal.IterSearchFilterPreviewParams{MaxPages: new(2)}) {
}

// Search and collect the full records in one call
result, err := employees.SearchAndCollect(ctx, query, "_score", 10, nil)
result, err = employees.SearchFilterAndCollect(ctx, filters, "last_updated", 10, nil)

// Collect many records
collected, err := employees.CollectManyByID(ctx, []int64{67890, 67891}, nil)
byName, err := employees.CollectMany(ctx, []string{"jane-doe", "john-doe"}, nil)

// Bulk Collect
started, err := employees.BulkCollectIDs(ctx, []int64{67890, 67891}, nil)
started, err = employees.BulkCollectESDSL(ctx, query, &coresignal.BulkCollectESDSLParams{Limit: new(1000)})

// Bulk Collect in one call
for employee, err := range employees.IterBulkCollectIDs(ctx, []int64{67890, 67891}, nil) {
}
for employee, err := range employees.IterBulkCollectESDSL(ctx, query,
	&coresignal.IterBulkCollectESDSLParams{Limit: new(1000)}) {
}
```

### Multi-source Jobs Data

```go
jobs := client.JobMultiSource

// Collect one record
job, err := jobs.CollectByID(ctx, 424242, nil)
job, err = jobs.CollectByID(ctx, 424242, &coresignal.JobCollectParams{Fields: []string{"id", "title", "company_name"}})

// Search with an Elasticsearch DSL query
query := map[string]any{"match_phrase": map[string]any{"title": "product manager"}}
ids, err := jobs.SearchESDSL(ctx, query, nil)
previews, err := jobs.SearchESDSLPreview(ctx, query, nil)

// Semantic search
found, err := jobs.SemanticSearchESDSL(ctx, query, nil)

// Every search, page after page
for id, err := range jobs.IterSearchESDSL(ctx, query, nil) {
}
for id, err := range jobs.IterSemanticSearchESDSL(ctx, query, nil) {
}
for preview, err := range jobs.IterSearchESDSLPreview(ctx, query,
	&coresignal.IterSearchESDSLPreviewParams{MaxPages: new(2)}) {
}

// Search and collect the full records in one call
result, err := jobs.SearchAndCollect(ctx, query, "_score", 10, nil)

// Collect many records
collected, err := jobs.CollectManyByID(ctx, []int64{424242, 424243}, nil)

// Bulk Collect
started, err := jobs.BulkCollectIDs(ctx, []int64{424242, 424243}, nil)
started, err = jobs.BulkCollectESDSL(ctx, query, &coresignal.BulkCollectESDSLParams{Limit: new(1000)})

// Bulk Collect in one call
for job, err := range jobs.IterBulkCollectIDs(ctx, []int64{424242, 424243}, nil) {
}
for job, err := range jobs.IterBulkCollectESDSL(ctx, query,
	&coresignal.IterBulkCollectESDSLParams{Limit: new(1000)}) {
}
```

### Company Posts

Post IDs are long numbers. The searches return them as strings, and `Collect` and `CollectMany` take them as those
strings. Collecting a post costs 1 credit; the searches are free. Posts have no preview and no Bulk Collect. The
Posts filters do not take `coresignal.Null`: `SearchFilter` and `IterSearchFilter` give an error wrapping
`coresignal.ErrInvalidArgument` for one before any request, so leave a filter unset to search without it.
`SearchAndCollect` and `SearchFilterAndCollect` work as on the multi-source datasets (see
[Searching and collecting](#searching-and-collecting)) and keep the post IDs as strings, in a
`coresignal.PostSearchAndCollectResult` whose `Resume` is a `*coresignal.PostSearchAndCollectResume`.

```go
companyPosts := client.CompanyPost

// Collect one post
post, err := companyPosts.Collect(ctx, "7535541960690840123", nil) // by ID, as the searches return it
post, err = companyPosts.Collect(ctx, "7535541960690840123", &coresignal.PostCollectParams{
	Fields: []string{"id", "article_body", "date_published"},
})

// Search with an Elasticsearch DSL query
query := map[string]any{"match": map[string]any{"article_body": "hiring"}}
postIDs, err := companyPosts.SearchESDSL(ctx, query, &coresignal.SearchESDSLParams{Sort: []string{"id"}})

// Search with filters
filters := coresignal.PostCompanyFilters{
	ArticleBody:      coresignal.Value("hiring"),
	DatePublishedGte: coresignal.Value("2026-01-01"),
}
postIDs, err = companyPosts.SearchFilter(ctx, filters, nil)

// Every search, page after page
for postID, err := range companyPosts.IterSearchESDSL(ctx, query, nil) {
}
for postID, err := range companyPosts.IterSearchFilter(ctx, filters,
	&coresignal.SearchFilterParams{Sort: new("id")}) {
}

// Collect many posts
collected, err := companyPosts.CollectMany(ctx, postIDs.Data, nil)

// Search and collect in one call
run, err := companyPosts.SearchAndCollect(ctx, query, "id", 100, nil)
for _, record := range run.Records {
	fmt.Println(record.ID) // the post ID, as a string
}
run, err = companyPosts.SearchFilterAndCollect(ctx, filters, "last_updated", 100, nil)
```

### Employee Posts

The same functions as Company Posts, with the employee posts filters.

```go
employeePosts := client.EmployeePost

// Collect one post
post, err := employeePosts.Collect(ctx, "7535547851901280123", nil)
post, err = employeePosts.Collect(ctx, "7535547851901280123", &coresignal.PostCollectParams{
	Fields: []string{"id", "author_name", "article_body"},
})

// Search with an Elasticsearch DSL query
query := map[string]any{"match": map[string]any{"article_body": "product launch"}}
postIDs, err := employeePosts.SearchESDSL(ctx, query, nil)

// Search with filters
filters := coresignal.PostEmployeeFilters{
	CommentsBody:     coresignal.Value("congratulations"),
	DatePublishedGte: coresignal.Value("2026-01-01"),
}
postIDs, err = employeePosts.SearchFilter(ctx, filters, nil)

// Every search, page after page
for postID, err := range employeePosts.IterSearchESDSL(ctx, query, nil) {
}
for postID, err := range employeePosts.IterSearchFilter(ctx, filters, nil) {
}

// Collect many posts
collected, err := employeePosts.CollectMany(ctx, postIDs.Data, nil)

// Search and collect in one call
run, err := employeePosts.SearchAndCollect(ctx, query, "id", 100, nil)
run, err = employeePosts.SearchFilterAndCollect(ctx, filters, "last_updated", 100, nil)
```

## Responses

A function that sends one request and returns its data, such as `CollectByID` or `SearchESDSL`, returns a
`*Response`:

| Field | What it holds |
| --- | --- |
| `Data` | The response body, decoded into Go types. |
| `Body` | The response body, exactly as the API sent it. |
| `CreditsRemaining` | Remaining credit balance after this request. |
| `CreditsCharged` | Credits this request deducted, or `nil` when the API did not send them. |
| `TotalResults`, `TotalPages` | Total number of matching results and pages. |
| `NextPageAfter` | The cursor for the next page of a search, or `nil` on the last page. |
| `SnapshotToken` | The token that keeps preview pages on one snapshot of the results. |
| `CorrelationID` | The ID of this request, to give support, or `nil` when the API did not send one. |
| `Header`, `StatusCode`, `Attempts` | All headers, the status code, and how many times the request was sent. |

A header the API did not send gives `nil`. The record, preview and filter types are generated from the API's public
specification. Every field of a record is optional: a pointer that is `nil` when the field is missing, or a slice or
map. A field the API added after this version of the SDK is only in `Body`, and so is a value whose type `Data` cannot
hold, such as text where a number was expected: the call still succeeds. Fields named after the professional network
are left out of the types; read them from `Body` with `encoding/json`.

## Paging

A search returns up to 1,000 IDs per page. Each search function has an `Iter` version that follows the API's
`NextPageAfter` cursor for you, in a `range` loop:

```go
query := map[string]any{"match": map[string]any{"industry": "Software Development"}}

for id, err := range client.CompanyMultiSource.IterSearchESDSL(ctx, query, nil) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id) // one ID at a time; each page is requested when the loop needs it
}
```

A page that fails gives its error after the IDs of the pages before it, and ends the loop. Leaving the loop sends no
more requests, and each loop starts again from the first page. To work one page at a time, with each page's headers,
pass `NextPageAfter` back as `After`:

```go
params := &coresignal.SearchESDSLParams{}
for {
	page, err := client.CompanyMultiSource.SearchESDSL(ctx, query, params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(page.Data), "IDs on this page")
	if page.NextPageAfter == nil || len(page.Data) == 0 {
		break
	}
	params.After = page.NextPageAfter
}
```

Preview iterators page through one snapshot of the results, up to page 50. Each preview page is charged
([Credits](https://docs.coresignal.com/api-introduction/credits)), and without `MaxPages` a preview iterator requests
up to 50 pages. `MaxPages` limits how many pages are requested:

```go
for preview, err := range client.CompanyMultiSource.IterSearchESDSLPreview(ctx, query,
	&coresignal.IterSearchESDSLPreviewParams{MaxPages: new(2)}) {
	if err != nil {
		log.Fatal(err)
	}
	if preview.CompanyName != nil {
		fmt.Println(*preview.CompanyName)
	}
}
```

## Searching and collecting

`SearchAndCollect` searches with an Elasticsearch DSL query and collects the full record of each match, in the order
of `sort`, until it has `maxRecords` records:

```go
query := map[string]any{"match": map[string]any{"company_name": "Example"}}

result, err := client.CompanyMultiSource.SearchAndCollect(ctx, query, "_score", 10, nil) // the 10 best matches
if err != nil {
	log.Fatal(err)
}
for _, record := range result.Records {
	if record.Data.CompanyName != nil {
		fmt.Println(record.ID, *record.Data.CompanyName)
	}
}
if result.StoppedBy != nil {
	fmt.Println("stopped early:", result.StoppedBy) // a 402, for one: err is nil, the error is here
}
// result.TotalResults: how many companies the query matched
// result.CreditsUsed: the credits this call used
```

- `sort` is one field name, sent as given, such as `"_score"` for the best matches first or `"id"`. A query with its
  own `sort`, a blank `sort` or a `maxRecords` below 1 gives an error wrapping `coresignal.ErrInvalidArgument`.
- Each record uses one `CollectByID` request, charged like any other. A record that cannot be collected, such as one
  removed since the search, is in `result.Errors`, and the next match is taken instead.
- Requests are spaced to `RequestsPerSecond`, 5 by default. Set it to your plan's rate limit.
- A `*PaymentRequiredError`, `*AuthenticationError`, `*RateLimitError`, `*TransportError`, `*RequestValidationError`,
  a third `*ServerError` in a row, an error from a search request or a context that is done stops the run. It returns
  the records collected so far, with the error in `result.StoppedBy`, and the records that failed last are tried first
  when it is resumed. A record whose request may have reached the API before the connection failed is in
  `result.Errors` instead, so a resume does not send it again.
- A `*RequestValidationError` before any record was collected, such as for a misspelled field in `Fields`, is returned
  as the error.
- `result.Resume` carries on where the run stopped, after an error or to collect the next `maxRecords` records. Pass
  it as `Resume` with the same query and sort. It is `nil` when every match was tried; passing that `nil` back starts a
  new search. It can be written as JSON with `encoding/json` and read back, to carry on in a later run of your program:

```go
companies := client.CompanyMultiSource
var collected []coresignal.CollectedRecord[int64, coresignal.MultiSourceCompanyResponseModel]

result, err := companies.SearchAndCollect(ctx, query, "id", 500, nil)
for err == nil {
	collected = append(collected, result.Records...)
	if result.StoppedBy != nil || result.Resume == nil {
		break
	}
	result, err = companies.SearchAndCollect(ctx, query, "id", 500, // the next 500
		&coresignal.CompanySearchAndCollectParams{Resume: result.Resume})
}
if err != nil {
	log.Fatal(err)
}
if result.StoppedBy != nil {
	log.Println("stopped early:", result.StoppedBy) // collected holds the records from before the error
}
```

For company and employee data, `SearchFilterAndCollect` does the same with the filters of `SearchFilter` instead of a
query. Supported `sort` values are `"id"` and `"last_updated"`:

```go
result, err := client.CompanyMultiSource.SearchFilterAndCollect(ctx, coresignal.MultiSourceCompanyFilters{
	HQCountryISO2: coresignal.Value("US"),
	Industry:      coresignal.Value("Software Development"),
}, "last_updated", 100, nil)
```

## Agentic Search

`client.AgenticSearch.GetQueryByNLQuery` turns a plain-English prompt into an Elasticsearch DSL query and counts the
records it matches, before collecting any. Check the count, then collect as many records as you need:

```go
found, err := client.AgenticSearch.GetQueryByNLQuery(ctx, "Software companies in Germany with more than 200 employees",
	&coresignal.GetQueryByNLQueryParams{Entity: coresignal.AgenticSearchCompany})
if err != nil {
	log.Fatal(err)
}
if found.TotalResults != nil {
	fmt.Println(*found.TotalResults) // how many companies the query matches
}

result, err := client.CompanyMultiSource.SearchAndCollect(ctx, found.Query, found.Sort, 100, nil)
```

- `Mode` is `coresignal.AgenticSearchFast`, optimized for speed and the default, or `coresignal.AgenticSearchAdvanced`,
  for more complex prompts and slower. Both take the same settings and return the same result.
- `Entity` is `coresignal.AgenticSearchEmployee`, `AgenticSearchCompany` or `AgenticSearchJob`, or
  `AgenticSearchAuto` to detect it from the prompt. Without it, employee data is searched. `Threshold`, from 0 to 1,
  is the minimum similarity for a synonym to be added to the search.
- Generating the query is charged ([Pricing](https://docs.coresignal.com/pricing)). The search that counts its
  matches is not. If that search fails, the query is still returned, with the error in `found.SearchError` and
  `found.TotalResults` set to `nil`.
- `found.Query` has no sort. The field the query sorts by is in `found.Sort`, or `"_score"` when it names none.
- `100` as `maxRecords` collects the first 100 matches in the order of `found.Sort`. They are the top 100 by a field
  only when the prompt asks for that order, such as "the 100 largest software companies in Germany by employee
  count". Otherwise the sort is `"_score"`, which ranks records by how well they match the query, not by size, date or
  any other field.
- Every sort field except `id` sorts in descending order, and `id` in ascending order. A prompt that asks for the
  smallest, fewest or oldest records still gets the largest, most or newest first, or the `"_score"` order.

`found.Entity` names the data the query searches. With `AgenticSearchAuto`, collect from the dataset it names. When
the account runs out of credits, top up and carry on with `Resume`: running the query again would pay again for the
records already collected.

```go
found, err := client.AgenticSearch.GetQueryByNLQuery(ctx, "Data engineers in Berlin",
	&coresignal.GetQueryByNLQueryParams{Entity: coresignal.AgenticSearchAuto})
if err != nil {
	log.Fatal(err)
}

switch found.Entity {
case coresignal.AgenticSearchEmployee:
	result, err := client.EmployeeMultiSource.SearchAndCollect(ctx, found.Query, found.Sort, 500, nil)
	if err != nil {
		log.Fatal(err)
	}
	if _, noCredits := errors.AsType[*coresignal.PaymentRequiredError](result.StoppedBy); noCredits {
		// top up the account, then collect the rest
		rest, err := client.EmployeeMultiSource.SearchAndCollect(ctx, found.Query, found.Sort,
			500-len(result.Records), &coresignal.EmployeeSearchAndCollectParams{Resume: result.Resume})
	}
case coresignal.AgenticSearchCompany:
	result, err := client.CompanyMultiSource.SearchAndCollect(ctx, found.Query, found.Sort, 500, nil)
case coresignal.AgenticSearchJob:
	result, err := client.JobMultiSource.SearchAndCollect(ctx, found.Query, found.Sort, 500, nil)
}
```

## Collecting many records

`CollectManyByID` collects a list of records by ID in the order given, and `CollectMany` by profile URL or shorthand
name. Each one is one collect request, charged like any other:

```go
result, err := client.CompanyMultiSource.CollectManyByID(ctx, []int64{12345, 12346, 12347},
	&coresignal.CompanyCollectManyParams{Fields: []string{"id", "company_name"}})
if err != nil {
	log.Fatal(err)
}

for _, record := range result.Records {
	fmt.Println(record.ID) // 12345, 12347
}
for id, err := range result.Errors {
	fmt.Println(id, err) // 12346 coresignal: 404 ...
}
fmt.Println(result.NotCollected) // the IDs not tried after the run stopped
fmt.Println(result.StoppedBy)    // the error that stopped the run, or nil
```

- Each record is collected once, even when its ID is given twice. With `CollectMany`, keys that send the same
  request, such as a URL with and without a `#` fragment, are collected once.
- A semantic search's IDs are in `Data.Results` of its response, so pass those.
- An ID that fails does not stop the others. A `*PaymentRequiredError`, `*AuthenticationError` or `*RateLimitError`
  does, and so does a third `*ServerError` in a row or a context that is done: later IDs would fail the same way, so
  they are listed in `NotCollected`. The error that stopped the run is in `result.StoppedBy` too.
- The results come back when the run ends. Collect long lists in batches, for example, one search page at a time, and
  keep each batch's records before the next page:

```go
var collected []coresignal.CollectedRecord[int64, coresignal.MultiSourceCompanyResponseModel]
params := &coresignal.SearchESDSLParams{}
for range 3 { // the first 3 pages
	page, err := client.CompanyMultiSource.SearchESDSL(ctx, query, params)
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.CompanyMultiSource.CollectManyByID(ctx, page.Data, nil)
	if err != nil {
		log.Fatal(err)
	}
	collected = append(collected, result.Records...)
	if page.NextPageAfter == nil {
		break
	}
	params.After = page.NextPageAfter
}
```

## Credit limit

`CollectManyByID`, `CollectMany`, `SearchAndCollect` and `SearchFilterAndCollect` take `MaxCredits` in their params,
the most credits the run may be charged:

```go
query := map[string]any{"match": map[string]any{"company_name": "Example"}}
result, err := client.CompanyMultiSource.SearchAndCollect(ctx, query, "_score", 1000,
	&coresignal.CompanySearchAndCollectParams{MaxCredits: new(500)})
if err != nil {
	log.Fatal(err)
}

if limit, ok := errors.AsType[*coresignal.CreditLimitError](result.StoppedBy); ok {
	fmt.Println(limit.CreditsCharged) // the credits the run was charged
}
```

- The run adds up the `x-credits-charged` header of its collects. Before each request, it checks whether the credits
  charged so far plus the charge of the last collect would go over `MaxCredits`, and stops without sending it if so.
- The first collect is always sent, since its charge is not known before. With a `MaxCredits` lower than the charge of
  one record, the run stops after the first record.
- A stopped run returns a `*coresignal.CreditLimitError` in `result.StoppedBy`, and `err` is nil. It matches
  `coresignal.ErrCreditLimit` with `errors.Is`.
  `SearchAndCollect` and `SearchFilterAndCollect` keep the IDs they did not collect in `result.Resume`, and
  `CollectManyByID` and `CollectMany` list them in `result.NotCollected`.
- A collect that fails without a response, such as after a read timeout, may still have been charged but is not
  counted. `SearchAndCollect` stops there; `CollectManyByID` and `CollectMany` go on with the next ID.
- Each run counts only its own charges: a resumed run starts again from 0.
- Without `MaxCredits`, the run has no limit. A `MaxCredits` lower than 1 gives an error wrapping
  `coresignal.ErrInvalidArgument` before any request.

## Bulk Collect

Bulk Collect gets many records in one request: up to 10,000 records by ID, or the records an Elasticsearch DSL query
matches. The API prepares them as files. `IterBulkCollectIDs` and `IterBulkCollectESDSL` do every step in one call and
give the records one by one in a range loop: each `coresignal.BulkRecord` has the fields its type knows in `Data`,
and the record exactly as the API sent it in `Body`, with the same fields as `CollectByID`. Leave the loop with `break`,
not `log.Fatal`, so the temporary file is deleted:

```go
file, err := os.Create("companies.jsonl")
if err != nil {
	log.Fatal(err)
}
defer file.Close()
var failed error
for company, err := range client.CompanyMultiSource.IterBulkCollectESDSL(ctx, query,
	&coresignal.IterBulkCollectESDSLParams{Limit: new(1000)}) {
	if err == nil {
		_, err = file.Write(append(company.Body, '\n'))
	}
	if err != nil {
		failed = err
		break
	}
}
if failed != nil {
	log.Fatal(failed)
}
```

- They start the request, wait for its files, download each file to a temporary file, deleted after, and read the
  records out of it, so a large export is never in memory at once.
- `IterBulkCollectIDs` collects each ID once. More than 10,000 IDs are sent as several requests of up to 10,000, one
  after another: the next starts only once the loop has gone through the records of the one before, so leaving the
  loop early starts no more requests. Each request is charged when it starts.
- A request that fails, such as one the account does not have enough credits for, ends the loop with its error after the
  records of the requests before it; with several requests, one that matched no records is skipped. When no request
  matched any records, the error matches `coresignal.ErrNoRecords` with `errors.Is` and wraps the API's
  `*NotFoundError`, so `errors.As` with `*NotFoundError` still matches it, and you can tell an empty result from a
  failure: any other 404, such as a file that is not found, is a plain `*NotFoundError`. Once a request has started,
  its other errors name it and wrap the error, such as
  `coresignal.ErrFilesNotReady`, so `Client.DataRequests` can still wait for it and download its files. Each range loop
  over the sequence starts its requests again, and they are charged again.

```go
var companies []json.RawMessage
var failed error
for company, err := range client.CompanyMultiSource.IterBulkCollectESDSL(ctx, query,
	&coresignal.IterBulkCollectESDSLParams{Limit: new(100)}) {
	if err != nil {
		failed = err
		break
	}
	companies = append(companies, company.Body)
}
if errors.Is(failed, coresignal.ErrNoRecords) {
	fmt.Println("The query matched no companies")
} else if failed != nil {
	log.Fatal(failed)
}
```

Set `OnProgress` to see how a wait is going. It is called with a `coresignal.WaitProgress` after each check that finds
a request's files not ready yet: the request's `RequestID`, the number of checks so far as `Polls`, and the time waited
as `Waited`. An error it returns ends the wait. `WaitForFilesParams` takes it too:

```go
params := &coresignal.IterBulkCollectIDsParams{
	OnProgress: func(progress coresignal.WaitProgress) error {
		log.Printf("Request %s: not ready after %v", progress.RequestID, progress.Waited.Round(time.Second))
		return nil
	},
}
for company, err := range client.CompanyMultiSource.IterBulkCollectIDs(ctx, []int64{12345, 12346}, params) {
	if err != nil {
		log.Print(err)
		break
	}
	fmt.Println(string(company.Body))
}
```

To keep the files as the API sends them, run the steps yourself: start a request on a dataset, wait for its files,
then save them:

```go
started, err := client.CompanyMultiSource.BulkCollectESDSL(ctx, query,
	&coresignal.BulkCollectESDSLParams{Limit: new(1000)})
if err != nil {
	log.Fatal(err)
}
if started.Data.RequestID == nil {
	log.Fatal("the API returned no request ID")
}
requestID := *started.Data.RequestID

files, err := client.DataRequests.WaitForFiles(ctx, requestID, nil)
if err != nil {
	log.Fatal(err)
}
for _, name := range files {
	file, err := os.Create(path.Base(name))
	if err != nil {
		log.Fatal(err)
	}
	err = client.DataRequests.Download(ctx, requestID, name, file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		log.Fatal(err)
	}
}
```

- `BulkCollectIDs` takes up to 10,000 IDs, each given once. `BulkCollectESDSL` takes the same query as `SearchESDSL`.
  A request that matches more than 10,000 records fails, so set a `Limit` for a broad query.
- Credits are deducted for the records a request matches, as the
  [Bulk Collect](https://docs.coresignal.com/api-introduction/requests/bulk-collect) page describes.
- Set `WebhookURL` to get notified when the data request is ready.
- A `BulkCollectESDSL` request identical to one still in progress, with the same query, `Limit` and `WebhookURL`,
  gives an `*APIError` with status 409. Any other repeat, a repeated `BulkCollectIDs` included, starts a new request
  that is charged again, so a request sent again after a `*TransportError` may be charged twice.
- `WaitForFiles` checks every 10 seconds, and gives an error wrapping `coresignal.ErrFilesNotReady` after half an hour.
  Change that with `PollInterval` and `MaxWait`. The request keeps running, so calling it again waits for the same
  request.
- `Download` writes a file as the API sends it, gzip-compressed JSON, into any `io.Writer`, such as an `*os.File` or a
  `bytes.Buffer`, as it arrives. A download that fails leaves what had arrived, so start again with an empty
  destination. Each file can be downloaded for 30 days.

`Files` checks once, without waiting. Its `Data.DataRequestFiles` lists the files once the data is ready, with status
200, and is empty before that, with status 202:

```go
check, err := client.DataRequests.Files(ctx, requestID)
if err != nil {
	log.Fatal(err)
}
fmt.Println(check.StatusCode, check.Data.DataRequestFiles)
```

## Errors and retries

When the API answers with an error status, the error is one of these types, with the API's own message in `Message`,
and its `StatusCode`, `Body` and `Header`. Each one wraps an `*APIError`, so `errors.As` or `errors.AsType` with
`*coresignal.APIError` matches them all:

| Error | Status |
| --- | --- |
| `*RequestValidationError` | 400, 422 |
| `*AuthenticationError` | 401, 403 |
| `*PaymentRequiredError` | 402 |
| `*NotFoundError` | 404 |
| `*RateLimitError` | 429 |
| `*ServerError` | 500 and above |
| `*APIError` | Any other error status |

A 401, 402, 403 or 429 error also has a `Hint` that says what to do next, such as checking the API key or getting
more credits, and `Error()` prints it after the API's message. Any other error has an empty `Hint`.

Every `*APIError` also has `CorrelationID`, the ID of the request, or `nil` when the response did not carry one.
Include it when you contact support about the call.

A `*TransportError` means no complete answer came back, for example because the connection failed or the response
was not JSON. `errors.Is(err, context.DeadlineExceeded)` is true when a request ran out of time. An argument or setting
the SDK cannot use, such as a missing API key in `NewClient`, gives an error wrapping `coresignal.ErrInvalidArgument`
before any request. `coresignal.ErrFilesNotReady` and `coresignal.ErrUnexpectedResponse` mark the files of a Bulk
Collect request that are not ready yet, and an answer Agentic Search cannot use. `coresignal.ErrNoRecords` marks the
404 of a Bulk Collect in one call that matched no records.

```go
_, err := client.CompanyMultiSource.CollectByID(ctx, 12345, nil)
if _, notFound := errors.AsType[*coresignal.NotFoundError](err); notFound {
	fmt.Println("No such company")
} else if noCredits, ok := errors.AsType[*coresignal.PaymentRequiredError](err); ok {
	fmt.Println(noCredits.Message)
}
```

A request is retried automatically only when it cannot have run: a 429 or 503 response, or a failure before a connection
was made, such as a refused connection or a connection timeout. Before each retry the client waits a random time between
half and all of a delay that starts at 0.5 seconds and doubles each time, up to 60 seconds, so clients that fail
together do not all retry at once. When the API says how long to wait, the client waits exactly that long instead; when
that is more than 60 seconds, the request is not retried and the error is returned at once, with the wait in
`RetryAfter`. Any other failure is returned at once, so your code decides whether to send the request again.

By default a request is retried up to 2 times, and each step of a request may take up to 60 seconds. Unless you pass
`WithHTTPClient`, connecting may take up to 10 seconds. The timeout is for each step, not the whole request: give the
context a deadline for that.
Change the defaults on the client, or for one request:

```go
client, err := coresignal.NewClient(coresignal.WithTimeout(30*time.Second), coresignal.WithMaxRetries(5))
company, err := client.CompanyMultiSource.CollectByID(ctx, 12345, nil,
	coresignal.WithTimeout(2*time.Minute), coresignal.WithMaxRetries(0))
```

`WithHTTPClient` sends the requests through your own `http.Client`, for example one that goes through a proxy. The
client never follows redirects, so the API key never goes to another host. Without `WithHTTPClient`, the client
speaks HTTP/1.1, unless your program has replaced `http.DefaultTransport` with another kind of RoundTripper or given
it a TLS dialer of its own.

## Debug log

Pass `WithLogger` a `*slog.Logger`, and the client logs one record at the `Debug` level for each attempt at a request.
Without it, nothing is logged:

```go
logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
client, err := coresignal.NewClient(coresignal.WithLogger(logger))
company, err := client.CompanyMultiSource.CollectByID(ctx, 12345, nil)
// level=DEBUG msg="GET /cdapi/v2/company_multi_source/collect/12345: 429 in 84ms, attempt 1, retrying in 372ms" ...
// level=DEBUG msg="GET /cdapi/v2/company_multi_source/collect/12345: 200 in 212ms, attempt 2" ...
```

When the attempt's answer carries a correlation ID, the message names it after the attempt number, such as
`attempt 1, correlation ID 8f14e45fceea167a5a36dedd4bea2543`, so the ID of every attempt is in the log, not only the
last one's.

The message of a record is a readable line, and its attributes are the parts of that line: `method`, `path`, `attempt`,
`status_code`, `correlation_id`, `duration`, `retry_in`, the wait before the next attempt, and `error`, the text of a
failure that got no response. An attribute that does not apply is left out. The path is logged without its query string,
also inside the text of a failure, and a collect by profile URL or shorthand name shows `<profile>` in its place, so a
record never holds what you searched or collected by, the API key, or a request or response body.

## Versioning

The SDK follows [Semantic Versioning](https://semver.org/), and each release is a tag of this repository, such as
`v0.1.0`: `go get github.com/Coresignal-com/coresignal-sdk-go@v0.1.0` fetches that release. `coresignal.Version`
holds the version.

- While the version is 0.x, a release that breaks the SDK's interface raises the minor version. From 1.0.0 on, it
  raises the major version.
- The interface is `Client`, `NewClient` and its options, the endpoint groups (`CompanyMultiSource`,
  `EmployeeMultiSource`, `JobMultiSource`, `CompanyPost`, `EmployeePost`, `DataRequests` and `AgenticSearch`), their
  functions and parameter structs, `Response`, `Filter` with `Value`, `Values` and `Null`, `CollectedRecord`,
  `CollectManyResult`, `SearchAndCollectResult`, `SearchAndCollectResume`, `NLQueryResult`, the `AgenticSearchMode` and
  `AgenticSearchEntity` constants, the types the SDK writes by hand, such as `SemanticSearchResult` and
  `DataRequestCreated`, and the errors.
- What the SDK generates from the API's specification follows the API: the record, preview and filter types of each
  dataset, their fields and the `bundle` constants. When the API adds, removes or renames one of these, the SDK
  changes with it without a major release.
- A function, field or parameter is removed only after its doc comment has marked it `Deprecated:`, naming its
  replacement, for at least one minor release.
- The SDK supports the two latest Go releases. The Go version it needs is raised only in a minor release.
- A release candidate, such as `v0.1.0-rc.1`, is a pre-release: once a final release exists, `go get` with `@latest`
  takes the newest final release, and a release candidate only when asked for by name. `go get` without a version
  does the same, except that it keeps a newer release candidate the project already uses.
- A published version never changes. A bad one is retracted in `go.mod` by the next final release, and `go get`
  skips a retracted version unless asked for it by name.

Every release is listed in the
[changelog](https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/CHANGELOG.md).

## Support

Do you have questions about setting the SDK up or about our pricing?
[Contact us](https://coresignal.com/contact-us/?utm_source=sdk_readme&utm_medium=referral&utm_campaign=sdk_launch_go&utm_content=contact_us).

## About Coresignal

[Coresignal](https://coresignal.com/?utm_source=sdk_readme&utm_medium=referral&utm_campaign=sdk_launch_go&utm_content=homepage)
is a public web data provider that offers multi-source data on companies, jobs, and employees for organizations
worldwide in investment, sales tech, HR tech, market research, and beyond.

## License

MIT. See [LICENSE](https://github.com/Coresignal-com/coresignal-sdk-go/blob/main/LICENSE).

# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.2.0 - 2026-12-18

### Added

- `CorrelationID` on `Response` and on `APIError`, so on every status error: the ID of the request, from the
  `x-correlation-id` header, to include when you contact support about a call. It is `nil` when the API did not send
  the header. The debug record of each attempt names that attempt's correlation ID too, in its message and as
  `correlation_id`.
- `Client.CompanyPost` and `Client.EmployeePost` for Posts: `Collect`, `SearchESDSL`, `SearchFilter`, their `Iter`
  versions and `CollectMany`, with types for the posts and their filters, such as `PostCompanyResponseModel` and
  `PostCompanyFilters`. The searches return post IDs as strings, as the API sends them, and `Collect` and `CollectMany`
  take a post ID as a string of digits. `CollectMany` takes a `*PostCollectManyParams`. The schemas both posts groups
  use get the name of their group in front, such as `PostCompanyCommentItem` and `PostEmployeeCommentItem`. A Posts
  filter does not take `Null`. Every field of the filter types carries the API's description of that filter.
- `IterBulkCollectIDs` and `IterBulkCollectESDSL` on every dataset do a Bulk Collect in one call: they start the
  request, wait for its files, download each file to a temporary file and give the records one by one in a range loop,
  each as a `BulkRecord` with the typed `Data` and the whole `Body`. Each ID is collected once, and more than 10,000 IDs
  are sent as several requests of up to 10,000, one after another, each charged when it starts. When nothing matched,
  their error matches the new `ErrNoRecords` with `errors.Is` and wraps the API's `*NotFoundError`, so `errors.As` with
  `*NotFoundError` still matches it; any other 404, such as a file that is not found, stays a plain `*NotFoundError`.
- `WithLogger` takes a `*slog.Logger`, which gets one record at the `Debug` level for each attempt at a request: a
  readable line with the method, the path without its query string, the status or the failure, how long it took, the
  attempt number and the wait before the next attempt, also as attributes. A record never holds the API key or a
  body.
- `IsDeleted` in `MultiSourceCompanyFilters` and `MultiSourceEmployeeFilters`: 1 finds only deleted records, 0 only
  records that are not deleted. `MultiSourceCompanyResponseModel` has a `ProcessedAt` field.
- `ExperienceItem` in the multi-source employee types has the `City`, `State`, `Country`, `Latitude`, `Longitude`,
  `CompanyShorthandName`, `CreatedAt` and `UpdatedAt` fields, and `EducationItem` has `InstitutionShorthandName`,
  `CreatedAt` and `UpdatedAt`.
- `APIError.Hint` says what to do next for a 401, 402, 403 or 429, such as checking the API key or getting more
  credits, and `Error()` prints it after the API's message. It is empty for any other status.
- `OnProgress` in `WaitForFilesParams`, `IterBulkCollectIDsParams` and `IterBulkCollectESDSLParams` is called with a
  `WaitProgress` after each check that finds a request's files not ready yet: the request's ID, the checks so far and
  the time waited. An error it returns ends the wait.
- `SearchAndCollect` and `SearchFilterAndCollect` on `Client.CompanyPost` and `Client.EmployeePost` keep the post
  IDs as strings: they return a `PostSearchAndCollectResult`, whose `Resume` is a `PostSearchAndCollectResume`.
- `MaxCredits` in the params of `CollectManyByID`, `CollectMany`, `SearchAndCollect` and `SearchFilterAndCollect` of
  every dataset: the run adds up the `x-credits-charged` header of its collects and stops before a collect that would
  take them over the limit, judged by the charge of the last collect. The first collect is always sent. The run returns
  the new `*CreditLimitError`, which matches the new `ErrCreditLimit` with `errors.Is`, as `StoppedBy`, with the IDs it
  did not collect in `Resume` or `NotCollected`. A `MaxCredits` lower than 1 gives an error wrapping
  `ErrInvalidArgument` before any request.
- `CollectManyResult.StoppedBy`: the error that stopped a `CollectManyByID` or `CollectMany` run, or `nil`.
- Recipes in `examples/`: list building, CSV enrichment and bulk export, each a complete program that reads the API key
  from `CORESIGNAL_API_KEY`. The README links them.

### Changed

- `CollectManyByID` and `CollectMany` of the multi-source datasets take the new `CompanyCollectManyParams`,
  `EmployeeCollectManyParams` and `JobCollectManyParams`, which have the fields of the collect params and
  `MaxCredits`. A call that passes a `*CompanyCollectParams`, `*EmployeeCollectParams` or `*JobCollectParams` to them
  must switch to the new type; `nil` still works. `CollectByID` and `Collect` keep their params.
- `Error()` of an `APIError` for a 401, 402, 403 or 429 ends with its hint, such as
  `coresignal: 401 Invalid API key. Hint: Check that the API key passed to the client, or in CORESIGNAL_API_KEY, is
  valid.` A full stop goes between the server's message and the hint when the message has none. `Message` is unchanged.
- Every function that takes an Elasticsearch DSL query gives an error wrapping `ErrInvalidArgument` before any request
  for a query with a top-level `query` key. That is a whole request body, which the API does not accept: pass the
  query inside it, the value of that key.
- The search functions, their iterators and `SearchAndCollect` give an error wrapping `ErrInvalidArgument` before any
  request for a query longer than 15,000 bytes as compact UTF-8 JSON, the API's limit of 15,000 characters as the SDK
  counts it. When most of the query is a `terms` list on `id`, the message points to `CollectManyByID` and
  `BulkCollectIDs`. `BulkCollectESDSL` does not check the length.
- Before a retry, the client waits a random time between half and all of its backoff delay, which still starts at
  0.5 seconds and doubles up to 60, so clients that fail together do not retry together. A wait the API asks for
  with `Retry-After` stays exact.
- `SearchAndCollectResult[R]` and `SearchAndCollectResume` are now aliases of the generic
  `SearchAndCollectResultOf[K, R]` and `SearchAndCollectResumeOf[K]` with `int64` IDs. Code that uses them compiles
  as before, but `%T` and reflection show the generic name, such as `coresignal.SearchAndCollectResumeOf[int64]`.

### Fixed

- A `SearchAndCollect` or `SearchFilterAndCollect` resume whose `Pending` lists the same ID twice collects it once.
  For Posts, the same post ID written in two forms, such as with leading zeros, counts as one.

## 0.1.0 - 2026-12-07

### Added

- A README with installation, authentication, examples of every function of each dataset, responses, paging,
  searching and collecting, Agentic Search, collecting many records, Bulk Collect, errors and retries, and the
  versioning policy, and `Example` functions shown on pkg.go.dev.
- `Client` for Go 1.26 or newer, with no dependencies outside the standard library, safe for concurrent use.
  `NewClient` takes the API key from `WithAPIKey` or the `CORESIGNAL_API_KEY` environment variable. `WithBaseURL` sets
  the address of the API without `/cdapi`, `https://api.coresignal.com` by default, and `WithHTTPClient` the
  `http.Client` that sends the requests; without it, the client speaks HTTP/1.1, unless the program replaced
  `http.DefaultTransport` with another kind of RoundTripper or gave it a TLS dialer of its own. Redirects are not
  followed, and printing a client never shows its API key. `CloseIdleConnections` closes the connections the client
  keeps open between requests.
- `WithTimeout`, 60 seconds for each step of a request by default, and `WithMaxRetries`, 2 by default, set on the
  client or for one request. Without `WithHTTPClient`, connecting is also limited to 10 seconds.
- Automatic retries only for requests that cannot have run: 429 and 503 responses, and failures before a connection
  was made, such as refused connections and connection timeouts. The wait starts at 0.5 seconds and doubles up to 60
  seconds, and the API's `Retry-After` is followed for up to 60 seconds. Other failures are returned at once.
- Typed errors that keep the server's message unchanged, with the status, body, headers, number of attempts and the
  wait the API asked for: `RequestValidationError`, `AuthenticationError`, `PaymentRequiredError`, `NotFoundError`,
  `RateLimitError` and `ServerError`, each wrapping an `APIError`, and `TransportError` for a request without a
  complete, readable response. A request that ran out of time or that its context stopped matches
  `context.DeadlineExceeded` or `context.Canceled` with `errors.Is`. An argument the SDK cannot use gives an error
  wrapping `ErrInvalidArgument` before any request.
- `Client.CompanyMultiSource` with one function per multi-source company endpoint: `CollectByID`, `Collect` (by
  profile URL or shorthand name), `EnrichByWebsite`, `EnrichBySocialURL`, `SearchESDSL`, `SearchESDSLPreview`,
  `SearchFilter`, `SearchFilterPreview` and `SemanticSearchESDSL`. Each takes a `context.Context` first, a struct of
  the API's parameters, and request options last. A filter set with `Null` finds the companies without a value for it.
- `Client.EmployeeMultiSource` with one function per multi-source employee endpoint: `CollectByID`, `Collect`,
  `EnrichBySocialURL`, `SearchESDSL`, `SearchESDSLPreview`, `SearchFilter`, `SearchFilterPreview` and
  `SemanticSearchESDSL`. A filter set with `Null` finds the employees without a value for it.
- `Client.JobMultiSource` with one function per multi-source job endpoint: `CollectByID`, `SearchESDSL`,
  `SearchESDSLPreview` and `SemanticSearchESDSL`.
- An `Iter` version of every search function, an `iter.Seq2` for a `range` loop that gives each result. The search
  iterators follow `NextPageAfter` from page to page; the preview iterators page on one snapshot, stop after the last
  result, at an empty page, after page 50 or after `MaxPages`. A page is requested only when the loop needs it, and
  each loop starts again from the first page.
- `CollectManyByID` and `CollectMany` on every dataset that has them: they collect each record once, in the order
  given, and return a `CollectManyResult` with the records, the errors by key and the keys not tried. They stop at a
  `PaymentRequiredError`, `AuthenticationError` or `RateLimitError`, at a third `ServerError` in a row, or when the
  context is done.
- `SearchAndCollect` on every dataset: it searches with an Elasticsearch DSL query and collects the full record of
  each match in the order of `sort`, until it has `maxRecords` records, spacing its requests to `RequestsPerSecond`
  (5 by default). It returns a `SearchAndCollectResult` with the records, the errors by ID, the number of matches, the
  credits used and the error that stopped the run, if any, and a `SearchAndCollectResume` to carry on from where it
  stopped, which can be saved as JSON. `SearchFilterAndCollect` on company and employee data does the same with the
  filters of `SearchFilter`.
- `Client.AgenticSearch.GetQueryByNLQuery`: Agentic Search generates an Elasticsearch DSL query from a prompt, with
  the `AgenticSearchFast` or the `AgenticSearchAdvanced` mode, and a free search counts its matches. No record is
  collected. It returns an `NLQueryResult` with the data the query searches, the query, its sort, the count and the
  credits remaining, ready for that dataset's `SearchAndCollect`. An answer the SDK cannot use gives an error wrapping
  `ErrUnexpectedResponse`.
- Bulk Collect on every dataset: `BulkCollectIDs` for up to 10,000 IDs, and `BulkCollectESDSL` for the records a
  query matches, with an optional `Limit`. Both take an optional `WebhookURL` and return a `DataRequestCreated` with
  the `RequestID`. `Client.DataRequests` checks a request's files with `Files`, waits for them with `WaitForFiles`
  (every 10 seconds, for up to half an hour by default, then an error wrapping `ErrFilesNotReady`) and streams each
  one into an `io.Writer` with `Download`.
- Types for the records, previews and filters of each dataset, generated from the API's public specification, every
  field optional so new or missing fields never break a call, and the allowed `bundle` values as
  `MultiSourceCompanyBundle` and `MultiSourceEmployeeBundle` constants. Filters are `Filter` values set with `Value`,
  `Values` or `Null`.
- `Response` with the decoded `Data`, the `Body` exactly as the API sent it, all response headers, and typed fields
  for the credits remaining, credits charged, total results, total pages, next page cursor and snapshot token. A
  header the API did not send gives `nil`.
- `Version`, the version of the module.

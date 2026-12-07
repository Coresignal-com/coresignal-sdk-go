# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.1.0-rc.1 - 2026-12-07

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

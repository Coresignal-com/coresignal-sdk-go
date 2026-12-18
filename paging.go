package coresignal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"iter"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"
)

const (
	previewLastPage          = 50
	defaultRequestsPerSecond = 5.0
	searchPageLimit          = 1000
	maxServerErrorsInARow    = 3
)

// CollectedRecord is one record that a collect helper, such as CollectManyByID or SearchAndCollect, collected.
type CollectedRecord[K comparable, R any] struct {
	// ID is the ID, post ID, profile URL or shorthand name the record was collected by, as it was given or found.
	ID K
	// Data holds the fields of the record its type knows.
	Data R
	// Body is the record exactly as the API sent it, with any field added since.
	Body json.RawMessage
}

// CollectManyResult is what CollectManyByID or CollectMany got for the keys it was given.
//
// A key that fails does not stop the others. The run stops at a *PaymentRequiredError, an *AuthenticationError, a
// *RateLimitError, a third *ServerError in a row, or when the context is done, since later keys would fail the same
// way. With MaxCredits set, it also stops before a collect that would take the credits it was charged over the limit.
type CollectManyResult[K comparable, R any] struct {
	// Records holds the record of each collected key, in the order the keys were given.
	Records []CollectedRecord[K, R]
	// Errors holds the error of each key that failed, such as a *NotFoundError, or an error wrapping ErrInvalidArgument
	// for a key refused before any request. The key whose error stopped the run is here too.
	Errors map[K]error
	// NotCollected lists the keys the run did not try because it stopped, in the order they were given. When the
	// context is done or the next collect would go over MaxCredits, the key whose request it kept from being sent is
	// here too.
	NotCollected []K
	// StoppedBy is the error that stopped the run: a *PaymentRequiredError, an *AuthenticationError, a
	// *RateLimitError or the third *ServerError in a row, which Errors holds too, an error that matches the context's
	// error with errors.Is when the context is done, or a *CreditLimitError when the next collect would have gone over
	// MaxCredits. It is nil when the run tried every key.
	StoppedBy error
}

// SearchAndCollectResumeOf is where a SearchAndCollect or SearchFilterAndCollect run stopped, with IDs of type K:
// int64 for the multi-source datasets and string for Posts. Pass it back as Resume to carry on from there. It can be
// written as JSON and read back, to carry on in a later run of your program. A run that tried every match has none,
// and a nil Resume param starts a new search that collects, and is charged for, every record again: check a saved
// Resume for null before passing it back.
type SearchAndCollectResumeOf[K int64 | string] struct {
	// Query is the query or the filters of the run, as JSON. A resumed run must use the same ones.
	Query json.RawMessage `json:"query"`
	// Sort is the field the run sorted by. A resumed run must use the same sort.
	Sort string `json:"sort"`
	// After is the cursor of the next search page, or nil when no page is left or none was fetched yet.
	After *string `json:"after"`
	// MorePages is whether the search has pages left to fetch.
	MorePages bool `json:"more_pages"`
	// Pending lists the IDs the search found that were not collected yet, in search order.
	Pending []K `json:"pending"`
	// TotalResults is how many records the query matched, from the last search page.
	TotalResults *int `json:"total_results"`
}

// SearchAndCollectResume is where a multi-source SearchAndCollect or SearchFilterAndCollect run stopped, with the IDs
// as int64.
type SearchAndCollectResume = SearchAndCollectResumeOf[int64]

// PostSearchAndCollectResume is where a Posts SearchAndCollect or SearchFilterAndCollect run stopped, with the post IDs
// as the strings the Posts searches return.
type PostSearchAndCollectResume = SearchAndCollectResumeOf[string]

// SearchAndCollectResultOf is what SearchAndCollect or SearchFilterAndCollect got, with IDs of type K: int64 for the
// multi-source datasets and string for Posts. It holds the records in the order of the sort, and where to carry on.
type SearchAndCollectResultOf[K int64 | string, R any] struct {
	// Records holds the record of each collected ID, in the order of the sort.
	Records []CollectedRecord[K, R]
	// Errors holds the error of each ID whose record could not be collected, such as a *NotFoundError for a record
	// removed since the search. These do not count toward maxRecords.
	Errors map[K]error
	// TotalResults is how many records the query matched in all, or nil when no search page came back.
	TotalResults *int
	// CreditsUsed is the credits this run used: the balance the API reported before its first request minus the
	// balance after its last one, or nil when the API sent no balance. Other requests made with the same API key at
	// the same time are counted too.
	CreditsUsed *int
	// StoppedBy is the error that stopped the run before maxRecords: a *PaymentRequiredError, an
	// *AuthenticationError, a *RateLimitError, a *TransportError, a *RequestValidationError, the third *ServerError in
	// a row, an error from a search request, the context's error when it is done, or a *CreditLimitError when the next
	// collect would have gone over MaxCredits. It is nil when the run was not stopped.
	StoppedBy error
	// Resume carries on from where this run stopped, after an error or to collect more than maxRecords: pass it as the
	// Resume param. It is nil when every match was tried; do not pass that nil back, since it starts a new search.
	Resume *SearchAndCollectResumeOf[K]
}

// SearchAndCollectResult is what a multi-source SearchAndCollect or SearchFilterAndCollect got, with the IDs as int64.
type SearchAndCollectResult[R any] = SearchAndCollectResultOf[int64, R]

// PostSearchAndCollectResult is what a Posts SearchAndCollect or SearchFilterAndCollect got, with the post IDs as the
// strings the Posts searches return.
type PostSearchAndCollectResult[R any] = SearchAndCollectResultOf[string, R]

func pagesAfter[Page, Item any](
	fetch func(after *string) (*Response[Page], error), items func(Page) []Item, start *string,
) iter.Seq2[Item, error] {
	return func(yield func(Item, error) bool) {
		cursor := start
		for {
			page, err := fetch(cursor)
			if err != nil {
				var none Item
				yield(none, err)
				return
			}
			found := items(page.Data)
			for _, item := range found {
				if !yield(item, nil) {
					return
				}
			}
			next := page.NextPageAfter
			if next == nil || len(found) == 0 || (cursor != nil && *next == *cursor) {
				return
			}
			cursor = next
		}
	}
}

func searchIDs(ids []int64) []int64 { return ids }

func searchPostIDs(ids []string) []string { return ids }

func semanticIDs(result SemanticSearchResult) []int64 { return result.Results }

func previewPages[Item any](
	maxPages *int, fetch func(page int, snapshot *bool, snapshotToken *string) (*Response[[]Item], error),
) iter.Seq2[Item, error] {
	return func(yield func(Item, error) bool) {
		var none Item
		last := previewLastPage
		if maxPages != nil {
			if *maxPages < 1 || *maxPages > previewLastPage {
				yield(none, invalidArgument("MaxPages must be from 1 to 50"))
				return
			}
			last = *maxPages
		}
		var token *string
		seen := 0
		for page := 1; page <= last; page++ {
			var snapshot *bool
			sentToken := token
			if page == 1 {
				sentToken = nil
				if last > 1 {
					snapshot = new(true)
				}
			}
			response, err := fetch(page, snapshot, sentToken)
			if err != nil {
				yield(none, err)
				return
			}
			if page == 1 {
				token = response.SnapshotToken
			}
			for _, item := range response.Data {
				if !yield(item, nil) {
					return
				}
			}
			seen += len(response.Data)
			if len(response.Data) == 0 || (response.TotalResults != nil && seen >= *response.TotalResults) {
				return
			}
		}
	}
}

func hasError[E error](err error) bool {
	if _, transport := errors.AsType[*TransportError](err); transport {
		return false
	}
	_, found := errors.AsType[E](err)
	return found
}

func stopsTheRun(err error) bool {
	return hasError[*AuthenticationError](err) || hasError[*PaymentRequiredError](err) ||
		hasError[*RateLimitError](err)
}

func isDone(ctx context.Context) bool {
	return ctx != nil && ctx.Err() != nil
}

func collectMany[K comparable, R any](
	ctx context.Context, keys []K, requestKey func(K) (string, error), maxCredits *int,
	collect func(K) (*Response[R], error),
) (*CollectManyResult[K, R], error) {
	limit, err := newCreditLimit(maxCredits)
	if err != nil {
		return nil, err
	}
	result := &CollectManyResult[K, R]{Records: []CollectedRecord[K, R]{}, Errors: map[K]error{}, NotCollected: []K{}}
	var pending []K
	sent := map[string]bool{}
	for _, key := range keys {
		segment, err := requestKey(key)
		if err != nil {
			if _, listed := result.Errors[key]; !listed {
				result.Errors[key] = err
			}
			continue
		}
		if !sent[segment] {
			sent[segment] = true
			pending = append(pending, key)
		}
	}
	serverErrors := 0
	for position, key := range pending {
		if reached := limit.reached(); reached != nil {
			return result.stopped(reached, pending[position:]), nil
		}
		response, err := collect(key)
		if err == nil {
			limit.observe(response.CreditsCharged)
			record := CollectedRecord[K, R]{ID: key, Data: response.Data, Body: response.Body}
			result.Records = append(result.Records, record)
			serverErrors = 0
			continue
		}
		if transport, found := errors.AsType[*TransportError](err); found && transport.unsent && isDone(ctx) {
			return result.stopped(err, pending[position:]), nil
		}
		result.Errors[key] = err
		switch {
		case stopsTheRun(err):
		case isDone(ctx):
			if !errors.Is(err, ctx.Err()) {
				err = stopped(ctx, nil)
			}
		case hasError[*ServerError](err):
			serverErrors++
			if serverErrors < maxServerErrorsInARow {
				continue
			}
		default:
			serverErrors = 0
			continue
		}
		return result.stopped(err, pending[position+1:]), nil
	}
	return result, nil
}

func (r *CollectManyResult[K, R]) stopped(err error, notCollected []K) *CollectManyResult[K, R] {
	r.NotCollected = append(r.NotCollected, notCollected...)
	r.StoppedBy = err
	return r
}

type creditLimit struct {
	maxCredits  *int
	charged     int
	lastCollect int
}

func newCreditLimit(maxCredits *int) (creditLimit, error) {
	if maxCredits != nil && *maxCredits < 1 {
		return creditLimit{}, invalidArgument("MaxCredits must be 1 or greater")
	}
	return creditLimit{maxCredits: maxCredits}, nil
}

func (l *creditLimit) observe(charged *int) {
	if charged == nil {
		return
	}
	l.charged += *charged
	l.lastCollect = *charged
}

func (l *creditLimit) reached() error {
	if l.maxCredits == nil || l.charged+l.lastCollect <= *l.maxCredits {
		return nil
	}
	return &CreditLimitError{MaxCredits: *l.maxCredits, CreditsCharged: l.charged}
}

type collectSettings[K int64 | string] struct {
	requestsPerSecond *float64
	maxCredits        *int
	resume            *SearchAndCollectResumeOf[K]
}

type searchPage[K int64 | string] func(after *string, pageSize int) (*Response[[]K], error)

func searchAndCollect[K int64 | string, R any](
	ctx context.Context, query any, sort string, maxRecords int, settings collectSettings[K], search searchPage[K],
	collect func(id K) (*Response[R], error),
) (*SearchAndCollectResultOf[K, R], error) {
	if strings.TrimSpace(sort) == "" {
		return nil, invalidArgument(`the sort must be one field name, such as "_score" or "id"`)
	}
	if maxRecords < 1 {
		return nil, invalidArgument("maxRecords must be 1 or greater")
	}
	limit, err := newCreditLimit(settings.maxCredits)
	if err != nil {
		return nil, err
	}
	interval, err := requestInterval(settings.requestsPerSecond)
	if err != nil {
		return nil, err
	}
	queryJSON, err := jsonBody(query)
	if err != nil {
		return nil, err
	}
	resume := settings.resume
	if resume != nil && (!equalJSON(resume.Query, queryJSON) || resume.Sort != sort) {
		return nil, invalidArgument(
			"Resume comes from another search: pass the query or filters and the sort of the run it came from")
	}
	run := &searchAndCollectRun[K, R]{
		ctx: ctx, search: search, collect: collect, pacer: pacer{interval: interval}, limit: limit, morePages: true,
		errors: map[K]error{}, seen: map[K]bool{}, records: []CollectedRecord[K, R]{},
	}
	if resume != nil {
		run.after = resume.After
		run.morePages = resume.MorePages
		run.totalResults = resume.TotalResults
		for _, id := range resume.Pending {
			if !run.seen[id] {
				run.seen[id] = true
				run.pending = append(run.pending, id)
			}
		}
	}
	if err := run.run(maxRecords, min(maxRecords, searchPageLimit)); err != nil {
		return nil, err
	}
	result := &SearchAndCollectResultOf[K, R]{
		Records:      run.records,
		Errors:       run.errors,
		TotalResults: run.totalResults,
		CreditsUsed:  run.credits.used(),
		StoppedBy:    run.stoppedBy,
	}
	if len(run.pending) > 0 || run.morePages {
		result.Resume = &SearchAndCollectResumeOf[K]{
			Query:        queryJSON,
			Sort:         sort,
			After:        run.after,
			MorePages:    run.morePages,
			Pending:      slices.Clone(run.pending),
			TotalResults: run.totalResults,
		}
	}
	return result, nil
}

func requestInterval(requestsPerSecond *float64) (time.Duration, error) {
	perSecond := defaultRequestsPerSecond
	if requestsPerSecond != nil {
		perSecond = *requestsPerSecond
	}
	if !(perSecond > 0) {
		return 0, invalidArgument("RequestsPerSecond must be greater than 0")
	}
	nanoseconds := float64(time.Second) / perSecond
	if nanoseconds >= math.MaxInt64 {
		return 0, invalidArgument("RequestsPerSecond is too small")
	}
	return time.Duration(nanoseconds), nil
}

func equalJSON(first, second []byte) bool {
	one, readOne := exactJSON(first)
	other, readOther := exactJSON(second)
	return readOne && readOther && reflect.DeepEqual(one, other)
}

func exactJSON(raw []byte) (any, bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}
	return value, true
}

type pacer struct {
	interval time.Duration
	next     time.Time
}

func (p *pacer) wait(ctx context.Context) error {
	now := time.Now()
	if !p.next.IsZero() && now.Before(p.next) {
		if err := wait(ctx, p.next.Sub(now)); err != nil {
			return err
		}
		now = p.next
	}
	p.next = now.Add(p.interval)
	return nil
}

type creditsUsed struct {
	before, after *int
}

func (c *creditsUsed) observe(remaining, charged *int) {
	if remaining == nil {
		return
	}
	if c.before == nil {
		before := *remaining
		if charged != nil {
			before += *charged
		}
		c.before = &before
	}
	c.after = remaining
}

func (c *creditsUsed) used() *int {
	if c.before == nil || c.after == nil {
		return nil
	}
	return new(*c.before - *c.after)
}

type searchAndCollectRun[K int64 | string, R any] struct {
	ctx          context.Context
	search       searchPage[K]
	collect      func(id K) (*Response[R], error)
	pacer        pacer
	limit        creditLimit
	pending      []K
	after        *string
	morePages    bool
	totalResults *int
	records      []CollectedRecord[K, R]
	errors       map[K]error
	stoppedBy    error
	credits      creditsUsed
	seen         map[K]bool
	serverErrors []K
}

func (r *searchAndCollectRun[K, R]) run(maxRecords, pageSize int) error {
	for len(r.records) < maxRecords && r.stoppedBy == nil {
		if len(r.pending) == 0 && !r.morePages {
			return nil
		}
		if r.stoppedBy = r.limit.reached(); r.stoppedBy != nil {
			return nil
		}
		var err error
		if len(r.pending) > 0 {
			err = r.collectNext()
		} else {
			err = r.searchNext(pageSize)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *searchAndCollectRun[K, R]) searchNext(pageSize int) error {
	if err := r.pacer.wait(r.ctx); err != nil {
		r.stoppedBy = err
		return nil
	}
	page, err := r.search(r.after, pageSize)
	if err != nil {
		if hasError[*RequestValidationError](err) && len(r.records) == 0 {
			return err
		}
		r.stoppedBy = err
		return nil
	}
	r.credits.observe(page.CreditsRemaining, page.CreditsCharged)
	if page.TotalResults != nil {
		r.totalResults = page.TotalResults
	}
	for _, id := range page.Data {
		if !r.seen[id] {
			r.seen[id] = true
			r.pending = append(r.pending, id)
		}
	}
	cursor := page.NextPageAfter
	r.morePages = cursor != nil && len(page.Data) > 0 && (r.after == nil || *cursor != *r.after)
	if r.morePages {
		r.after = cursor
	} else {
		r.after = nil
	}
	return nil
}

func (r *searchAndCollectRun[K, R]) collectNext() error {
	id := r.pending[0]
	r.pending = r.pending[1:]
	if err := r.pacer.wait(r.ctx); err != nil {
		r.pending = slices.Insert(r.pending, 0, id)
		r.stoppedBy = err
		return nil
	}
	response, err := r.collect(id)
	if err == nil {
		r.serverErrors = nil
		r.credits.observe(response.CreditsRemaining, response.CreditsCharged)
		r.limit.observe(response.CreditsCharged)
		r.records = append(r.records, CollectedRecord[K, R]{ID: id, Data: response.Data, Body: response.Body})
		return nil
	}
	transport, isTransport := errors.AsType[*TransportError](err)
	switch {
	case stopsTheRun(err):
		r.pending = slices.Insert(r.pending, 0, id)
		r.stoppedBy = err
	case isTransport:
		if transport.unsent {
			r.pending = slices.Insert(r.pending, 0, id)
		} else {
			r.errors[id] = err
		}
		r.stoppedBy = err
	case hasError[*RequestValidationError](err):
		if len(r.records) == 0 {
			return err
		}
		r.pending = slices.Insert(r.pending, 0, id)
		r.stoppedBy = err
	case hasError[*ServerError](err):
		r.errors[id] = err
		r.serverErrors = append(r.serverErrors, id)
		if len(r.serverErrors) == maxServerErrorsInARow {
			for _, failed := range r.serverErrors {
				delete(r.errors, failed)
			}
			r.pending = slices.Insert(r.pending, 0, r.serverErrors...)
			r.stoppedBy = err
		}
	default:
		r.errors[id] = err
		r.serverErrors = nil
	}
	return nil
}

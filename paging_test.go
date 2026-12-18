package coresignal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type answer struct {
	status int
	header http.Header
	body   string
}

func routedClient(t *testing.T, route func(request recorded) answer, options ...Option) (*Client, *[]recorded) {
	t.Helper()
	var requests []recorded
	client := serverClient(t, func(writer http.ResponseWriter, request *http.Request) {
		sent, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
		}
		call := recorded{request.Method, request.RequestURI, request.Header.Get("Content-Type"), sent}
		requests = append(requests, call)
		reply := route(call)
		for name, values := range reply.header {
			writer.Header()[name] = values
		}
		writer.WriteHeader(reply.status)
		if _, err := io.WriteString(writer, reply.body); err != nil {
			t.Error(err)
		}
	}, options...)
	return client, &requests
}

func requestURIs(requests []recorded) []string {
	uris := []string{}
	for _, request := range requests {
		uris = append(uris, request.requestURI)
	}
	return uris
}

func recordIDs[K comparable, R any](records []CollectedRecord[K, R]) []K {
	ids := []K{}
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	return ids
}

func matchAll() map[string]any {
	return map[string]any{"match_all": map[string]any{}}
}

func collectedRecord(request recorded) answer {
	return answer{http.StatusOK, nil, `{"id": ` + path.Base(strings.Split(request.requestURI, "?")[0]) + `}`}
}

func TestAnIteratorSendsNoMoreRequestsOnceTheLoopEnds(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-2"}}, `[1, 2]`)

	for id, err := range client.CompanyMultiSource.IterSearchESDSL(context.Background(), matchAll(), nil) {
		if err != nil || id != 1 {
			t.Fatalf("got %d, %v", id, err)
		}
		break
	}

	if len(*requests) != 1 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestEachLoopOverAnIteratorStartsAgainFromItsFirstPage(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[5]`)
	ids := client.JobMultiSource.IterSearchESDSL(context.Background(), matchAll(),
		&SearchESDSLParams{ItemsPerPage: new(1), After: new("cursor-3")})

	for range 2 {
		for _, err := range ids {
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	want := "/cdapi/v2/job_multi_source/search/es_dsl?after=cursor-3&items_per_page=1"
	if uris := requestURIs(*requests); !slices.Equal(uris, []string{want, want}) {
		t.Fatalf("sent %v", uris)
	}
}

func TestIterSearchFilterSendsTheFiltersAndTheParamsOnEveryPage(t *testing.T) {
	client, requests := routedClient(t, func(request recorded) answer {
		if strings.Contains(request.requestURI, "after=") {
			return answer{http.StatusOK, nil, `[3]`}
		}
		return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-1"}}, `[1, 2]`}
	})
	var ids []int64

	for id, err := range client.EmployeeMultiSource.IterSearchFilter(context.Background(),
		MultiSourceEmployeeFilters{LocationCountry: Value("Lithuania")}, &SearchFilterParams{ItemsPerPage: new(2),
			Sort: new("id")}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}

	if !slices.Equal(ids, []int64{1, 2, 3}) {
		t.Fatalf("got %v", ids)
	}
	want := []string{"/cdapi/v2/employee_multi_source/search/filter?items_per_page=2&sort=id",
		"/cdapi/v2/employee_multi_source/search/filter?after=cursor-1&items_per_page=2&sort=id"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
	for _, request := range *requests {
		if !sameJSON(t, request.body, `{"location_country": "Lithuania"}`) {
			t.Fatalf("sent the body %s", request.body)
		}
	}
}

func TestIterSearchFilterPreviewPagesOnOneSnapshotUntilTheTotal(t *testing.T) {
	client, requests := routedClient(t, func(request recorded) answer {
		if strings.HasSuffix(request.requestURI, "page=1&snapshot=true") {
			return answer{http.StatusOK, http.Header{"X-Snapshot-Token": {"snapshot-1"}, "X-Total-Results": {"3"}},
				`[{"id": 1}, {"id": 2}]`}
		}
		return answer{http.StatusOK, http.Header{"X-Total-Results": {"3"}}, `[{"id": 3, "company_name": "Example Inc"}]`}
	})
	var names []any

	for preview, err := range client.CompanyMultiSource.IterSearchFilterPreview(context.Background(),
		MultiSourceCompanyFilters{HQCountry: Value("Lithuania")}, nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, deref(preview.CompanyName))
	}

	if !slices.Equal(names, []any{nil, nil, "Example Inc"}) {
		t.Fatalf("got %v", names)
	}
	want := []string{"/cdapi/v2/company_multi_source/search/filter/preview?page=1&snapshot=true",
		"/cdapi/v2/company_multi_source/search/filter/preview?page=2&snapshot_token=snapshot-1"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
}

func TestIterSemanticSearchESDSLGoesThroughTheResultsOfEveryPage(t *testing.T) {
	client, requests := routedClient(t, func(request recorded) answer {
		if strings.Contains(request.requestURI, "after=") {
			return answer{http.StatusOK, nil, `{"results": [23]}`}
		}
		return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-1"}}, `{"results": [21, 22]}`}
	})
	var ids []int64

	for id, err := range client.JobMultiSource.IterSemanticSearchESDSL(context.Background(),
		map[string]any{"match_phrase": map[string]any{"title": "data engineer"}},
		&SemanticSearchESDSLParams{Threshold: new(0.7)}) {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}

	if !slices.Equal(ids, []int64{21, 22, 23}) {
		t.Fatalf("got %v", ids)
	}
	want := []string{"/cdapi/v2/job_multi_source/semantic_search/es_dsl?threshold=0.7",
		"/cdapi/v2/job_multi_source/semantic_search/es_dsl?after=cursor-1&threshold=0.7"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
}

func errorsOf[T any](items iter.Seq2[T, error]) []error {
	var failures []error
	for _, err := range items {
		if err != nil {
			failures = append(failures, err)
		}
	}
	return failures
}

func TestPreviewIteratorsGiveOneInvalidArgumentForMaxPagesOutsideOneToFifty(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	ctx := context.Background()

	for _, pages := range []int{0, 51, -1} {
		esDSL := &IterSearchESDSLPreviewParams{MaxPages: &pages}
		filter := &IterSearchFilterPreviewParams{MaxPages: &pages}
		loops := map[string][]error{
			"company IterSearchESDSLPreview": errorsOf(client.CompanyMultiSource.IterSearchESDSLPreview(ctx, matchAll(),
				esDSL)),
			"company IterSearchFilterPreview": errorsOf(client.CompanyMultiSource.IterSearchFilterPreview(ctx,
				MultiSourceCompanyFilters{}, filter)),
			"employee IterSearchESDSLPreview": errorsOf(client.EmployeeMultiSource.IterSearchESDSLPreview(ctx, matchAll(),
				esDSL)),
			"employee IterSearchFilterPreview": errorsOf(client.EmployeeMultiSource.IterSearchFilterPreview(ctx,
				MultiSourceEmployeeFilters{}, filter)),
			"job IterSearchESDSLPreview": errorsOf(client.JobMultiSource.IterSearchESDSLPreview(ctx, matchAll(), esDSL)),
		}
		for name, failures := range loops {
			if len(failures) != 1 || !errors.Is(failures[0], ErrInvalidArgument) {
				t.Fatalf("%s with MaxPages %d gave %v, want one invalid argument", name, pages, failures)
			}
		}
	}

	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestCollectManyCollectsEachKeyOnceAndListsTheOnesItRefuses(t *testing.T) {
	client, requests := routedClient(t, func(recorded) answer { return answer{http.StatusOK, nil, `{"id": 7}`} })

	result, err := client.EmployeeMultiSource.CollectMany(context.Background(), []string{"jane-example",
		"jane-example#about", " ", "https://www.example.com/in/john-example"},
		&EmployeeCollectManyParams{Fields: []string{"id"}})

	if err != nil {
		t.Fatal(err)
	}
	if ids := recordIDs(result.Records); !slices.Equal(ids, []string{"jane-example",
		"https://www.example.com/in/john-example"}) {
		t.Fatalf("collected %v", ids)
	}
	if len(result.Errors) != 1 || !errors.Is(result.Errors[" "], ErrInvalidArgument) || len(result.NotCollected) != 0 ||
		result.StoppedBy != nil {
		t.Fatalf("got the errors %v, not collected %v and stopped by %v", result.Errors, result.NotCollected,
			result.StoppedBy)
	}
	if record := result.Records[0]; deref(record.Data.ID) != int64(7) || string(record.Body) != `{"id": 7}` {
		t.Fatalf("got the record %+v", record)
	}
	want := []string{"/cdapi/v2/employee_multi_source/collect/jane-example?fields=id",
		"/cdapi/v2/employee_multi_source/collect/https%3A//www.example.com/in/john-example?fields=id"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
}

func TestJobCollectManyByIDListsIDsBelowOneWithoutARequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 5}`)

	result, err := client.JobMultiSource.CollectManyByID(context.Background(), []int64{0, 5, -2, 5},
		&JobCollectManyParams{Fields: []string{"id"}})

	if err != nil {
		t.Fatal(err)
	}
	if ids := recordIDs(result.Records); !slices.Equal(ids, []int64{5}) || len(result.Errors) != 2 ||
		!errors.Is(result.Errors[0], ErrInvalidArgument) || !errors.Is(result.Errors[-2], ErrInvalidArgument) {
		t.Fatalf("got %v and the errors %v", ids, result.Errors)
	}
	if uris := requestURIs(*requests); !slices.Equal(uris, []string{"/cdapi/v2/job_multi_source/collect/5?fields=id"}) {
		t.Fatalf("sent %v", uris)
	}
}

func TestCollectManyStopsWhenTheContextIsDoneAndListsTheUnsentKeysAsNotCollected(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 1}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := client.CompanyMultiSource.CollectManyByID(ctx, []int64{1, 2, 3}, nil)

	if err != nil || len(result.Records) != 0 || len(result.Errors) != 0 ||
		!slices.Equal(result.NotCollected, []int64{1, 2, 3}) || !errors.Is(result.StoppedBy, context.Canceled) ||
		len(*requests) != 0 {
		t.Fatalf("got %+v, %v after %d requests", result, err, len(*requests))
	}
}

func TestCollectManyStoppedByTheContextAfterAnAnswerGivesTheContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		func(request *http.Request) (*http.Response, error) {
			cancel()
			return status(http.StatusNotFound, nil, `{"detail": "Company not found"}`)(request)
		},
	})

	result, err := client.CompanyMultiSource.CollectManyByID(ctx, []int64{1, 2}, nil)

	if err != nil || !isAs[*NotFoundError](result.Errors[1]) || !slices.Equal(result.NotCollected, []int64{2}) ||
		!errors.Is(result.StoppedBy, context.Canceled) || isAs[*NotFoundError](result.StoppedBy) ||
		len(transport.requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", result, err, len(transport.requests))
	}
}

func TestCollectManyStoppedByIsTheErrorOfTheKeyThatStoppedTheRun(t *testing.T) {
	for _, code := range []int{http.StatusPaymentRequired, http.StatusUnauthorized, http.StatusForbidden,
		http.StatusTooManyRequests} {
		client, requests := routedClient(t, func(request recorded) answer {
			if strings.HasSuffix(request.requestURI, "/collect/2") {
				return answer{code, nil, `{"detail": "stopped"}`}
			}
			return collectedRecord(request)
		})

		result, err := client.CompanyMultiSource.CollectManyByID(context.Background(), []int64{1, 2, 3}, nil,
			WithMaxRetries(0))

		if err != nil || result.StoppedBy == nil || result.StoppedBy != result.Errors[2] ||
			!slices.Equal(result.NotCollected, []int64{3}) || len(*requests) != 2 {
			t.Fatalf("%d gave %+v, %v after %d requests", code, result, err, len(*requests))
		}
	}
}

func TestCollectManyStoppedByIsTheThirdServerErrorInARow(t *testing.T) {
	client, _ := routedClient(t, func(request recorded) answer {
		if strings.HasSuffix(request.requestURI, "/collect/1") || strings.HasSuffix(request.requestURI, "/collect/5") {
			return collectedRecord(request)
		}
		return answer{http.StatusBadGateway, nil, `{"detail": "Bad gateway"}`}
	})

	result, err := client.CompanyMultiSource.CollectManyByID(context.Background(), []int64{1, 2, 3, 4, 5}, nil)

	if err != nil || !isAs[*ServerError](result.StoppedBy) || result.StoppedBy != result.Errors[4] ||
		!slices.Equal(recordIDs(result.Records), []int64{1}) || !slices.Equal(result.NotCollected, []int64{5}) {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestCollectManyThatTriesEveryKeyHasNoStoppedBy(t *testing.T) {
	client, _ := routedClient(t, func(request recorded) answer {
		if strings.HasSuffix(request.requestURI, "/collect/2") {
			return answer{http.StatusNotFound, nil, `{"detail": "Company not found"}`}
		}
		return collectedRecord(request)
	})

	result, err := client.CompanyMultiSource.CollectManyByID(context.Background(), []int64{1, 2, 3}, nil)

	if err != nil || result.StoppedBy != nil || len(result.NotCollected) != 0 || len(result.Errors) != 1 {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func charging(search string, charges map[string]string) func(recorded) answer {
	return func(request recorded) answer {
		if request.method == http.MethodPost {
			return answer{http.StatusOK, nil, search}
		}
		reply := collectedRecord(request)
		reply.header = chargeHeader(charges[path.Base(strings.Split(request.requestURI, "?")[0])])
		return reply
	}
}

func chargeHeader(credits string) http.Header {
	if credits == "" {
		return nil
	}
	return http.Header{"X-Credits-Charged": {credits}}
}

func collectManyWithin(t *testing.T, charges map[string]string, ids []int64, maxCredits *int) (
	*CollectManyResult[int64, MultiSourceCompanyResponseModel], []string,
) {
	t.Helper()
	client, requests := routedClient(t, charging(`[]`, charges))
	result, err := client.CompanyMultiSource.CollectManyByID(context.Background(), ids,
		&CompanyCollectManyParams{MaxCredits: maxCredits})
	if err != nil {
		t.Fatal(err)
	}
	collected := []string{}
	for _, uri := range requestURIs(*requests) {
		collected = append(collected, path.Base(uri))
	}
	return result, collected
}

func TestCollectManyStopsBeforeACollectThatWouldGoOverMaxCredits(t *testing.T) {
	result, collected := collectManyWithin(t, map[string]string{"1": "2", "2": "2", "3": "2"}, []int64{1, 2, 3, 4},
		new(5))

	if !slices.Equal(collected, []string{"1", "2"}) || !slices.Equal(recordIDs(result.Records), []int64{1, 2}) ||
		len(result.Errors) != 0 || !slices.Equal(result.NotCollected, []int64{3, 4}) {
		t.Fatalf("collected %v and got %+v", collected, result)
	}
	if limit, ok := errors.AsType[*CreditLimitError](result.StoppedBy); !ok || !errors.Is(limit, ErrCreditLimit) ||
		errors.Is(limit, ErrInvalidArgument) || limit.MaxCredits != 5 || limit.CreditsCharged != 4 ||
		!strings.Contains(limit.Error(), "MaxCredits 5") || !strings.Contains(limit.Error(), "charged 4 credits") {
		t.Fatalf("stopped by %v", result.StoppedBy)
	}
}

func TestCollectManySendsTheFirstCollectWhateverMaxCreditsIs(t *testing.T) {
	result, collected := collectManyWithin(t, map[string]string{"1": "3"}, []int64{1, 2}, new(1))

	if !slices.Equal(collected, []string{"1"}) || !slices.Equal(result.NotCollected, []int64{2}) ||
		!errors.Is(result.StoppedBy, ErrCreditLimit) {
		t.Fatalf("collected %v and got %+v", collected, result)
	}
}

func TestACollectWithoutAChargeCountsNothingTowardMaxCredits(t *testing.T) {
	result, collected := collectManyWithin(t, map[string]string{"1": "2", "3": "2", "4": "2"}, []int64{1, 2, 3, 4},
		new(4))

	if !slices.Equal(collected, []string{"1", "2", "3"}) || !slices.Equal(result.NotCollected, []int64{4}) {
		t.Fatalf("collected %v and got %+v", collected, result)
	}
}

func TestACollectManyRunThatEndsWithinMaxCreditsIsNotStopped(t *testing.T) {
	result, collected := collectManyWithin(t, map[string]string{"1": "2", "2": "2"}, []int64{1, 2}, new(4))

	if !slices.Equal(collected, []string{"1", "2"}) || result.StoppedBy != nil || len(result.NotCollected) != 0 {
		t.Fatalf("collected %v and got %+v", collected, result)
	}
}

func TestCollectManyWithoutMaxCreditsIsNotStoppedByAnyCharge(t *testing.T) {
	result, collected := collectManyWithin(t, map[string]string{"1": "5000", "2": "5000"}, []int64{1, 2}, nil)

	if !slices.Equal(collected, []string{"1", "2"}) || result.StoppedBy != nil {
		t.Fatalf("collected %v and got %+v", collected, result)
	}
}

func searchAndCollectWithin(t *testing.T, search, charge string, maxRecords int, maxCredits *int,
	resume *SearchAndCollectResume,
) (*SearchAndCollectResult[MultiSourceCompanyResponseModel], *[]recorded) {
	t.Helper()
	charges := map[string]string{}
	for id := range 10 {
		charges[strconv.Itoa(id)] = charge
	}
	client, requests := routedClient(t, charging(search, charges))
	result, err := client.CompanyMultiSource.SearchAndCollect(context.Background(), matchAll(), "id", maxRecords,
		&CompanySearchAndCollectParams{RequestsPerSecond: new(math.Inf(1)), MaxCredits: maxCredits, Resume: resume})
	if err != nil {
		t.Fatal(err)
	}
	return result, requests
}

func TestSearchAndCollectStopsBeforeACollectThatWouldGoOverMaxCreditsWithItsIDPending(t *testing.T) {
	result, requests := searchAndCollectWithin(t, `[1, 2, 3, 4]`, "2", 10, new(5), nil)

	want := []string{"/cdapi/v2/company_multi_source/search/es_dsl?items_per_page=10",
		"/cdapi/v2/company_multi_source/collect/1", "/cdapi/v2/company_multi_source/collect/2"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
	if !slices.Equal(recordIDs(result.Records), []int64{1, 2}) || len(result.Errors) != 0 || result.Resume == nil ||
		!slices.Equal(result.Resume.Pending, []int64{3, 4}) {
		t.Fatalf("got %+v", result)
	}
	if limit, ok := errors.AsType[*CreditLimitError](result.StoppedBy); !ok || !errors.Is(limit, ErrCreditLimit) ||
		limit.MaxCredits != 5 || limit.CreditsCharged != 4 {
		t.Fatalf("stopped by %v", result.StoppedBy)
	}
}

func TestAResumedRunCountsOnlyItsOwnCredits(t *testing.T) {
	first, _ := searchAndCollectWithin(t, `[1, 2, 3]`, "2", 10, new(2), nil)
	if first.Resume == nil || !slices.Equal(first.Resume.Pending, []int64{2, 3}) {
		t.Fatalf("the first run gave %+v", first)
	}

	second, requests := searchAndCollectWithin(t, `[1, 2, 3]`, "2", 10, new(2), first.Resume)

	if uris := requestURIs(*requests); !slices.Equal(uris, []string{"/cdapi/v2/company_multi_source/collect/2"}) {
		t.Fatalf("the resumed run sent %v", uris)
	}
	if !errors.Is(second.StoppedBy, ErrCreditLimit) || second.Resume == nil ||
		!slices.Equal(second.Resume.Pending, []int64{3}) {
		t.Fatalf("the resumed run gave %+v", second)
	}
}

func TestASearchAndCollectRunThatReachesMaxRecordsWithinMaxCreditsIsNotStopped(t *testing.T) {
	result, _ := searchAndCollectWithin(t, `[1, 2, 3]`, "2", 2, new(4), nil)

	if !slices.Equal(recordIDs(result.Records), []int64{1, 2}) || result.StoppedBy != nil {
		t.Fatalf("got %+v", result)
	}
}

func TestSearchAndCollectWithoutMaxCreditsIsNotStoppedByAnyCharge(t *testing.T) {
	result, _ := searchAndCollectWithin(t, `[1, 2]`, "5000", 10, nil, nil)

	if !slices.Equal(recordIDs(result.Records), []int64{1, 2}) || result.StoppedBy != nil {
		t.Fatalf("got %+v", result)
	}
}

type stoppedRun struct {
	collected, left []string
	stoppedBy       error
}

func keyTexts[K comparable](keys []K) []string {
	texts := []string{}
	for _, key := range keys {
		texts = append(texts, fmt.Sprint(key))
	}
	return texts
}

func manyStop[K comparable, R any](result *CollectManyResult[K, R], err error) (stoppedRun, error) {
	if err != nil {
		return stoppedRun{}, err
	}
	return stoppedRun{keyTexts(recordIDs(result.Records)), keyTexts(result.NotCollected), result.StoppedBy}, nil
}

func searchStop[K int64 | string, R any](result *SearchAndCollectResultOf[K, R], err error) (stoppedRun, error) {
	if err != nil {
		return stoppedRun{}, err
	}
	run := stoppedRun{collected: keyTexts(recordIDs(result.Records)), left: []string{}, stoppedBy: result.StoppedBy}
	if result.Resume != nil {
		run.left = keyTexts(result.Resume.Pending)
	}
	return run, nil
}

func TestEveryCollectHelperStopsAtItsMaxCreditsAndRefusesOneBelowOne(t *testing.T) {
	client, requests := routedClient(t, charging(`[1, 2]`, map[string]string{"1": "1", "2": "1"}))
	ctx, unpaced := context.Background(), new(math.Inf(1))
	companies, employees, jobs := client.CompanyMultiSource, client.EmployeeMultiSource, client.JobMultiSource

	runs := map[string]func(maxCredits *int) (stoppedRun, error){
		"company CollectManyByID": func(maxCredits *int) (stoppedRun, error) {
			return manyStop(companies.CollectManyByID(ctx, []int64{1, 2}, &CompanyCollectManyParams{MaxCredits: maxCredits}))
		},
		"company CollectMany": func(maxCredits *int) (stoppedRun, error) {
			return manyStop(companies.CollectMany(ctx, []string{"1", "2"}, &CompanyCollectManyParams{MaxCredits: maxCredits}))
		},
		"company SearchAndCollect": func(maxCredits *int) (stoppedRun, error) {
			return searchStop(companies.SearchAndCollect(ctx, matchAll(), "id", 2,
				&CompanySearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: maxCredits}))
		},
		"company SearchFilterAndCollect": func(maxCredits *int) (stoppedRun, error) {
			return searchStop(companies.SearchFilterAndCollect(ctx, MultiSourceCompanyFilters{}, "id", 2,
				&CompanySearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: maxCredits}))
		},
		"employee CollectManyByID": func(maxCredits *int) (stoppedRun, error) {
			return manyStop(employees.CollectManyByID(ctx, []int64{1, 2},
				&EmployeeCollectManyParams{MaxCredits: maxCredits}))
		},
		"employee CollectMany": func(maxCredits *int) (stoppedRun, error) {
			return manyStop(employees.CollectMany(ctx, []string{"1", "2"},
				&EmployeeCollectManyParams{MaxCredits: maxCredits}))
		},
		"employee SearchAndCollect": func(maxCredits *int) (stoppedRun, error) {
			return searchStop(employees.SearchAndCollect(ctx, matchAll(), "id", 2,
				&EmployeeSearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: maxCredits}))
		},
		"employee SearchFilterAndCollect": func(maxCredits *int) (stoppedRun, error) {
			return searchStop(employees.SearchFilterAndCollect(ctx, MultiSourceEmployeeFilters{}, "id", 2,
				&EmployeeSearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: maxCredits}))
		},
		"job CollectManyByID": func(maxCredits *int) (stoppedRun, error) {
			return manyStop(jobs.CollectManyByID(ctx, []int64{1, 2}, &JobCollectManyParams{MaxCredits: maxCredits}))
		},
		"job SearchAndCollect": func(maxCredits *int) (stoppedRun, error) {
			return searchStop(jobs.SearchAndCollect(ctx, matchAll(), "id", 2,
				&JobSearchAndCollectParams{RequestsPerSecond: unpaced, MaxCredits: maxCredits}))
		},
	}
	for name, run := range runs {
		*requests = (*requests)[:0]

		got, err := run(new(1))

		if err != nil || !slices.Equal(got.collected, []string{"1"}) || !slices.Equal(got.left, []string{"2"}) ||
			!errors.Is(got.stoppedBy, ErrCreditLimit) {
			t.Fatalf("%s with MaxCredits 1 gave %+v, %v", name, got, err)
		}
		for _, below := range []int{0, -1} {
			*requests = (*requests)[:0]

			_, err := run(&below)

			if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "MaxCredits") || len(*requests) != 0 {
				t.Fatalf("%s with MaxCredits %d gave %v after %d requests", name, below, err, len(*requests))
			}
		}
	}
}

func TestTheCollectHelpersRefuseWhatTheyCannotUseBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 1}`)
	background := context.Background()
	var noContext context.Context
	var handMade EmployeeMultiSource
	noRetries := WithMaxRetries(-1)

	calls := map[string]func() error{
		"an option CollectManyByID cannot use": func() error {
			_, err := client.CompanyMultiSource.CollectManyByID(background, []int64{1, 2}, nil, noRetries)
			return err
		},
		"CollectMany without a context": func() error {
			_, err := client.EmployeeMultiSource.CollectMany(noContext, []string{"jane-example"}, nil)
			return err
		},
		"a job CollectManyByID option it cannot use": func() error {
			_, err := client.JobMultiSource.CollectManyByID(background, []int64{1}, nil, noRetries)
			return err
		},
		"an option SearchAndCollect cannot use": func() error {
			_, err := client.CompanyMultiSource.SearchAndCollect(background, matchAll(), "_score", 1, nil, noRetries)
			return err
		},
		"a group made by hand": func() error {
			_, err := handMade.SearchFilterAndCollect(background, MultiSourceEmployeeFilters{}, "id", 1, nil)
			return err
		},
		"a group made by hand collecting many": func() error {
			_, err := handMade.CollectManyByID(background, []int64{1}, nil)
			return err
		},
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("%s gave %v", name, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestSearchFilterAndCollectSendsTheFiltersTheSortAndTheCollectParams(t *testing.T) {
	client, requests := routedClient(t, func(request recorded) answer {
		if request.method == http.MethodPost {
			return answer{http.StatusOK, http.Header{"X-Total-Results": {"2"}}, `[11, 12]`}
		}
		return collectedRecord(request)
	})

	result, err := client.EmployeeMultiSource.SearchFilterAndCollect(context.Background(),
		MultiSourceEmployeeFilters{LocationCountry: Value("Lithuania")}, "last_updated", 5,
		&EmployeeSearchAndCollectParams{RequestsPerSecond: new(math.Inf(1)), Fields: []string{"id"},
			Bundle: []MultiSourceEmployeeBundle{MultiSourceEmployeeBundleCoreEmployeeData}})

	if err != nil || !slices.Equal(recordIDs(result.Records), []int64{11, 12}) || result.Resume != nil ||
		deref(result.TotalResults) != 2 || result.StoppedBy != nil {
		t.Fatalf("got %+v, %v", result, err)
	}
	want := []string{"/cdapi/v2/employee_multi_source/search/filter?items_per_page=5&sort=last_updated",
		"/cdapi/v2/employee_multi_source/collect/11?bundle=core_employee_data&fields=id",
		"/cdapi/v2/employee_multi_source/collect/12?bundle=core_employee_data&fields=id"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
	if body := (*requests)[0].body; !sameJSON(t, body, `{"location_country": "Lithuania"}`) {
		t.Fatalf("sent the body %s", body)
	}
}

func TestASearchAndCollectResumeCarriesOnAfterAJSONRoundTrip(t *testing.T) {
	client, requests := routedClient(t, func(request recorded) answer {
		switch {
		case request.method == http.MethodPost && strings.Contains(request.requestURI, "after="):
			return answer{http.StatusOK, nil, `[3]`}
		case request.method == http.MethodPost:
			return answer{http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-1"}, "X-Total-Results": {"3"}},
				`[1, 2]`}
		}
		return collectedRecord(request)
	})
	query := map[string]any{"match": map[string]any{"title": "Data Engineer"}}
	unpaced := new(math.Inf(1))

	first, err := client.JobMultiSource.SearchAndCollect(context.Background(), query, "_score", 1,
		&JobSearchAndCollectParams{RequestsPerSecond: unpaced})
	if err != nil || !slices.Equal(recordIDs(first.Records), []int64{1}) || first.Resume == nil {
		t.Fatalf("got %+v, %v", first, err)
	}
	saved, err := json.Marshal(first.Resume)
	if err != nil {
		t.Fatal(err)
	}
	var resume SearchAndCollectResume
	if err := json.Unmarshal(saved, &resume); err != nil {
		t.Fatal(err)
	}
	second, err := client.JobMultiSource.SearchAndCollect(context.Background(), query, "_score", 5,
		&JobSearchAndCollectParams{RequestsPerSecond: unpaced, Resume: &resume})

	if err != nil || !slices.Equal(recordIDs(second.Records), []int64{2, 3}) || second.Resume != nil {
		t.Fatalf("got %+v, %v", second, err)
	}
	want := []string{"/cdapi/v2/job_multi_source/search/es_dsl?items_per_page=1",
		"/cdapi/v2/job_multi_source/collect/1", "/cdapi/v2/job_multi_source/collect/2",
		"/cdapi/v2/job_multi_source/search/es_dsl?after=cursor-1&items_per_page=5", "/cdapi/v2/job_multi_source/collect/3"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
}

func TestSearchAndCollectStopsWithTheContextErrorAndKeepsTheIDPending(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 7}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	resume := &SearchAndCollectResume{Query: json.RawMessage(`{"match_all": {}}`), Sort: "_score", Pending: []int64{7}}

	result, err := client.CompanyMultiSource.SearchAndCollect(ctx, matchAll(), "_score", 1,
		&CompanySearchAndCollectParams{Resume: resume})

	if err != nil || !errors.Is(result.StoppedBy, context.Canceled) || result.Resume == nil ||
		!slices.Equal(result.Resume.Pending, []int64{7}) || len(result.Errors) != 0 || len(*requests) != 0 {
		t.Fatalf("got %+v, %v after %d requests", result, err, len(*requests))
	}
}

func TestSearchAndCollectRefusesArgumentsItCannotUseBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	background := context.Background()
	var noContext context.Context
	companies, jobs := client.CompanyMultiSource, client.JobMultiSource
	perSecond := func(value float64) *CompanySearchAndCollectParams {
		return &CompanySearchAndCollectParams{RequestsPerSecond: &value}
	}
	other := &SearchAndCollectResume{Query: json.RawMessage(`{"match_all": {}}`), Sort: "id"}

	calls := map[string]func() error{
		"a nil context": func() error {
			_, err := companies.SearchAndCollect(noContext, matchAll(), "_score", 1, nil)
			return err
		},
		"a nil query": func() error {
			_, err := companies.SearchAndCollect(background, nil, "_score", 1, nil)
			return err
		},
		"a query with its own sort": func() error {
			_, err := jobs.SearchAndCollect(background, map[string]any{"match_all": map[string]any{}, "sort": []string{"id"}},
				"_score", 1, nil)
			return err
		},
		"a blank sort": func() error {
			_, err := companies.SearchFilterAndCollect(background, MultiSourceCompanyFilters{}, " ", 1, nil)
			return err
		},
		"no records": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 0, nil)
			return err
		},
		"0 requests per second": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 1, perSecond(0))
			return err
		},
		"a negative rate": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 1, perSecond(-1))
			return err
		},
		"a rate that is not a number": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 1, perSecond(math.NaN()))
			return err
		},
		"a rate too small to wait for": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 1, perSecond(1e-300))
			return err
		},
		"a rate whose wait is just too long for a Duration": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 1,
				perSecond(float64(time.Second)/math.Exp2(63)))
			return err
		},
		"a resume from a query whose number differs above 2^53": func() error {
			resume := &SearchAndCollectResume{Query: json.RawMessage(`{"term": {"id": 9007199254740992}}`), Sort: "_score"}
			_, err := jobs.SearchAndCollect(background, map[string]any{"term": map[string]any{"id": int64(9007199254740993)}},
				"_score", 1, &JobSearchAndCollectParams{Resume: resume})
			return err
		},
		"a resume from another sort": func() error {
			_, err := companies.SearchAndCollect(background, matchAll(), "_score", 1,
				&CompanySearchAndCollectParams{Resume: other})
			return err
		},
		"a resume from other filters": func() error {
			_, err := client.EmployeeMultiSource.SearchFilterAndCollect(background,
				MultiSourceEmployeeFilters{LocationCountry: Value("Lithuania")}, "id", 1,
				&EmployeeSearchAndCollectParams{Resume: other})
			return err
		},
		"filters JSON cannot carry": func() error {
			_, err := client.EmployeeMultiSource.SearchFilterAndCollect(background,
				MultiSourceEmployeeFilters{ProjectedTotalSalaryMedianGte: Value(math.Inf(1))}, "id", 1, nil)
			return err
		},
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("%s gave %v", name, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestSearchAndCollectDoesNotSendAgainARecordWhoseRequestACauseOfAnotherStatusStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, `[1, 2]`),
			stall(true),
		}, WithMaxRetries(0))
		ctx, cancel := context.WithCancelCause(context.Background())
		noCredits := &PaymentRequiredError{APIError{StatusCode: http.StatusPaymentRequired, Message: "no credits"}}
		time.AfterFunc(time.Minute, func() { cancel(noCredits) })

		result, err := client.CompanyMultiSource.SearchAndCollect(ctx, matchAll(), "_score", 2, nil)

		if err != nil || result.Resume == nil || !slices.Equal(result.Resume.Pending, []int64{2}) ||
			result.Errors[1] == nil || !errors.Is(result.StoppedBy, context.Canceled) {
			t.Fatalf("got %+v, %v, want ID 1 in Errors and only ID 2 pending", result, err)
		}
	})
}

func TestSearchAndCollectReadsATransportErrorThatWrapsAStatusErrorAsATransportError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		noCredits := &PaymentRequiredError{APIError{StatusCode: http.StatusPaymentRequired, Message: "no credits"}}
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, `[1, 2]`),
			connectingThenFailing(errors.Join(errors.New("the proxy failed"), noCredits), true),
		}, WithMaxRetries(0))

		result, err := client.CompanyMultiSource.SearchAndCollect(context.Background(), matchAll(), "_score", 2, nil)

		if err != nil {
			t.Fatal(err)
		}
		if _, transport := errors.AsType[*TransportError](result.StoppedBy); !transport || result.Errors[1] == nil ||
			result.Resume == nil || !slices.Equal(result.Resume.Pending, []int64{2}) {
			t.Fatalf("got %+v, want a transport error with ID 1 in Errors and only ID 2 pending", result)
		}
	})
}

func TestATransportErrorSaysWhetherItsRequestCannotHaveRun(t *testing.T) {
	refused, err := NewClient(WithAPIKey(testKey), WithBaseURL("http://"+closedAddress(t)), WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	closing := serverClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		connection, _, err := http.NewResponseController(writer).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		if err := connection.Close(); err != nil {
			t.Error(err)
		}
	}, WithMaxRetries(0))

	_, notSent := collectOne(refused)
	_, sent := collectOne(closing)

	if transport, found := errors.AsType[*TransportError](notSent); !found || !transport.unsent {
		t.Fatalf("a refused connection gave %#v", notSent)
	}
	if transport, found := errors.AsType[*TransportError](sent); !found || transport.unsent {
		t.Fatalf("a connection closed after the request gave %#v", sent)
	}
}

func gathered[T any](items iter.Seq2[T, error], id func(T) *int64) ([]int64, error) {
	ids := []int64{}
	for item, err := range items {
		if err != nil {
			return ids, err
		}
		if found := id(item); found != nil {
			ids = append(ids, *found)
		}
	}
	return ids, nil
}

func collectedOf[K comparable, R any](records []CollectedRecord[K, R], id func(R) *int64) []int64 {
	ids := []int64{}
	for _, record := range records {
		if found := id(record.Data); found != nil {
			ids = append(ids, *found)
		}
	}
	return ids
}

func itself(id int64) *int64 { return &id }

func companyID(record MultiSourceCompanyResponseModel) *int64 { return record.ID }

func employeeID(record MultiSourceEmployeeResponseModel) *int64 { return record.ID }

func jobID(record MultiSourceJobResponseModel) *int64 { return record.ID }

func companyPreviewID(preview MultiSourceCompanyPreview) *int64 { return preview.ID }

func employeePreviewID(preview MultiSourceEmployeePreview) *int64 { return preview.ID }

func jobPreviewID(preview MultiSourceJobPreview) *int64 { return preview.ID }

func TestEveryGroupHelperSendsItsRequestsToItsOwnGroup(t *testing.T) {
	client, requests := routedClient(t, func(request recorded) answer {
		route, _, _ := strings.Cut(request.requestURI, "?")
		switch {
		case strings.HasSuffix(route, "/preview"):
			return answer{http.StatusOK, nil, `[{"id": 1}]`}
		case strings.HasSuffix(route, "/semantic_search/es_dsl"):
			return answer{http.StatusOK, nil, `{"results": [1]}`}
		case request.method == http.MethodPost:
			return answer{http.StatusOK, nil, `[1]`}
		}
		return collectedRecord(request)
	})
	ctx, unpaced, one, fields := context.Background(), new(math.Inf(1)), new(1), []string{"id"}
	companies, employees, jobs := client.CompanyMultiSource, client.EmployeeMultiSource, client.JobMultiSource
	company := func(path string) string { return "/cdapi/v2/company_multi_source" + path }
	employee := func(path string) string { return "/cdapi/v2/employee_multi_source" + path }
	job := func(path string) string { return "/cdapi/v2/job_multi_source" + path }

	tests := []struct {
		name string
		call func() ([]int64, error)
		want []string
	}{
		{"company IterSearchESDSL", func() ([]int64, error) {
			return gathered(companies.IterSearchESDSL(ctx, matchAll(), &SearchESDSLParams{ItemsPerPage: one}), itself)
		}, []string{company("/search/es_dsl?items_per_page=1")}},
		{"company IterSearchESDSLPreview", func() ([]int64, error) {
			return gathered(companies.IterSearchESDSLPreview(ctx, matchAll(), &IterSearchESDSLPreviewParams{MaxPages: one}),
				companyPreviewID)
		}, []string{company("/search/es_dsl/preview?page=1")}},
		{"company IterSearchFilter", func() ([]int64, error) {
			return gathered(companies.IterSearchFilter(ctx, MultiSourceCompanyFilters{}, nil), itself)
		}, []string{company("/search/filter")}},
		{"company IterSearchFilterPreview", func() ([]int64, error) {
			return gathered(companies.IterSearchFilterPreview(ctx, MultiSourceCompanyFilters{},
				&IterSearchFilterPreviewParams{MaxPages: one}), companyPreviewID)
		}, []string{company("/search/filter/preview?page=1")}},
		{"company IterSemanticSearchESDSL", func() ([]int64, error) {
			return gathered(companies.IterSemanticSearchESDSL(ctx, matchAll(), &SemanticSearchESDSLParams{Boost: new(0.1)}),
				itself)
		}, []string{company("/semantic_search/es_dsl?boost=0.1")}},
		{"company CollectManyByID", func() ([]int64, error) {
			result, err := companies.CollectManyByID(ctx, []int64{1}, &CompanyCollectManyParams{Fields: fields})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, companyID), nil
		}, []string{company("/collect/1?fields=id")}},
		{"company CollectMany", func() ([]int64, error) {
			result, err := companies.CollectMany(ctx, []string{"1"}, nil)
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, companyID), nil
		}, []string{company("/collect/1")}},
		{"company SearchAndCollect", func() ([]int64, error) {
			result, err := companies.SearchAndCollect(ctx, matchAll(), "_score", 1, &CompanySearchAndCollectParams{
				RequestsPerSecond: unpaced, Bundle: []MultiSourceCompanyBundle{MultiSourceCompanyBundleCoreCompanyData}})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, companyID), nil
		}, []string{company("/search/es_dsl?items_per_page=1"), company("/collect/1?bundle=core_company_data")}},
		{"company SearchFilterAndCollect", func() ([]int64, error) {
			result, err := companies.SearchFilterAndCollect(ctx, MultiSourceCompanyFilters{}, "id", 1,
				&CompanySearchAndCollectParams{RequestsPerSecond: unpaced, Fields: fields})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, companyID), nil
		}, []string{company("/search/filter?items_per_page=1&sort=id"), company("/collect/1?fields=id")}},
		{"employee IterSearchESDSL", func() ([]int64, error) {
			return gathered(employees.IterSearchESDSL(ctx, matchAll(), &SearchESDSLParams{ItemsPerPage: one}), itself)
		}, []string{employee("/search/es_dsl?items_per_page=1")}},
		{"employee IterSearchESDSLPreview", func() ([]int64, error) {
			return gathered(employees.IterSearchESDSLPreview(ctx, matchAll(), &IterSearchESDSLPreviewParams{MaxPages: one}),
				employeePreviewID)
		}, []string{employee("/search/es_dsl/preview?page=1")}},
		{"employee IterSearchFilter", func() ([]int64, error) {
			return gathered(employees.IterSearchFilter(ctx, MultiSourceEmployeeFilters{}, nil), itself)
		}, []string{employee("/search/filter")}},
		{"employee IterSearchFilterPreview", func() ([]int64, error) {
			return gathered(employees.IterSearchFilterPreview(ctx, MultiSourceEmployeeFilters{},
				&IterSearchFilterPreviewParams{MaxPages: one}), employeePreviewID)
		}, []string{employee("/search/filter/preview?page=1")}},
		{"employee IterSemanticSearchESDSL", func() ([]int64, error) {
			return gathered(employees.IterSemanticSearchESDSL(ctx, matchAll(), &SemanticSearchESDSLParams{Boost: new(0.1)}),
				itself)
		}, []string{employee("/semantic_search/es_dsl?boost=0.1")}},
		{"employee CollectManyByID", func() ([]int64, error) {
			result, err := employees.CollectManyByID(ctx, []int64{1}, &EmployeeCollectManyParams{Fields: fields})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, employeeID), nil
		}, []string{employee("/collect/1?fields=id")}},
		{"employee CollectMany", func() ([]int64, error) {
			result, err := employees.CollectMany(ctx, []string{"1"}, nil)
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, employeeID), nil
		}, []string{employee("/collect/1")}},
		{"employee SearchAndCollect", func() ([]int64, error) {
			result, err := employees.SearchAndCollect(ctx, matchAll(), "_score", 1, &EmployeeSearchAndCollectParams{
				RequestsPerSecond: unpaced, Bundle: []MultiSourceEmployeeBundle{MultiSourceEmployeeBundleCoreEmployeeData}})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, employeeID), nil
		}, []string{employee("/search/es_dsl?items_per_page=1"), employee("/collect/1?bundle=core_employee_data")}},
		{"employee SearchFilterAndCollect", func() ([]int64, error) {
			result, err := employees.SearchFilterAndCollect(ctx, MultiSourceEmployeeFilters{}, "id", 1,
				&EmployeeSearchAndCollectParams{RequestsPerSecond: unpaced, Fields: fields})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, employeeID), nil
		}, []string{employee("/search/filter?items_per_page=1&sort=id"), employee("/collect/1?fields=id")}},
		{"job IterSearchESDSL", func() ([]int64, error) {
			return gathered(jobs.IterSearchESDSL(ctx, matchAll(), &SearchESDSLParams{ItemsPerPage: one}), itself)
		}, []string{job("/search/es_dsl?items_per_page=1")}},
		{"job IterSearchESDSLPreview", func() ([]int64, error) {
			return gathered(jobs.IterSearchESDSLPreview(ctx, matchAll(), &IterSearchESDSLPreviewParams{MaxPages: one}),
				jobPreviewID)
		}, []string{job("/search/es_dsl/preview?page=1")}},
		{"job IterSemanticSearchESDSL", func() ([]int64, error) {
			return gathered(jobs.IterSemanticSearchESDSL(ctx, matchAll(), &SemanticSearchESDSLParams{Boost: new(0.1)}),
				itself)
		}, []string{job("/semantic_search/es_dsl?boost=0.1")}},
		{"job CollectManyByID", func() ([]int64, error) {
			result, err := jobs.CollectManyByID(ctx, []int64{1}, &JobCollectManyParams{Fields: fields})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, jobID), nil
		}, []string{job("/collect/1?fields=id")}},
		{"job SearchAndCollect", func() ([]int64, error) {
			result, err := jobs.SearchAndCollect(ctx, matchAll(), "_score", 1,
				&JobSearchAndCollectParams{RequestsPerSecond: unpaced, Fields: fields})
			if err != nil {
				return nil, err
			}
			return collectedOf(result.Records, jobID), nil
		}, []string{job("/search/es_dsl?items_per_page=1"), job("/collect/1?fields=id")}},
	}
	for _, test := range tests {
		*requests = (*requests)[:0]

		ids, err := test.call()

		if err != nil || !slices.Equal(ids, []int64{1}) {
			t.Fatalf("%s gave %v, %v", test.name, ids, err)
		}
		if uris := requestURIs(*requests); !slices.Equal(uris, test.want) {
			t.Fatalf("%s sent %v, want %v", test.name, uris, test.want)
		}
	}
}

func TestSearchAndCollectCancelledWhileWaitingToCollectKeepsThatIDPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, `{"id": 7}`),
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		time.AfterFunc(100*time.Millisecond, cancel)
		resume := &SearchAndCollectResume{Query: json.RawMessage(`{"match_all": {}}`), Sort: "_score",
			Pending: []int64{7, 8}}

		result, err := client.CompanyMultiSource.SearchAndCollect(ctx, matchAll(), "_score", 2,
			&CompanySearchAndCollectParams{Resume: resume})

		if err != nil || !errors.Is(result.StoppedBy, context.Canceled) ||
			!slices.Equal(recordIDs(result.Records), []int64{7}) || result.Resume == nil ||
			!slices.Equal(result.Resume.Pending, []int64{8}) || len(transport.requests) != 1 {
			t.Fatalf("got %+v, %v after %d requests", result, err, len(transport.requests))
		}
	})
}

func TestSearchAndCollectCancelledWhileWaitingToSearchKeepsItsCursor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, `{"id": 7}`),
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		time.AfterFunc(100*time.Millisecond, cancel)
		resume := &SearchAndCollectResume{Query: json.RawMessage(`{"match_all": {}}`), Sort: "_score",
			After: new("cursor-1"), MorePages: true, Pending: []int64{7}}

		result, err := client.JobMultiSource.SearchAndCollect(ctx, matchAll(), "_score", 2,
			&JobSearchAndCollectParams{Resume: resume})

		if err != nil || !errors.Is(result.StoppedBy, context.Canceled) ||
			!slices.Equal(recordIDs(result.Records), []int64{7}) || result.Resume == nil ||
			deref(result.Resume.After) != "cursor-1" || !result.Resume.MorePages || len(result.Resume.Pending) != 0 ||
			len(transport.requests) != 1 {
			t.Fatalf("got %+v, %v after %d requests", result, err, len(transport.requests))
		}
	})
}

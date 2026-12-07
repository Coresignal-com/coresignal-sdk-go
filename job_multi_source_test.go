package coresignal

import (
	"context"
	"errors"
	"math"
	"net/http"
	"reflect"
	"testing"
)

func TestJobCollectByIDGetsTheRecordOfTheID(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 301, "title": "Data Engineer"}`)

	response, err := client.JobMultiSource.CollectByID(context.Background(), 301,
		&JobCollectParams{Fields: []string{"id", "title"}})

	if err != nil || deref(response.Data.Title) != "Data Engineer" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	want := "/cdapi/v2/job_multi_source/collect/301?fields=id&fields=title"
	if sent := (*requests)[0]; sent.method != http.MethodGet || sent.requestURI != want {
		t.Fatalf("sent %+v, want %s", sent, want)
	}
}

func TestJobCollectByIDWithoutParamsSendsNoQuery(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 1}`)

	_, err := client.JobMultiSource.CollectByID(context.Background(), 1, nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
	if uri := (*requests)[0].requestURI; uri != "/cdapi/v2/job_multi_source/collect/1" {
		t.Fatalf("sent %s", uri)
	}
}

func TestJobCollectByIDRefusesAnIDBelowOneBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)

	for _, id := range []int64{0, -1, math.MinInt64} {
		if _, err := client.JobMultiSource.CollectByID(context.Background(), id, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("CollectByID(%d) gave %v, want an invalid argument", id, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestJobCollectOfAJobThatDoesNotExistIsANotFoundError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "Job not found"}`)

	_, err := client.JobMultiSource.CollectByID(context.Background(), 1, nil)

	if notFound, ok := errors.AsType[*NotFoundError](err); !ok || notFound.Message != "Job not found" {
		t.Fatalf("got %v", err)
	}
}

func TestJobSearchESDSLSendsTheQueryAndThePaging(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK,
		http.Header{"X-Next-Page-After": {"cursor-2"}, "X-Total-Results": {"40"}}, `[7, 8]`)
	query := map[string]any{"match": map[string]any{"title": "Data Engineer"}}

	response, err := client.JobMultiSource.SearchESDSL(context.Background(), query,
		&SearchESDSLParams{Sort: []string{"id"}, ItemsPerPage: new(2), After: new("cursor-1")})

	if err != nil || !reflect.DeepEqual(response.Data, []int64{7, 8}) || deref(response.NextPageAfter) != "cursor-2" ||
		deref(response.TotalResults) != 40 || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.method != http.MethodPost ||
		sent.requestURI != "/cdapi/v2/job_multi_source/search/es_dsl?after=cursor-1&items_per_page=2" ||
		!sameJSON(t, sent.body, `{"query": {"match": {"title": "Data Engineer"}}, "sort": ["id"]}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestJobSearchESDSLWithoutParamsSendsOnlyTheQuery(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.JobMultiSource.SearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
	if sent := (*requests)[0]; sent.requestURI != "/cdapi/v2/job_multi_source/search/es_dsl" ||
		string(sent.body) != `{"query":{"match_all":{}}}` {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestJobSearchESDSLPreviewSendsTheQueryTheSortAndTheSnapshot(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Snapshot-Token": {"snapshot-1"}},
		`[{"id": 7, "title": "Data Engineer", "company_name": "Example Inc", "_score": 2.5}]`)
	query := map[string]any{"match": map[string]any{"title": "Data Engineer"}}

	response, err := client.JobMultiSource.SearchESDSLPreview(context.Background(), query,
		&SearchESDSLPreviewParams{Sort: []string{"_score"}, Page: new(2), Snapshot: new(true),
			SnapshotToken: new("token-1")})

	if err != nil || len(response.Data) != 1 || deref(response.Data[0].CompanyName) != "Example Inc" ||
		deref(response.Data[0].Score) != 2.5 || deref(response.SnapshotToken) != "snapshot-1" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.requestURI != "/cdapi/v2/job_multi_source/search/es_dsl/preview?page=2&snapshot=true&snapshot_token=token-1" ||
		!sameJSON(t, sent.body, `{"query": {"match": {"title": "Data Engineer"}}, "sort": ["_score"]}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestJobSemanticSearchESDSLReturnsTheIDsAndTheSynonyms(t *testing.T) {
	body := `{"metadata": {"threshold": 0.7, "synonyms_injected": [{"field": "title", "original": "data engineer",
		"synonym": "data platform engineer", "score": 0.9, "boosted": false}]}, "results": [21, 22]}`
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-2"}}, body)
	query := map[string]any{"match_phrase": map[string]any{"title": "data engineer"}}

	response, err := client.JobMultiSource.SemanticSearchESDSL(context.Background(), query,
		&SemanticSearchESDSLParams{ItemsPerPage: new(2), After: new("cursor-1"), Threshold: new(0.7), Boost: new(0.1)})

	if err != nil || !reflect.DeepEqual(response.Data.Results, []int64{21, 22}) || response.Data.Metadata == nil ||
		len(response.Data.Metadata.SynonymsInjected) != 1 ||
		deref(response.Data.Metadata.SynonymsInjected[0].Field) != "title" ||
		deref(response.NextPageAfter) != "cursor-2" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	want := "/cdapi/v2/job_multi_source/semantic_search/es_dsl?after=cursor-1&boost=0.1&items_per_page=2&threshold=0.7"
	if sent.method != http.MethodPost || sent.requestURI != want ||
		!sameJSON(t, sent.body, `{"query": {"match_phrase": {"title": "data engineer"}}}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestJobQuerySearchesRefuseANilQueryOrANumberThatIsNotFinite(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	jobs := client.JobMultiSource
	var query map[string]any
	matchAll := map[string]any{"match_all": map[string]any{}}

	_, search := jobs.SearchESDSL(context.Background(), query, nil)
	_, preview := jobs.SearchESDSLPreview(context.Background(), query, nil)
	_, semantic := jobs.SemanticSearchESDSL(context.Background(), query, nil)
	_, boost := jobs.SemanticSearchESDSL(context.Background(), matchAll, &SemanticSearchESDSLParams{Boost: new(math.Inf(1))})
	_, value := jobs.SearchESDSL(context.Background(), map[string]any{"range": map[string]any{"score": math.NaN()}}, nil)

	for _, err := range []error{search, preview, semantic, boost, value} {
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("got %v, want an invalid argument", err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestJobCallsTheAPIRefusesGiveTheirStatusErrors(t *testing.T) {
	cases := []struct {
		status int
		call   func(*JobMultiSource) error
		match  func(error) bool
	}{
		{http.StatusUnprocessableEntity, func(j *JobMultiSource) error {
			_, err := j.SearchESDSL(context.Background(), map[string]any{"bad": 1}, nil)
			return err
		}, isAs[*RequestValidationError]},
		{http.StatusPaymentRequired, func(j *JobMultiSource) error {
			_, err := j.SearchESDSLPreview(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)
			return err
		}, isAs[*PaymentRequiredError]},
		{http.StatusInternalServerError, func(j *JobMultiSource) error {
			_, err := j.SemanticSearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)
			return err
		}, isAs[*ServerError]},
		{http.StatusUnauthorized, func(j *JobMultiSource) error {
			_, err := j.CollectByID(context.Background(), 1, nil)
			return err
		}, isAs[*AuthenticationError]},
	}
	for _, test := range cases {
		client, _ := recordingClient(t, test.status, nil, `{"detail": "Example message"}`)

		if err := test.call(client.JobMultiSource); !test.match(err) {
			t.Fatalf("got %v for %d", err, test.status)
		}
	}
}

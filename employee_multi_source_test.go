package coresignal

import (
	"context"
	"errors"
	"math"
	"net/http"
	"reflect"
	"testing"
)

func TestEmployeeCollectByIDGetsTheRecordOfTheID(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 501, "full_name": "Jane Example"}`)

	response, err := client.EmployeeMultiSource.CollectByID(context.Background(), 501, &EmployeeCollectParams{
		Fields: []string{"id", "full_name"},
		Bundle: []MultiSourceEmployeeBundle{MultiSourceEmployeeBundleCoreEmployeeData},
	})

	if err != nil || deref(response.Data.FullName) != "Jane Example" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	want := "/cdapi/v2/employee_multi_source/collect/501?bundle=core_employee_data&fields=id&fields=full_name"
	if sent := (*requests)[0]; sent.method != http.MethodGet || sent.requestURI != want {
		t.Fatalf("sent %+v, want %s", sent, want)
	}
}

func TestEmployeeCollectGetsTheRecordOfAProfileURL(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 501}`)

	_, err := client.EmployeeMultiSource.Collect(context.Background(), "https://www.example.com/in/jane-example#about",
		nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
	if uri := (*requests)[0].requestURI; uri != "/cdapi/v2/employee_multi_source/collect/https%3A//www.example.com/in/jane-example" {
		t.Fatalf("sent %s", uri)
	}
}

func TestEmployeeCollectRefusesANameItCannotSendBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)
	employees := client.EmployeeMultiSource

	for _, employee := range []string{"", " ", "#about", ".", ".."} {
		if _, err := employees.Collect(context.Background(), employee, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("Collect(%q) gave %v, want an invalid argument", employee, err)
		}
	}
	if _, err := employees.CollectByID(context.Background(), -1, nil); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("CollectByID(-1) gave %v, want an invalid argument", err)
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestEmployeeCollectOfAnEmployeeThatDoesNotExistIsANotFoundError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "Employee not found"}`)

	_, err := client.EmployeeMultiSource.CollectByID(context.Background(), 1, nil)

	if notFound, ok := errors.AsType[*NotFoundError](err); !ok || notFound.Message != "Employee not found" {
		t.Fatalf("got %v", err)
	}
}

func TestEmployeeEnrichBySocialURLFindsTheRecordOfAProfile(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 501}`)

	response, err := client.EmployeeMultiSource.EnrichBySocialURL(context.Background(),
		" https://www.example.com/in/jane-example\n", &EmployeeCollectParams{Fields: []string{"id"}})

	if err != nil || deref(response.Data.ID) != int64(501) || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	want := "/cdapi/v2/employee_multi_source/enrich?fields=id&social_url=https%3A%2F%2Fwww.example.com%2Fin%2Fjane-example"
	if sent := (*requests)[0]; sent.method != http.MethodGet || sent.requestURI != want {
		t.Fatalf("sent %+v, want %s", sent, want)
	}
}

func TestEmployeeEnrichRefusesABlankURLBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)

	for _, url := range []string{"", "  ", "\n"} {
		if _, err := client.EmployeeMultiSource.EnrichBySocialURL(context.Background(), url, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("EnrichBySocialURL(%q) gave %v", url, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestEmployeeEnrichOfAURLTheAPIRefusesIsARequestValidationError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusUnprocessableEntity, nil, `{"detail": "Not a profile URL"}`)

	_, err := client.EmployeeMultiSource.EnrichBySocialURL(context.Background(), "https://example.com/about", nil)

	if validation, ok := errors.AsType[*RequestValidationError](err); !ok || validation.Message != "Not a profile URL" {
		t.Fatalf("got %v", err)
	}
}

func TestEmployeeSearchESDSLSendsTheQueryAndThePaging(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-2"}}, `[7, 8]`)
	query := map[string]any{"match": map[string]any{"headline": "Data Engineer"}}

	response, err := client.EmployeeMultiSource.SearchESDSL(context.Background(), query,
		&SearchESDSLParams{Sort: []string{"id"}, ItemsPerPage: new(2), After: new("cursor-1")})

	if err != nil || !reflect.DeepEqual(response.Data, []int64{7, 8}) || deref(response.NextPageAfter) != "cursor-2" ||
		len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.method != http.MethodPost ||
		sent.requestURI != "/cdapi/v2/employee_multi_source/search/es_dsl?after=cursor-1&items_per_page=2" ||
		!sameJSON(t, sent.body, `{"query": {"match": {"headline": "Data Engineer"}}, "sort": ["id"]}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEmployeeSearchESDSLPreviewSendsTheQueryAndTheSnapshot(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Snapshot-Token": {"snapshot-1"}},
		`[{"id": 7, "full_name": "Jane Example", "headline": "Data Engineer"}]`)
	query := map[string]any{"match_all": map[string]any{}}

	response, err := client.EmployeeMultiSource.SearchESDSLPreview(context.Background(), query,
		&SearchESDSLPreviewParams{Page: new(2), Snapshot: new(true), SnapshotToken: new("token-1")})

	if err != nil || len(response.Data) != 1 || deref(response.Data[0].Headline) != "Data Engineer" ||
		deref(response.SnapshotToken) != "snapshot-1" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.requestURI != "/cdapi/v2/employee_multi_source/search/es_dsl/preview?page=2&snapshot=true&snapshot_token=token-1" ||
		!sameJSON(t, sent.body, `{"query": {"match_all": {}}}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEmployeeSearchFilterSendsTheFiltersAsTheBody(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[9]`)
	filters := MultiSourceEmployeeFilters{
		LocationCountry:           Value("Lithuania"),
		ActiveExperienceTitle:     Values("Data Engineer", "Data Scientist"),
		ActiveExperienceCompanyID: Values[int64](12, 13),
		IsWorking:                 Value(true),
		FullName:                  Null[string](),
		ExcludeHeadline:           Value("Intern"),
	}

	response, err := client.EmployeeMultiSource.SearchFilter(context.Background(), filters,
		&SearchFilterParams{ItemsPerPage: new(1), Sort: new("last_updated")})

	if err != nil || !reflect.DeepEqual(response.Data, []int64{9}) || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	want := `{"location_country": "Lithuania", "active_experience_title": ["Data Engineer", "Data Scientist"],
		"active_experience_company_id": [12, 13], "is_working": true, "full_name": null, "exclude_headline": "Intern"}`
	if sent.requestURI != "/cdapi/v2/employee_multi_source/search/filter?items_per_page=1&sort=last_updated" ||
		sent.contentType != "application/json" || !sameJSON(t, sent.body, want) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEmployeeSearchFilterRefusesAFilterJSONCannotCarry(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	filters := MultiSourceEmployeeFilters{ProjectedTotalSalaryMedianGte: Value(math.Inf(-1))}

	_, err := client.EmployeeMultiSource.SearchFilter(context.Background(), filters, nil)
	_, preview := client.EmployeeMultiSource.SearchFilterPreview(context.Background(), filters, nil)

	if !errors.Is(err, ErrInvalidArgument) || !errors.Is(preview, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v and %v after %d requests", err, preview, len(*requests))
	}
}

func TestEmployeeSearchFilterPreviewSendsTheFiltersAndThePage(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[{"id": 9, "full_name": "Jane Example"}]`)

	response, err := client.EmployeeMultiSource.SearchFilterPreview(context.Background(),
		MultiSourceEmployeeFilters{LocationCountry: Value("Lithuania")}, &SearchFilterPreviewParams{Page: new(3)})

	if err != nil || len(response.Data) != 1 || deref(response.Data[0].ID) != int64(9) || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.requestURI != "/cdapi/v2/employee_multi_source/search/filter/preview?page=3" ||
		!sameJSON(t, sent.body, `{"location_country": "Lithuania"}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEmployeeSearchFilterPreviewThatTheAPIRefusesIsARequestValidationError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusUnprocessableEntity, nil, `{"detail": "exclude_headline cannot be null"}`)

	_, err := client.EmployeeMultiSource.SearchFilterPreview(context.Background(),
		MultiSourceEmployeeFilters{ExcludeHeadline: Null[string]()}, nil)

	if _, ok := errors.AsType[*RequestValidationError](err); !ok {
		t.Fatalf("got %v", err)
	}
}

func TestEmployeeSemanticSearchESDSLReturnsTheIDsAndTheSynonyms(t *testing.T) {
	body := `{"metadata": {"threshold": 0.7, "synonyms_injected": [{"field": "headline", "original": "data engineer",
		"synonym": "data platform engineer", "score": 0.9, "boosted": true}]}, "results": [21]}`
	client, requests := recordingClient(t, http.StatusOK, nil, body)
	query := map[string]any{"match_phrase": map[string]any{"headline": "data engineer"}}

	response, err := client.EmployeeMultiSource.SemanticSearchESDSL(context.Background(), query,
		&SemanticSearchESDSLParams{Threshold: new(0.7), Boost: new(0.1)})

	if err != nil || !reflect.DeepEqual(response.Data.Results, []int64{21}) || response.Data.Metadata == nil ||
		len(response.Data.Metadata.SynonymsInjected) != 1 ||
		deref(response.Data.Metadata.SynonymsInjected[0].Boosted) != true || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.requestURI != "/cdapi/v2/employee_multi_source/semantic_search/es_dsl?boost=0.1&threshold=0.7" ||
		!sameJSON(t, sent.body, `{"query": {"match_phrase": {"headline": "data engineer"}}}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEmployeeQuerySearchesRefuseANilQueryOrANumberThatIsNotFinite(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	employees := client.EmployeeMultiSource
	var query map[string]any
	matchAll := map[string]any{"match_all": map[string]any{}}

	_, search := employees.SearchESDSL(context.Background(), query, nil)
	_, preview := employees.SearchESDSLPreview(context.Background(), query, nil)
	_, semantic := employees.SemanticSearchESDSL(context.Background(), query, nil)
	_, threshold := employees.SemanticSearchESDSL(context.Background(), matchAll,
		&SemanticSearchESDSLParams{Threshold: new(math.NaN())})

	for _, err := range []error{search, preview, semantic, threshold} {
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("got %v, want an invalid argument", err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestAGroupMadeWithoutAClientRefusesEveryCall(t *testing.T) {
	var employees EmployeeMultiSource
	var companies CompanyMultiSource
	var jobs JobMultiSource

	_, employee := employees.CollectByID(context.Background(), 1, nil)
	_, company := companies.SearchFilter(context.Background(), MultiSourceCompanyFilters{}, nil)
	_, job := jobs.CollectByID(context.Background(), 1, nil)

	if !errors.Is(employee, ErrInvalidArgument) || !errors.Is(company, ErrInvalidArgument) ||
		!errors.Is(job, ErrInvalidArgument) {
		t.Fatalf("got %v, %v and %v, want invalid arguments", employee, company, job)
	}
}

func TestEmployeeEnrichOfAProfileThatDoesNotExistIsANotFoundError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "Employee not found"}`)

	_, err := client.EmployeeMultiSource.EnrichBySocialURL(context.Background(), "https://www.example.com/in/gone", nil)

	if notFound, ok := errors.AsType[*NotFoundError](err); !ok || notFound.Message != "Employee not found" {
		t.Fatalf("got %v", err)
	}
}

func TestEmployeeSearchESDSLWithoutParamsSendsOnlyTheQuery(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.EmployeeMultiSource.SearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}},
		nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
	if sent := (*requests)[0]; sent.requestURI != "/cdapi/v2/employee_multi_source/search/es_dsl" ||
		string(sent.body) != `{"query":{"match_all":{}}}` {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEmployeeSearchFilterWithoutFiltersSendsAnEmptyObject(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.EmployeeMultiSource.SearchFilter(context.Background(), MultiSourceEmployeeFilters{}, nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
	if sent := (*requests)[0]; sent.requestURI != "/cdapi/v2/employee_multi_source/search/filter" ||
		string(sent.body) != `{}` {
		t.Fatalf("sent %+v", sent)
	}
}

func TestEmployeeQuerySearchesTheAPIRefusesGiveTheirStatusErrors(t *testing.T) {
	cases := []struct {
		status int
		call   func(*EmployeeMultiSource) error
		match  func(error) bool
	}{
		{http.StatusUnprocessableEntity, func(e *EmployeeMultiSource) error {
			_, err := e.SearchESDSL(context.Background(), map[string]any{"bad": 1}, nil)
			return err
		}, isAs[*RequestValidationError]},
		{http.StatusPaymentRequired, func(e *EmployeeMultiSource) error {
			_, err := e.SearchESDSLPreview(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)
			return err
		}, isAs[*PaymentRequiredError]},
		{http.StatusInternalServerError, func(e *EmployeeMultiSource) error {
			_, err := e.SemanticSearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)
			return err
		}, isAs[*ServerError]},
	}
	for _, test := range cases {
		client, _ := recordingClient(t, test.status, nil, `{"detail": "Example message"}`)

		if err := test.call(client.EmployeeMultiSource); !test.match(err) {
			t.Fatalf("got %v for %d", err, test.status)
		}
	}
}

func isAs[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

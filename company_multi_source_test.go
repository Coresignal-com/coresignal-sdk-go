package coresignal

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"reflect"
	"testing"
)

func deref[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}

type recorded struct {
	method      string
	requestURI  string
	contentType string
	body        []byte
}

func recordingClient(t *testing.T, status int, header http.Header, body string) (*Client, *[]recorded) {
	t.Helper()
	var requests []recorded
	client := serverClient(t, func(writer http.ResponseWriter, request *http.Request) {
		sent, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
		}
		requests = append(requests, recorded{request.Method, request.RequestURI, request.Header.Get("Content-Type"), sent})
		for name, values := range header {
			writer.Header()[name] = values
		}
		writer.WriteHeader(status)
		if _, err := io.WriteString(writer, body); err != nil {
			t.Error(err)
		}
	})
	return client, &requests
}

func TestCollectByIDGetsTheRecordOfTheID(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 12345, "company_name": "Example Inc"}`)

	response, err := client.CompanyMultiSource.CollectByID(context.Background(), 12345,
		&CompanyCollectParams{Fields: []string{"id", "company_name"}})

	if err != nil || response.Data.CompanyName == nil || *response.Data.CompanyName != "Example Inc" {
		t.Fatalf("got %v, %v", response, err)
	}
	want := recorded{http.MethodGet, "/cdapi/v2/company_multi_source/collect/12345?fields=id&fields=company_name", "",
		[]byte{}}
	if !reflect.DeepEqual((*requests)[0], want) {
		t.Fatalf("sent %+v, want %+v", (*requests)[0], want)
	}
}

func TestCollectGetsTheRecordOfAProfileURL(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 12345}`)

	_, err := client.CompanyMultiSource.Collect(context.Background(),
		" https://www.example.com/company/example-inc#jobs ", nil)

	if err != nil {
		t.Fatal(err)
	}
	if uri := (*requests)[0].requestURI; uri != "/cdapi/v2/company_multi_source/collect/https%3A//www.example.com/company/example-inc" {
		t.Fatalf("sent %s", uri)
	}
}

func TestCollectRefusesANameItCannotSendBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)

	for _, company := range []string{"", " ", "#jobs", ".", "..", "example/../inc"} {
		if _, err := client.CompanyMultiSource.Collect(context.Background(), company, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("Collect(%q) gave %v, want an invalid argument", company, err)
		}
	}
	if _, err := client.CompanyMultiSource.CollectByID(context.Background(), -1, nil); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("CollectByID(-1) gave %v, want an invalid argument", err)
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestCollectOfACompanyThatDoesNotExistIsANotFoundError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "Company not found"}`)

	_, err := client.CompanyMultiSource.CollectByID(context.Background(), 1, nil)

	if notFound, ok := errors.AsType[*NotFoundError](err); !ok || notFound.Message != "Company not found" {
		t.Fatalf("got %v", err)
	}
}

func TestSearchESDSLSendsTheQueryAndThePaging(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{
		"X-Next-Page-After": {"cursor-2"},
		"X-Total-Results":   {"2500"},
	}, `[1, 2, 3]`)
	query := map[string]any{"match": map[string]any{"company_name": "<Example> & Co"}}

	response, err := client.CompanyMultiSource.SearchESDSL(context.Background(), query,
		&SearchESDSLParams{Sort: []string{"_score", "id"}, ItemsPerPage: new(3), After: new("cursor-1")})

	if err != nil || !reflect.DeepEqual(response.Data, []int64{1, 2, 3}) || *response.NextPageAfter != "cursor-2" ||
		*response.TotalResults != 2500 {
		t.Fatalf("got %+v, %v", response, err)
	}
	sent := (*requests)[0]
	var body map[string]any
	if err := json.Unmarshal(sent.body, &body); err != nil {
		t.Fatal(err)
	}
	wantBody := map[string]any{"query": query, "sort": []any{"_score", "id"}}
	if sent.method != http.MethodPost || sent.contentType != "application/json" ||
		sent.requestURI != "/cdapi/v2/company_multi_source/search/es_dsl?after=cursor-1&items_per_page=3" ||
		!reflect.DeepEqual(body, roundTrip(t, wantBody)) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func roundTrip(t *testing.T, value any) any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestSearchESDSLWithoutParamsSendsOnlyTheQuery(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	response, err := client.CompanyMultiSource.SearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)

	if err != nil || len(response.Data) != 0 || response.NextPageAfter != nil {
		t.Fatalf("got %+v, %v", response, err)
	}
	if sent := (*requests)[0]; sent.requestURI != "/cdapi/v2/company_multi_source/search/es_dsl" ||
		string(sent.body) != `{"query":{"match_all":{}}}` {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestSearchESDSLKeepsWorkingWhenAnIDChangesType(t *testing.T) {
	client, _ := recordingClient(t, http.StatusOK, nil, `[1, "2", 3]`)

	response, err := client.CompanyMultiSource.SearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}}, nil)

	if err != nil || !reflect.DeepEqual(response.Data, []int64{1, 3}) || string(response.Body) != `[1, "2", 3]` {
		t.Fatalf("got %+v, %v", response, err)
	}
}

func TestSearchESDSLRefusesANilQuery(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	var query map[string]any

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), query, nil)

	if !errors.Is(err, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests, want an invalid argument before any request", err, len(*requests))
	}
}

func TestSearchESDSLRefusesAQueryJSONCannotCarry(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), map[string]any{"boost": math.NaN()}, nil)

	if !errors.Is(err, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests, want an invalid argument before any request", err, len(*requests))
	}
}

func TestCollectSendsTheFieldsAndBundles(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 1}`)

	_, err := client.CompanyMultiSource.CollectByID(context.Background(), 1, &CompanyCollectParams{
		Bundle: []MultiSourceCompanyBundle{MultiSourceCompanyBundleCoreCompanyData, MultiSourceCompanyBundleGrowthSignals},
	})

	want := "/cdapi/v2/company_multi_source/collect/1?bundle=core_company_data&bundle=growth_signals"
	if err != nil || (*requests)[0].requestURI != want {
		t.Fatalf("sent %v, %v, want %s", *requests, err, want)
	}
}

func TestEnrichByWebsiteFindsTheRecordOfAWebsite(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 7, "website": "https://example.com"}`)

	response, err := client.CompanyMultiSource.EnrichByWebsite(context.Background(), " example.com\n",
		&CompanyCollectParams{Fields: []string{"id"}})

	if err != nil || deref(response.Data.ID) != int64(7) || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.method != http.MethodGet || sent.requestURI != "/cdapi/v2/company_multi_source/enrich?fields=id&website=example.com" {
		t.Fatalf("sent %+v", sent)
	}
}

func TestEnrichBySocialURLFindsTheRecordOfAProfile(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{"id": 7}`)

	_, err := client.CompanyMultiSource.EnrichBySocialURL(context.Background(),
		"https://www.example.com/company/example-inc ", nil)

	want := "/cdapi/v2/company_multi_source/enrich?social_url=https%3A%2F%2Fwww.example.com%2Fcompany%2Fexample-inc"
	if err != nil || (*requests)[0].requestURI != want {
		t.Fatalf("sent %v, %v, want %s", *requests, err, want)
	}
}

func TestEnrichRefusesABlankValueBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)

	for _, value := range []string{"", "  ", "\n"} {
		if _, err := client.CompanyMultiSource.EnrichByWebsite(context.Background(), value, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("EnrichByWebsite(%q) gave %v", value, err)
		}
		if _, err := client.CompanyMultiSource.EnrichBySocialURL(context.Background(), value, nil); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("EnrichBySocialURL(%q) gave %v", value, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestEnrichOfACompanyThatDoesNotExistIsANotFoundError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "Company not found"}`)
	companies := client.CompanyMultiSource

	_, byWebsite := companies.EnrichByWebsite(context.Background(), "example.com", nil)
	_, bySocialURL := companies.EnrichBySocialURL(context.Background(), "https://www.example.com/company/gone", nil)

	for _, err := range []error{byWebsite, bySocialURL} {
		if notFound, ok := errors.AsType[*NotFoundError](err); !ok || notFound.Message != "Company not found" {
			t.Fatalf("got %v", err)
		}
	}
}

func TestSearchESDSLPreviewSendsTheQueryAndTheSnapshot(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Snapshot-Token": {"snapshot-1"}},
		`[{"id": 1, "company_name": "Example Inc"}, {"id": 2}]`)
	query := map[string]any{"match_all": map[string]any{}}

	response, err := client.CompanyMultiSource.SearchESDSLPreview(context.Background(), query,
		&SearchESDSLPreviewParams{Sort: []string{"id"}, Page: new(2), Snapshot: new(true), SnapshotToken: new("token-1")})

	if err != nil || len(response.Data) != 2 || deref(response.Data[0].CompanyName) != "Example Inc" ||
		deref(response.SnapshotToken) != "snapshot-1" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.method != http.MethodPost ||
		sent.requestURI != "/cdapi/v2/company_multi_source/search/es_dsl/preview?page=2&snapshot=true&snapshot_token=token-1" ||
		!sameJSON(t, sent.body, `{"query": {"match_all": {}}, "sort": ["id"]}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestSearchFilterSendsTheFiltersAsTheBody(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, http.Header{"X-Next-Page-After": {"cursor-2"}}, `[3, 4]`)
	filters := MultiSourceCompanyFilters{
		HQCountryISO2:     Values("US", "CA"),
		Industry:          Null[string](),
		EmployeesCountGte: Value[int64](50),
		ExcludeName:       Value("Example Holdings"),
	}

	response, err := client.CompanyMultiSource.SearchFilter(context.Background(), filters,
		&SearchFilterParams{ItemsPerPage: new(2), After: new("cursor-1"), Sort: new("id")})

	if err != nil || !reflect.DeepEqual(response.Data, []int64{3, 4}) || deref(response.NextPageAfter) != "cursor-2" ||
		len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	want := `{"hq_country_iso2": ["US", "CA"], "industry": null, "employees_count_gte": 50,
		"exclude_name": "Example Holdings"}`
	if sent.method != http.MethodPost || sent.contentType != "application/json" ||
		sent.requestURI != "/cdapi/v2/company_multi_source/search/filter?after=cursor-1&items_per_page=2&sort=id" ||
		!sameJSON(t, sent.body, want) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestSearchFilterWithoutFiltersSendsAnEmptyObject(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.CompanyMultiSource.SearchFilter(context.Background(), MultiSourceCompanyFilters{}, nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
	if sent := (*requests)[0]; sent.requestURI != "/cdapi/v2/company_multi_source/search/filter" ||
		string(sent.body) != `{}` {
		t.Fatalf("sent %+v", sent)
	}
}

func TestSearchFilterRefusesAFilterJSONCannotCarry(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	filters := MultiSourceCompanyFilters{RevenueGte: Value(math.Inf(1))}

	_, err := client.CompanyMultiSource.SearchFilter(context.Background(), filters, nil)

	if !errors.Is(err, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests, want an invalid argument before any request", err, len(*requests))
	}
}

func TestSearchFilterPreviewSendsTheFiltersAndThePage(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[{"id": 5, "company_name": "Example Inc"}]`)

	response, err := client.CompanyMultiSource.SearchFilterPreview(context.Background(),
		MultiSourceCompanyFilters{Website: Value("example.com")}, &SearchFilterPreviewParams{Page: new(1), Snapshot: new(false)})

	if err != nil || len(response.Data) != 1 || deref(response.Data[0].ID) != int64(5) || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.requestURI != "/cdapi/v2/company_multi_source/search/filter/preview?page=1&snapshot=false" ||
		!sameJSON(t, sent.body, `{"website": "example.com"}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestSearchFilterPreviewRefusesAFilterJSONCannotCarry(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	filters := MultiSourceCompanyFilters{RevenueLte: Value(math.NaN())}

	_, err := client.CompanyMultiSource.SearchFilterPreview(context.Background(), filters, nil)

	if !errors.Is(err, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests, want an invalid argument before any request", err, len(*requests))
	}
}

func TestSearchFilterPreviewThatTheAPIRefusesIsARequestValidationError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusUnprocessableEntity, nil,
		`{"detail": "exclude_name cannot be null; an exclusion needs a value to exclude"}`)

	_, err := client.CompanyMultiSource.SearchFilterPreview(context.Background(),
		MultiSourceCompanyFilters{ExcludeName: Null[string]()}, nil)

	validation, ok := errors.AsType[*RequestValidationError](err)
	if !ok || validation.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("got %v", err)
	}
}

func TestSemanticSearchRefusesAThresholdOrBoostThatIsNotFinite(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)
	query := map[string]any{"match_all": map[string]any{}}

	for _, params := range []*SemanticSearchESDSLParams{{Threshold: new(math.NaN())}, {Boost: new(math.Inf(1))}} {
		if _, err := client.CompanyMultiSource.SemanticSearchESDSL(context.Background(), query, params); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("got %v, want an invalid argument", err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestSemanticSearchESDSLReturnsTheIDsAndTheSynonyms(t *testing.T) {
	body := `{"metadata": {"threshold": 0.5, "synonyms_injected": [{"field": "offerings", "original": "crm",
		"synonym": "customer relationship management", "score": 0.82, "boosted": false}]}, "results": [11, 12]}`
	client, requests := recordingClient(t, http.StatusOK, nil, body)
	query := map[string]any{"match_phrase": map[string]any{"offerings": "crm"}}

	response, err := client.CompanyMultiSource.SemanticSearchESDSL(context.Background(), query,
		&SemanticSearchESDSLParams{Sort: []string{"_score"}, ItemsPerPage: new(2), After: new("cursor-1"),
			Threshold: new(0.5), Boost: new(0.000001)})

	if err != nil || !reflect.DeepEqual(response.Data.Results, []int64{11, 12}) || response.Data.Metadata == nil ||
		deref(response.Data.Metadata.Threshold) != 0.5 || len(response.Data.Metadata.SynonymsInjected) != 1 ||
		deref(response.Data.Metadata.SynonymsInjected[0].Synonym) != "customer relationship management" ||
		len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", response, err, len(*requests))
	}
	sent := (*requests)[0]
	if sent.method != http.MethodPost ||
		sent.requestURI != "/cdapi/v2/company_multi_source/semantic_search/es_dsl?after=cursor-1&boost=0.000001&items_per_page=2&threshold=0.5" ||
		!sameJSON(t, sent.body, `{"query": {"match_phrase": {"offerings": "crm"}}, "sort": ["_score"]}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestEveryQuerySearchRefusesANilQuery(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	var query map[string]any
	companies := client.CompanyMultiSource

	_, preview := companies.SearchESDSLPreview(context.Background(), query, nil)
	_, semantic := companies.SemanticSearchESDSL(context.Background(), query, nil)

	if !errors.Is(preview, ErrInvalidArgument) || !errors.Is(semantic, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v and %v after %d requests", preview, semantic, len(*requests))
	}
}

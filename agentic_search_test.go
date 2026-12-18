package coresignal

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"path"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	agenticPrompt         = "Software companies in Germany with more than 200 employees"
	agenticQuery          = `{"bool": {"filter": [{"term": {"hq_country": "Germany"}}, {"range": {"employees_count": {"gt": 200}}}]}}`
	generatedCompanyQuery = `{"entity": "company", "query": {"query": ` + agenticQuery + `, "sort": ["employees_count"]}}`
	companyCountURI       = "/cdapi/v2/company_multi_source/search/es_dsl?items_per_page=1"
)

func agenticClient(t *testing.T, generation, search answer) (*Client, *[]recorded) {
	t.Helper()
	return routedClient(t, func(request recorded) answer {
		if strings.HasPrefix(request.requestURI, "/asapi/") {
			return generation
		}
		return search
	}, WithMaxRetries(0))
}

func okBody(body string) answer {
	return answer{status: http.StatusOK, body: body}
}

func counted(total string) answer {
	return answer{status: http.StatusOK, header: http.Header{"X-Total-Results": {total}}, body: "[12345]"}
}

func companyQuery(params *GetQueryByNLQueryParams) *GetQueryByNLQueryParams {
	if params == nil {
		params = &GetQueryByNLQueryParams{}
	}
	params.Entity = AgenticSearchCompany
	return params
}

func queryJSON(t *testing.T, query map[string]any) []byte {
	t.Helper()
	encoded, err := json.Marshal(query)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func countSearchOf(t *testing.T, requests []recorded) recorded {
	t.Helper()
	if len(requests) != 2 {
		t.Fatalf("sent %v, want the query request and one count search", requestURIs(requests))
	}
	return requests[1]
}

func sentURLs(requests []*http.Request) []string {
	urls := []string{}
	for _, request := range requests {
		urls = append(urls, request.URL.String())
	}
	return urls
}

func TestClientHasTheAgenticSearchGroup(t *testing.T) {
	client, _ := scriptedClient(t, nil)

	if client.AgenticSearch == nil {
		t.Fatal("the client has no AgenticSearch group")
	}
}

func TestGetQueryByNLQueryReturnsTheQueryItsSortAndTheCount(t *testing.T) {
	client, _ := agenticClient(t,
		answer{status: http.StatusOK, header: http.Header{"X-Credits-Remaining": {"980"}}, body: generatedCompanyQuery},
		counted("1234"))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))

	if err != nil || result.Entity != AgenticSearchCompany || result.Sort != "employees_count" ||
		deref(result.TotalResults) != 1234 || deref(result.CreditsRemaining) != 980 || result.SearchError != nil {
		t.Fatalf("got %+v, %v", result, err)
	}
	if !sameJSON(t, queryJSON(t, result.Query), agenticQuery) {
		t.Fatalf("got the query %s", queryJSON(t, result.Query))
	}
}

func TestGetQueryByNLQueryGeneratesTheQueryWithoutData(t *testing.T) {
	client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[]"))

	if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
		companyQuery(nil)); err != nil {
		t.Fatal(err)
	}

	generate := (*requests)[0]
	if generate.method != http.MethodPost || generate.requestURI != "/asapi/v1/fast" ||
		generate.contentType != "application/json" ||
		!sameJSON(t, generate.body, `{"prompt": "`+agenticPrompt+`", "return_data": false, "entity": "company"}`) {
		t.Fatalf("sent %s %s %s", generate.method, generate.requestURI, generate.body)
	}
}

func TestGetQueryByNLQueryCountsWithOneSearchOfTheQueryAndItsSort(t *testing.T) {
	client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[12345]"))

	if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
		companyQuery(nil)); err != nil {
		t.Fatal(err)
	}

	search := countSearchOf(t, *requests)
	if search.method != http.MethodPost || search.requestURI != companyCountURI ||
		!sameJSON(t, search.body, `{"query": `+agenticQuery+`, "sort": ["employees_count"]}`) {
		t.Fatalf("the search was %s %s %s", search.method, search.requestURI, search.body)
	}
}

func TestGetQueryByNLQueryAdvancedModeUsesTheAdvancedEndpoint(t *testing.T) {
	client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[]"))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
		companyQuery(&GetQueryByNLQueryParams{Mode: AgenticSearchAdvanced}))

	if err != nil || (*requests)[0].requestURI != "/asapi/v1/advanced" ||
		!sameJSON(t, queryJSON(t, result.Query), agenticQuery) {
		t.Fatalf("got %+v, %v after %v", result, err, requestURIs(*requests))
	}
}

func TestGetQueryByNLQuerySendsOnlyThePromptByDefaultAndSearchesTheReturnedData(t *testing.T) {
	client, requests := agenticClient(t, okBody(`{"entity": "employee", "query": {"query": {"match_all": {}}}}`),
		answer{status: http.StatusOK, header: http.Header{"X-Total-Results": {"0"}}, body: "[]"})

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, nil)

	if err != nil || result.Entity != AgenticSearchEmployee || deref(result.TotalResults) != 0 ||
		result.CreditsRemaining != nil {
		t.Fatalf("got %+v, %v", result, err)
	}
	search := countSearchOf(t, *requests)
	if !sameJSON(t, (*requests)[0].body, `{"prompt": "`+agenticPrompt+`", "return_data": false}`) ||
		search.requestURI != "/cdapi/v2/employee_multi_source/search/es_dsl?items_per_page=1" {
		t.Fatalf("sent %s, then %s", (*requests)[0].body, search.requestURI)
	}
}

func TestGetQueryByNLQuerySendsTheThreshold(t *testing.T) {
	for _, threshold := range []float64{0.9, 0} {
		client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[]"))

		if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
			companyQuery(&GetQueryByNLQueryParams{Threshold: &threshold})); err != nil {
			t.Fatal(err)
		}

		var sent map[string]any
		if err := json.Unmarshal((*requests)[0].body, &sent); err != nil || sent["threshold"] != threshold {
			t.Fatalf("a threshold of %v sent %s", threshold, (*requests)[0].body)
		}
	}
}

func TestGetQueryByNLQueryAutoSearchesTheDetectedData(t *testing.T) {
	client, requests := agenticClient(t,
		okBody(`{"entity": "job", "query": {"query": {"match": {"title": "data engineer"}}}}`),
		answer{status: http.StatusOK, header: http.Header{"X-Total-Results": {"57"}}, body: "[424242]"})

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), "Data engineer jobs in Berlin",
		&GetQueryByNLQueryParams{Entity: AgenticSearchAuto})

	if err != nil || result.Entity != AgenticSearchJob || deref(result.TotalResults) != 57 {
		t.Fatalf("got %+v, %v", result, err)
	}
	search := countSearchOf(t, *requests)
	var sent map[string]any
	if err := json.Unmarshal((*requests)[0].body, &sent); err != nil || sent["entity"] != "auto" ||
		search.requestURI != "/cdapi/v2/job_multi_source/search/es_dsl?items_per_page=1" {
		t.Fatalf("sent %s, then %s", (*requests)[0].body, search.requestURI)
	}
}

func TestGetQueryByNLQueryRefusesWhatItCannotSendWithoutARequest(t *testing.T) {
	nan, infinity := math.NaN(), math.Inf(1)
	negativeInfinity := math.Inf(-1)
	for name, params := range map[string]*GetQueryByNLQueryParams{
		"an unknown mode":           {Mode: "reasoning"},
		"a mode in capitals":        {Mode: "FAST"},
		"a threshold that is NaN":   {Threshold: &nan},
		"an infinite threshold":     {Threshold: &infinity},
		"a negative infinite value": {Threshold: &negativeInfinity},
	} {
		client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[]"))

		_, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, params)

		if !errors.Is(err, ErrInvalidArgument) || len(*requests) != 0 {
			t.Fatalf("%s gave %v after %d requests", name, err, len(*requests))
		}
	}
}

func TestGetQueryByNLQueryRefusesANilContextWithoutARequest(t *testing.T) {
	client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[]"))

	var noContext context.Context

	_, err := client.AgenticSearch.GetQueryByNLQuery(noContext, agenticPrompt, nil)

	if !errors.Is(err, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
}

func TestGetQueryByNLQueryTakesTheFirstSortFieldOrScore(t *testing.T) {
	for generatedSort, want := range map[string]string{
		`["id", "last_updated"]`:                      "id",
		`[{"employees_count": {"order": "desc"}}]`:    "_score",
		`["id", {"last_updated": {"order": "desc"}}]`: "_score",
		`[]`:           "_score",
		`"id"`:         "_score",
		`null`:         "_score",
		``:             "_score",
		`[""]`:         "_score",
		`["  ", "id"]`: "_score",
	} {
		body := `{"entity": "company", "query": {"query": ` + agenticQuery + `}}`
		if generatedSort != "" {
			body = `{"entity": "company", "query": {"query": ` + agenticQuery + `, "sort": ` + generatedSort + `}}`
		}
		client, requests := agenticClient(t, okBody(body), okBody("[]"))

		result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))
		if err != nil {
			t.Fatal(err)
		}

		search := countSearchOf(t, *requests)
		if result.Sort != want || !sameJSON(t, queryJSON(t, result.Query), agenticQuery) ||
			!sameJSON(t, search.body, `{"query": `+agenticQuery+`, "sort": ["`+want+`"]}`) {
			t.Fatalf("the sort %s gave %+v, and the search %s", generatedSort, result, search.body)
		}
	}
}

func TestGetQueryByNLQueryReturnsAQueryTheSDKRefusesToSearchWithTheRefusalAsTheSearchError(t *testing.T) {
	generated := `{"entity": "company", "query": {"query": {"query": {"match_all": {}}}, "sort": ["_score"]}}`
	client, requests := agenticClient(t, okBody(generated), okBody("[]"))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}

	if result.TotalResults != nil || !errors.Is(result.SearchError, ErrInvalidArgument) || len(*requests) != 1 ||
		!sameJSON(t, queryJSON(t, result.Query), `{"query": {"match_all": {}}}`) {
		t.Fatalf("got %+v after %d requests, want the query and an invalid argument after one", result, len(*requests))
	}
}

func TestGetQueryByNLQueryReturnsAQueryOverTheLengthLimitWithTheRefusalAsTheSearchError(t *testing.T) {
	ids := make([]string, 2_000)
	for index := range ids {
		ids[index] = strconv.Itoa(1_000_000 + index)
	}
	generated := `{"entity": "company", "query": {"query": {"terms": {"id": [` + strings.Join(ids, ",") +
		`]}}, "sort": ["_score"]}}`
	client, requests := agenticClient(t, okBody(generated), okBody("[]"))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}

	if result.TotalResults != nil || !errors.Is(result.SearchError, ErrInvalidArgument) || len(*requests) != 1 ||
		!strings.Contains(result.SearchError.Error(), "over 15,000") {
		t.Fatalf("got %+v after %d requests, want an invalid argument that names the limit after one", result,
			len(*requests))
	}
}

func TestGetQueryByNLQueryReturnsTheQueryWhenTheCountSearchFails(t *testing.T) {
	client, _ := agenticClient(t, okBody(generatedCompanyQuery),
		answer{status: http.StatusUnprocessableEntity, body: `{"detail": "Sort field is not allowed"}`})

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}

	refused, isValidation := errors.AsType[*RequestValidationError](result.SearchError)
	if result.TotalResults != nil || !isValidation || refused.Message != "Sort field is not allowed" ||
		!sameJSON(t, queryJSON(t, result.Query), agenticQuery) {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestGetQueryByNLQueryReturnsTheErrorWhenTheQueryCannotBeGenerated(t *testing.T) {
	client, requests := agenticClient(t,
		answer{status: http.StatusUnprocessableEntity, body: `{"detail": "Could not determine the entity"}`},
		okBody("[]"))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
		&GetQueryByNLQueryParams{Entity: AgenticSearchAuto})

	refused, isValidation := errors.AsType[*RequestValidationError](err)
	if result != nil || !isValidation || refused.Message != "Could not determine the entity" || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests", result, err, len(*requests))
	}
}

func TestGetQueryByNLQueryNeedsAQueryAndAnEntityItCanSearch(t *testing.T) {
	for body, problem := range map[string]string{
		`{"entity": "company"}`:                                         "no query",
		`{"entity": "company", "query": {"sort": ["id"]}}`:              "no query",
		`{"entity": "company", "query": {"query": "match everything"}}`: "no query",
		`["company"]`: "no query",
		``:            "no query",
		`{"query": {"query": ` + agenticQuery + `}}`:                        "no entity",
		`{"entity": null, "query": {"query": ` + agenticQuery + `}}`:        "no entity",
		`{"entity": ["company"], "query": {"query": ` + agenticQuery + `}}`: "no entity",
		`{"entity": {"name": "company"}, "query": {"query": {}}}`:           "no entity",
		`{"entity": "post", "query": {"query": ` + agenticQuery + `}}`:      `"post" data`,
		`{"entity": "auto", "query": {"query": ` + agenticQuery + `}}`:      `"auto" data`,
	} {
		client, requests := agenticClient(t, okBody(body), okBody("[]"))

		result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
			&GetQueryByNLQueryParams{Entity: AgenticSearchAuto})

		if result != nil || !errors.Is(err, ErrUnexpectedResponse) || !strings.Contains(err.Error(), problem) ||
			len(*requests) != 1 {
			t.Fatalf("the answer %s gave %+v, %v after %d requests", body, result, err, len(*requests))
		}
	}
}

func TestGetQueryByNLQueryNeverShowsTheAPIKeyInAnUnexpectedResponseError(t *testing.T) {
	client, _ := agenticClient(t, okBody(`{"entity": "`+testKey+`", "query": {"query": {}}}`), okBody("[]"))

	_, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, nil)

	if !errors.Is(err, ErrUnexpectedResponse) || strings.Contains(err.Error(), testKey) {
		t.Fatalf("got %v", err)
	}
}

func TestGetQueryByNLQueryReturnsTheErrorsThatStopTheGeneration(t *testing.T) {
	for status, isWanted := range map[int]func(error) bool{
		http.StatusUnauthorized: func(err error) bool {
			_, matched := errors.AsType[*AuthenticationError](err)
			return matched
		},
		http.StatusPaymentRequired: func(err error) bool {
			_, matched := errors.AsType[*PaymentRequiredError](err)
			return matched
		},
		http.StatusTooManyRequests: func(err error) bool {
			_, matched := errors.AsType[*RateLimitError](err)
			return matched
		},
	} {
		client, requests := agenticClient(t, answer{status: status, body: `{"detail": "Refused"}`}, okBody("[]"))

		result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))

		if result != nil || !isWanted(err) || !strings.Contains(err.Error(), "Refused") || len(*requests) != 1 {
			t.Fatalf("a %d gave %+v, %v after %d requests", status, result, err, len(*requests))
		}
	}
}

func TestGetQueryByNLQuerySendsThePromptUnchanged(t *testing.T) {
	prompt := `  Inžinieriai Vilniuje, 10+ metų patirtis, "Python" <b>&</b>  `
	client, requests := agenticClient(t, okBody(generatedCompanyQuery), okBody("[]"))

	if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), prompt, companyQuery(nil)); err != nil {
		t.Fatal(err)
	}

	var sent map[string]any
	if err := json.Unmarshal((*requests)[0].body, &sent); err != nil || sent["prompt"] != prompt {
		t.Fatalf("sent %s", (*requests)[0].body)
	}
}

func TestGetQueryByNLQueryRetriesA503OnTheGeneration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusServiceUnavailable, nil, `{"detail": "Unavailable"}`),
			status(http.StatusOK, nil, generatedCompanyQuery),
			status(http.StatusOK, http.Header{"X-Total-Results": {"8"}}, "[12345]"),
		}, WithMaxRetries(0))
		start := time.Now()

		result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil),
			WithMaxRetries(1))

		if err != nil || deref(result.TotalResults) != 8 || len(transport.requests) != 3 ||
			time.Since(start) != 500*time.Millisecond {
			t.Fatalf("got %+v, %v after %d requests and %v", result, err, len(transport.requests), time.Since(start))
		}
	})
}

func TestGetQueryByNLQueryCountsOnTheDatasetOfTheReturnedData(t *testing.T) {
	for _, entity := range []AgenticSearchEntity{AgenticSearchEmployee, AgenticSearchCompany, AgenticSearchJob} {
		client, requests := agenticClient(t,
			okBody(`{"entity": "`+string(entity)+`", "query": {"query": {"match_all": {}}}}`), counted("3"))

		result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
			&GetQueryByNLQueryParams{Entity: AgenticSearchAuto})

		if err != nil || result.Entity != entity || deref(result.TotalResults) != 3 {
			t.Fatalf("%s gave %+v, %v after %v", entity, result, err, requestURIs(*requests))
		}
		want := "/cdapi/v2/" + string(entity) + "_multi_source/search/es_dsl?items_per_page=1"
		if search := countSearchOf(t, *requests); search.requestURI != want {
			t.Fatalf("%s searched %s, want %s", entity, search.requestURI, want)
		}
	}
}

func TestGetQueryByNLQueryReturnsAServerErrorOfTheCountSearch(t *testing.T) {
	client, _ := agenticClient(t, okBody(generatedCompanyQuery),
		answer{status: http.StatusInternalServerError, body: `{"detail": "Internal error"}`})

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}

	if _, isServer := errors.AsType[*ServerError](result.SearchError); !isServer ||
		result.TotalResults != nil || !sameJSON(t, queryJSON(t, result.Query), agenticQuery) {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestGetQueryByNLQueryReturnsAConnectionErrorOfTheCountSearch(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, generatedCompanyQuery),
		failure(errors.New("connection reset by peer")),
	}, WithMaxRetries(0))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}

	if _, isTransport := errors.AsType[*TransportError](result.SearchError); !isTransport ||
		result.TotalResults != nil || result.Sort != "employees_count" {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestGetQueryByNLQueryReturnsTheQueryWhenTheContextIsCanceledDuringTheCount(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, generatedCompanyQuery),
		func(*http.Request) (*http.Response, error) {
			cancel()
			return nil, context.Canceled
		},
	}, WithMaxRetries(0))

	result, err := client.AgenticSearch.GetQueryByNLQuery(ctx, agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}

	if !errors.Is(result.SearchError, context.Canceled) || result.TotalResults != nil ||
		!sameJSON(t, queryJSON(t, result.Query), agenticQuery) {
		t.Fatalf("got %+v", result)
	}
}

func TestGetQueryByNLQueryGivesNoCountWhenTheSearchSendsNone(t *testing.T) {
	client, _ := agenticClient(t, okBody(generatedCompanyQuery), okBody("[12345]"))

	result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil))

	if err != nil || result.TotalResults != nil || result.SearchError != nil {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestGetQueryByNLQueryRetriesA503OnTheCountSearch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, generatedCompanyQuery),
			status(http.StatusServiceUnavailable, nil, `{"detail": "Unavailable"}`),
			status(http.StatusOK, http.Header{"X-Total-Results": {"5"}}, "[12345]"),
		}, WithMaxRetries(0))
		start := time.Now()

		result, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt, companyQuery(nil),
			WithMaxRetries(1))

		if err != nil || deref(result.TotalResults) != 5 || result.SearchError != nil || len(transport.requests) != 3 ||
			time.Since(start) != 500*time.Millisecond {
			t.Fatalf("got %+v, %v after %d requests and %v", result, err, len(transport.requests), time.Since(start))
		}
	})
}

func TestGetQueryByNLQueryKeepsTheNumbersOfTheQueryExact(t *testing.T) {
	query := `{"bool": {"filter": [{"term": {"id": 9007199254740993}}, {"range": {"score": {"gte": 0.1}}}]}}`
	client, requests := agenticClient(t, okBody(`{"entity": "company", "query": {"query": `+query+`}}`), okBody("[]"))

	if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
		companyQuery(nil)); err != nil {
		t.Fatal(err)
	}

	if sent := string(countSearchOf(t, *requests).body); !strings.Contains(sent, "9007199254740993") ||
		!strings.Contains(sent, `"gte":0.1`) {
		t.Fatalf("the count search sent %s", sent)
	}
}

func TestAgenticSearchAndTheCountSearchShareTheDefaultHost(t *testing.T) {
	transport := &script{steps: []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, generatedCompanyQuery),
		status(http.StatusOK, nil, "[]"),
	}}
	client, err := NewClient(WithAPIKey(testKey), WithHTTPClient(&http.Client{Transport: transport}),
		WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
		companyQuery(nil)); err != nil {
		t.Fatal(err)
	}

	sent := sentURLs(transport.requests)
	want := []string{"https://api.coresignal.com/asapi/v1/fast", "https://api.coresignal.com" + companyCountURI}
	if !reflect.DeepEqual(sent, want) {
		t.Fatalf("sent %v, want %v", sent, want)
	}
}

func TestAgenticSearchReachesBothAPIsUnderTheBaseURL(t *testing.T) {
	for baseURL, host := range map[string]string{
		"https://api.example.com/":               "https://api.example.com",
		"https://gateway.example.com/coresignal": "https://gateway.example.com/coresignal",
	} {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, generatedCompanyQuery),
			status(http.StatusOK, nil, "[]"),
		}, WithBaseURL(baseURL), WithMaxRetries(0))

		if _, err := client.AgenticSearch.GetQueryByNLQuery(context.Background(), agenticPrompt,
			companyQuery(nil)); err != nil {
			t.Fatal(err)
		}

		sent := sentURLs(transport.requests)
		want := []string{host + "/asapi/v1/fast", host + companyCountURI}
		if !reflect.DeepEqual(sent, want) {
			t.Fatalf("%s sent %v, want %v", baseURL, sent, want)
		}
	}
}

func twoStepClient(t *testing.T, refuseFirstCollectOf string) (*Client, *[]recorded, map[string]int) {
	t.Helper()
	collects := map[string]int{}
	client, requests := routedClient(t, func(request recorded) answer {
		switch {
		case strings.HasPrefix(request.requestURI, "/asapi/v1/fast"):
			return okBody(generatedCompanyQuery)
		case strings.Contains(request.requestURI, "/search/es_dsl"):
			return answer{status: http.StatusOK, header: http.Header{"X-Total-Results": {"2"}}, body: "[12345, 12346]"}
		}
		id := path.Base(request.requestURI)
		collects[id]++
		if id == refuseFirstCollectOf && collects[id] == 1 {
			return answer{status: http.StatusPaymentRequired, body: `{"detail": "Insufficient credits"}`}
		}
		return okBody(`{"id": ` + id + `}`)
	}, WithMaxRetries(0))
	return client, requests, collects
}

func TestTheGeneratedQueryAndSortGoIntoSearchAndCollectUnchanged(t *testing.T) {
	client, requests, _ := twoStepClient(t, "")
	ctx := context.Background()
	unpaced := math.Inf(1)

	query, err := client.AgenticSearch.GetQueryByNLQuery(ctx, agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.CompanyMultiSource.SearchAndCollect(ctx, query.Query, query.Sort, 2,
		&CompanySearchAndCollectParams{RequestsPerSecond: &unpaced})

	if err != nil || !reflect.DeepEqual(recordIDs(result.Records), []int64{12345, 12346}) ||
		deref(result.TotalResults) != 2 || deref(query.TotalResults) != 2 {
		t.Fatalf("got %+v, %v", result, err)
	}
	for _, request := range *requests {
		if strings.Contains(request.requestURI, "/search/es_dsl") &&
			!sameJSON(t, request.body, `{"query": `+agenticQuery+`, "sort": ["employees_count"]}`) {
			t.Fatalf("searched %s with %s", request.requestURI, request.body)
		}
	}
}

func TestResumingAfterA402CollectsEachMatchOnce(t *testing.T) {
	client, _, collects := twoStepClient(t, "12346")
	ctx := context.Background()
	unpaced := math.Inf(1)

	query, err := client.AgenticSearch.GetQueryByNLQuery(ctx, agenticPrompt, companyQuery(nil))
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.CompanyMultiSource.SearchAndCollect(ctx, query.Query, query.Sort, 2,
		&CompanySearchAndCollectParams{RequestsPerSecond: &unpaced})
	if _, stopped := errors.AsType[*PaymentRequiredError](first.StoppedBy); err != nil || !stopped ||
		!reflect.DeepEqual(recordIDs(first.Records), []int64{12345}) {
		t.Fatalf("got %+v, %v", first, err)
	}
	rest, err := client.CompanyMultiSource.SearchAndCollect(ctx, query.Query, query.Sort, 2-len(first.Records),
		&CompanySearchAndCollectParams{RequestsPerSecond: &unpaced, Resume: first.Resume})

	if err != nil || !reflect.DeepEqual(recordIDs(rest.Records), []int64{12346}) || collects["12345"] != 1 {
		t.Fatalf("got %+v, %v, with collects %v", rest, err, collects)
	}
}

func TestAnAgenticSearchGroupMadeByHandRefusesEveryCall(t *testing.T) {
	var zero Client
	for _, group := range []*AgenticSearch{{}, nil, zero.AgenticSearch} {
		result, err := group.GetQueryByNLQuery(context.Background(), agenticPrompt, nil)

		if result != nil || !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("got %+v, %v", result, err)
		}
	}
}

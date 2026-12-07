package coresignal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
)

const (
	agenticSearchPath = "/asapi/v1"
	defaultSort       = "_score"
)

// AgenticSearchMode is how Agentic Search generates a query. Its values are the AgenticSearchMode constants.
type AgenticSearchMode string

const (
	// AgenticSearchFast is optimized for speed.
	AgenticSearchFast AgenticSearchMode = "fast"
	// AgenticSearchAdvanced handles more complex prompts, and is slower.
	AgenticSearchAdvanced AgenticSearchMode = "advanced"
)

// AgenticSearchEntity is the data an Agentic Search query searches. Its values are the AgenticSearchEntity constants.
type AgenticSearchEntity string

const (
	// AgenticSearchEmployee is Multi-source Employee Data.
	AgenticSearchEmployee AgenticSearchEntity = "employee"
	// AgenticSearchCompany is Multi-source Company Data.
	AgenticSearchCompany AgenticSearchEntity = "company"
	// AgenticSearchJob is Multi-source Jobs Data.
	AgenticSearchJob AgenticSearchEntity = "job"
	// AgenticSearchAuto detects the data from the prompt, as GetQueryByNLQueryParams.Entity. A result never has it.
	AgenticSearchAuto AgenticSearchEntity = "auto"
)

// GetQueryByNLQueryParams holds the settings of GetQueryByNLQuery. A nil *GetQueryByNLQueryParams generates a query of
// employee data in fast mode.
type GetQueryByNLQueryParams struct {
	// Mode is AgenticSearchFast, optimized for speed, or AgenticSearchAdvanced, for more complex prompts and slower.
	// Both take the same settings and give the same result. It is AgenticSearchFast when empty.
	Mode AgenticSearchMode
	// Entity is the data to search: AgenticSearchEmployee, AgenticSearchCompany or AgenticSearchJob, or
	// AgenticSearchAuto to detect it from the prompt. When the detection is not confident, the API refuses the request
	// and charges no credits. Employee data is searched when it is empty.
	Entity AgenticSearchEntity
	// Threshold is the minimum similarity, from 0 to 1, for a synonym to be added to the search. Higher values keep
	// only closer synonyms. The API uses 0.97 when it is nil.
	Threshold *float64
}

// NLQueryResult is the query GetQueryByNLQuery generated from a prompt, and how many records it matches.
type NLQueryResult struct {
	// Entity is the data the query searches: AgenticSearchEmployee, AgenticSearchCompany or AgenticSearchJob. With
	// AgenticSearchAuto, it is the data detected from the prompt.
	Entity AgenticSearchEntity
	// Query is the generated query, in Elasticsearch Query DSL, without its sort. Pass it with Sort to the
	// SearchAndCollect or SearchESDSL function of the same data, such as Client.CompanyMultiSource.SearchAndCollect.
	// Its numbers are json.Number values, so they are sent back exactly as the API wrote them.
	Query map[string]any
	// Sort is the field the generated query sorts by, or "_score" when the API names no field, a blank one, or gives
	// its sort in another form than a list of field names, such as {"employees_count": {"order": "desc"}}.
	Sort string
	// TotalResults is how many records the query matches, or nil when the search that counts them failed or the API
	// did not report a count.
	TotalResults *int
	// CreditsRemaining is the number of credits left on the account after generating the query, or nil when the API
	// did not say.
	CreditsRemaining *int
	// SearchError is the error of the search that counts the matches, or nil when it succeeded. The query is returned
	// even then, because generating it was charged.
	SearchError error
}

// AgenticSearch holds the functions of Agentic Search: describe the records you want in plain words and get a query
// that finds them. Use it as Client.AgenticSearch.
//
// GetQueryByNLQuery returns the query and how many records it matches, without collecting any. Check the count, then
// collect as many records as you need with the SearchAndCollect function of the data the query searches.
type AgenticSearch struct {
	client *Client
}

// Format prints only the group's name, so printing it with any fmt verb never shows the API key.
func (AgenticSearch) Format(state fmt.State, _ rune) {
	_, _ = fmt.Fprint(state, "coresignal.AgenticSearch")
}

type nlQueryBody struct {
	Prompt     string              `json:"prompt"`
	ReturnData bool                `json:"return_data"`
	Entity     AgenticSearchEntity `json:"entity,omitempty"`
	Threshold  *float64            `json:"threshold,omitempty"`
}

// GetQueryByNLQuery generates an Elasticsearch Query DSL query from a prompt and counts the records it matches.
//
// Agentic Search generates the query without running it, and that request is charged. The function then sends one
// SearchESDSL request of the same data to count the matches, which costs no credits. No record is collected: pass
// Query and Sort to the SearchAndCollect function of that data to collect as many records as you choose. When the
// count fails, even because ctx was canceled or reached its deadline, the call still returns the result with the
// query and no error, and SearchError says why the count failed.
//
// The error wraps ErrInvalidArgument, before any request, when ctx is nil, an option cannot be used, Mode is not
// AgenticSearchFast or AgenticSearchAdvanced, or Threshold is not a finite number. It is a *RequestValidationError
// when the API does not accept the prompt, Entity or Threshold, or cannot detect the data with AgenticSearchAuto. It
// wraps ErrUnexpectedResponse when the API returns no query, no entity for it, or a query for data this version of
// the SDK cannot search.
func (a *AgenticSearch) GetQueryByNLQuery(
	ctx context.Context, prompt string, params *GetQueryByNLQueryParams, options ...RequestOption,
) (*NLQueryResult, error) {
	if a == nil || a.client == nil {
		return nil, groupWithoutClient()
	}
	var settings GetQueryByNLQueryParams
	if params != nil {
		settings = *params
	}
	mode := settings.Mode
	if mode == "" {
		mode = AgenticSearchFast
	}
	if mode != AgenticSearchFast && mode != AgenticSearchAdvanced {
		return nil, invalidArgument(`the mode must be "fast" or "advanced"`)
	}
	if settings.Threshold != nil && (math.IsNaN(*settings.Threshold) || math.IsInf(*settings.Threshold, 0)) {
		return nil, invalidArgument("the threshold must be a finite number")
	}
	body, err := jsonBody(nlQueryBody{Prompt: prompt, Entity: settings.Entity, Threshold: settings.Threshold})
	if err != nil {
		return nil, err
	}
	call := exchange{method: http.MethodPost, path: agenticSearchPath + "/" + string(mode), body: body}
	generated, err := request[json.RawMessage](ctx, a.client, call, options)
	if err != nil {
		return nil, err
	}
	entity, query, sort, err := generatedQuery(generated.Body)
	if err != nil {
		return nil, unexpectedResponse(hideAPIKey(err.Error(), a.client.apiKey()))
	}
	result := &NLQueryResult{Entity: entity, Query: query, Sort: sort, CreditsRemaining: generated.CreditsRemaining}
	one := 1
	page, err := a.countSearch(entity)(ctx, query, &SearchESDSLParams{Sort: []string{sort}, ItemsPerPage: &one},
		options...)
	if err != nil {
		result.SearchError = err
	} else {
		result.TotalResults = page.TotalResults
	}
	return result, nil
}

func (a *AgenticSearch) countSearch(entity AgenticSearchEntity) func(
	context.Context, map[string]any, *SearchESDSLParams, ...RequestOption,
) (*Response[[]int64], error) {
	switch entity {
	case AgenticSearchCompany:
		return a.client.CompanyMultiSource.SearchESDSL
	case AgenticSearchJob:
		return a.client.JobMultiSource.SearchESDSL
	default:
		return a.client.EmployeeMultiSource.SearchESDSL
	}
}

func generatedQuery(body []byte) (AgenticSearchEntity, map[string]any, string, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var data any
	if decoder.Decode(&data) != nil {
		data = nil
	}
	generated, _ := data.(map[string]any)
	wrapper, _ := generated["query"].(map[string]any)
	query, found := wrapper["query"].(map[string]any)
	if !found {
		return "", nil, "", errors.New("the API returned no query")
	}
	name, found := generated["entity"].(string)
	if !found {
		return "", nil, "", errors.New("the API returned no entity for the query")
	}
	entity := AgenticSearchEntity(name)
	if entity != AgenticSearchEmployee && entity != AgenticSearchCompany && entity != AgenticSearchJob {
		return "", nil, "", fmt.Errorf("the API returned a query for %q data, which this version of the SDK cannot "+
			"search: update the github.com/Coresignal-com/coresignal-sdk-go module", name)
	}
	return entity, query, generatedSort(wrapper["sort"]), nil
}

func generatedSort(sort any) string {
	fields, _ := sort.([]any)
	if len(fields) == 0 {
		return defaultSort
	}
	for _, field := range fields {
		if _, text := field.(string); !text {
			return defaultSort
		}
	}
	first, _ := fields[0].(string)
	if strings.TrimSpace(first) == "" {
		return defaultSort
	}
	return first
}

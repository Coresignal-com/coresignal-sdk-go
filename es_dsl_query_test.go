package coresignal

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"testing"
)

func wrappedQuery() map[string]any {
	return map[string]any{"query": map[string]any{"match": map[string]any{"company_name": "Example"}}}
}

func TestEveryESDSLFunctionRefusesAQueryWrappedInAQueryKeyBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	ctx := context.Background()
	companies, employees, jobs := client.CompanyMultiSource, client.EmployeeMultiSource, client.JobMultiSource
	wholeBody := wrappedQuery()
	wholeBody["sort"] = []string{"id"}

	calls := map[string]func() error{
		"companies.SearchESDSL": func() error {
			_, err := companies.SearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"companies.SearchESDSLPreview": func() error {
			_, err := companies.SearchESDSLPreview(ctx, wrappedQuery(), nil)
			return err
		},
		"companies.SemanticSearchESDSL": func() error {
			_, err := companies.SemanticSearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"companies.BulkCollectESDSL": func() error {
			_, err := companies.BulkCollectESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"companies.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(companies.IterSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"companies.IterSearchESDSLPreview": func() error {
			return errors.Join(errorsOf(companies.IterSearchESDSLPreview(ctx, wrappedQuery(), nil))...)
		},
		"companies.IterSemanticSearchESDSL": func() error {
			return errors.Join(errorsOf(companies.IterSemanticSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"companies.SearchAndCollect": func() error {
			_, err := companies.SearchAndCollect(ctx, wholeBody, "id", 1, nil)
			return err
		},
		"employees.SearchESDSL": func() error {
			_, err := employees.SearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"employees.SearchESDSLPreview": func() error {
			_, err := employees.SearchESDSLPreview(ctx, wrappedQuery(), nil)
			return err
		},
		"employees.SemanticSearchESDSL": func() error {
			_, err := employees.SemanticSearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"employees.BulkCollectESDSL": func() error {
			_, err := employees.BulkCollectESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"employees.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(employees.IterSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"employees.IterSearchESDSLPreview": func() error {
			return errors.Join(errorsOf(employees.IterSearchESDSLPreview(ctx, wrappedQuery(), nil))...)
		},
		"employees.IterSemanticSearchESDSL": func() error {
			return errors.Join(errorsOf(employees.IterSemanticSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"employees.SearchAndCollect": func() error {
			_, err := employees.SearchAndCollect(ctx, wholeBody, "id", 1, nil)
			return err
		},
		"jobs.SearchESDSL": func() error {
			_, err := jobs.SearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"jobs.SearchESDSLPreview": func() error {
			_, err := jobs.SearchESDSLPreview(ctx, wrappedQuery(), nil)
			return err
		},
		"jobs.SemanticSearchESDSL": func() error {
			_, err := jobs.SemanticSearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"jobs.BulkCollectESDSL": func() error {
			_, err := jobs.BulkCollectESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"jobs.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(jobs.IterSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"jobs.IterSearchESDSLPreview": func() error {
			return errors.Join(errorsOf(jobs.IterSearchESDSLPreview(ctx, wrappedQuery(), nil))...)
		},
		"jobs.IterSemanticSearchESDSL": func() error {
			return errors.Join(errorsOf(jobs.IterSemanticSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"jobs.SearchAndCollect": func() error {
			_, err := jobs.SearchAndCollect(ctx, wholeBody, "id", 1, nil)
			return err
		},
		"companyPosts.SearchESDSL": func() error {
			_, err := client.CompanyPost.SearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"companyPosts.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(client.CompanyPost.IterSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
		"employeePosts.SearchESDSL": func() error {
			_, err := client.EmployeePost.SearchESDSL(ctx, wrappedQuery(), nil)
			return err
		},
		"employeePosts.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(client.EmployeePost.IterSearchESDSL(ctx, wrappedQuery(), nil))...)
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()

			if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), `top-level "query" key`) {
				t.Fatalf("got %v, want an invalid argument that names the query key", err)
			}
		})
	}
	if len(*requests) != 0 {
		t.Fatalf("%d requests were sent, want none", len(*requests))
	}
}

func TestTheRefusalSaysWhereASortInTheBodyGoes(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	wholeBody := wrappedQuery()
	wholeBody["sort"] = []string{"id"}

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), wholeBody, nil)

	if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "sort parameter") {
		t.Fatalf("got %v, want an invalid argument that says where the sort goes", err)
	}
	if len(*requests) != 0 {
		t.Fatalf("%d requests were sent, want none", len(*requests))
	}
}

func TestAQueryKeyBelowTheTopLevelIsSentAsItIs(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[1]`)
	nested := map[string]any{"nested": map[string]any{
		"path": "experience", "query": map[string]any{"match": map[string]any{"experience.title": "engineer"}},
	}}

	response, err := client.EmployeeMultiSource.SearchESDSL(context.Background(), nested, nil)

	want := `{"query":{"nested":{"path":"experience","query":{"match":{"experience.title":"engineer"}}}}}`
	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %+v, %v after %d requests, want one request", response, err, len(*requests))
	}
	if sent := string((*requests)[0].body); len(response.Data) != 1 || sent != want {
		t.Fatalf("got %+v and sent %s, want %s", response, sent, want)
	}
}

const (
	tooLong = "bytes as compact UTF-8 JSON, over 15,000; the API limits a query to 15,000 characters"
	byIDs   = "use CollectManyByID, or BulkCollectIDs"
)

func queryOf(t *testing.T, size int, character string) map[string]any {
	t.Helper()
	base, err := json.Marshal(map[string]any{"match": map[string]any{"company_name": ""}})
	if err != nil {
		t.Fatal(err)
	}
	room := size - len(base)
	text := strings.Repeat(character, room/len(character)) + strings.Repeat("a", room%len(character))
	if len(base)+len(text) != size {
		t.Fatalf("built %d bytes, want %d", len(base)+len(text), size)
	}
	return map[string]any{"match": map[string]any{"company_name": text}}
}

func idsQuery(count int) map[string]any {
	ids := make([]int, count)
	for index := range ids {
		ids[index] = 1_000_000 + index
	}
	return map[string]any{"bool": map[string]any{"filter": []any{map[string]any{"terms": map[string]any{"id": ids}}}}}
}

func TestEveryESDSLSearchRefusesAQueryOverTheLengthLimitBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	ctx := context.Background()
	companies, employees, jobs := client.CompanyMultiSource, client.EmployeeMultiSource, client.JobMultiSource
	long := queryOf(t, 15_001, "é")

	calls := map[string]func() error{
		"companies.SearchESDSL": func() error {
			_, err := companies.SearchESDSL(ctx, long, nil)
			return err
		},
		"companies.SearchESDSLPreview": func() error {
			_, err := companies.SearchESDSLPreview(ctx, long, nil)
			return err
		},
		"companies.SemanticSearchESDSL": func() error {
			_, err := companies.SemanticSearchESDSL(ctx, long, nil)
			return err
		},
		"companies.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(companies.IterSearchESDSL(ctx, long, nil))...)
		},
		"companies.IterSearchESDSLPreview": func() error {
			return errors.Join(errorsOf(companies.IterSearchESDSLPreview(ctx, long, nil))...)
		},
		"companies.IterSemanticSearchESDSL": func() error {
			return errors.Join(errorsOf(companies.IterSemanticSearchESDSL(ctx, long, nil))...)
		},
		"companies.SearchAndCollect": func() error {
			_, err := companies.SearchAndCollect(ctx, long, "id", 1, nil)
			return err
		},
		"employees.SearchESDSL": func() error {
			_, err := employees.SearchESDSL(ctx, long, nil)
			return err
		},
		"employees.SearchESDSLPreview": func() error {
			_, err := employees.SearchESDSLPreview(ctx, long, nil)
			return err
		},
		"employees.SemanticSearchESDSL": func() error {
			_, err := employees.SemanticSearchESDSL(ctx, long, nil)
			return err
		},
		"employees.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(employees.IterSearchESDSL(ctx, long, nil))...)
		},
		"employees.IterSearchESDSLPreview": func() error {
			return errors.Join(errorsOf(employees.IterSearchESDSLPreview(ctx, long, nil))...)
		},
		"employees.IterSemanticSearchESDSL": func() error {
			return errors.Join(errorsOf(employees.IterSemanticSearchESDSL(ctx, long, nil))...)
		},
		"employees.SearchAndCollect": func() error {
			_, err := employees.SearchAndCollect(ctx, long, "id", 1, nil)
			return err
		},
		"jobs.SearchESDSL": func() error {
			_, err := jobs.SearchESDSL(ctx, long, nil)
			return err
		},
		"jobs.SearchESDSLPreview": func() error {
			_, err := jobs.SearchESDSLPreview(ctx, long, nil)
			return err
		},
		"jobs.SemanticSearchESDSL": func() error {
			_, err := jobs.SemanticSearchESDSL(ctx, long, nil)
			return err
		},
		"jobs.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(jobs.IterSearchESDSL(ctx, long, nil))...)
		},
		"jobs.IterSearchESDSLPreview": func() error {
			return errors.Join(errorsOf(jobs.IterSearchESDSLPreview(ctx, long, nil))...)
		},
		"jobs.IterSemanticSearchESDSL": func() error {
			return errors.Join(errorsOf(jobs.IterSemanticSearchESDSL(ctx, long, nil))...)
		},
		"jobs.SearchAndCollect": func() error {
			_, err := jobs.SearchAndCollect(ctx, long, "id", 1, nil)
			return err
		},
		"companyPosts.SearchESDSL": func() error {
			_, err := client.CompanyPost.SearchESDSL(ctx, long, nil)
			return err
		},
		"companyPosts.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(client.CompanyPost.IterSearchESDSL(ctx, long, nil))...)
		},
		"employeePosts.SearchESDSL": func() error {
			_, err := client.EmployeePost.SearchESDSL(ctx, long, nil)
			return err
		},
		"employeePosts.IterSearchESDSL": func() error {
			return errors.Join(errorsOf(client.EmployeePost.IterSearchESDSL(ctx, long, nil))...)
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()

			if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), tooLong) {
				t.Fatalf("got %v, want an invalid argument that names the limit", err)
			}
		})
	}
	if len(*requests) != 0 {
		t.Fatalf("%d requests were sent, want none", len(*requests))
	}
}

func TestBulkCollectESDSLSendsAQueryOverTheLengthLimit(t *testing.T) {
	client, requests := recordingClient(t, http.StatusCreated, nil, `{"request_id": "request-1"}`)
	ctx := context.Background()
	long := queryOf(t, 15_001, "é")

	_, companyErr := client.CompanyMultiSource.BulkCollectESDSL(ctx, long, nil)
	_, employeeErr := client.EmployeeMultiSource.BulkCollectESDSL(ctx, long, nil)
	_, jobErr := client.JobMultiSource.BulkCollectESDSL(ctx, long, nil)

	if err := errors.Join(companyErr, employeeErr, jobErr); err != nil || len(*requests) != 3 {
		t.Fatalf("got %v after %d requests, want three requests", err, len(*requests))
	}
}

func TestTheLengthRefusalNamesTheSizeOfTheQuery(t *testing.T) {
	client, _ := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), queryOf(t, 15_001, "é"), nil)

	if err == nil || !strings.Contains(err.Error(), "15,001 bytes as compact UTF-8 JSON") ||
		strings.Contains(err.Error(), byIDs) {
		t.Fatalf("got %v, want the size of the query and no pointer to collecting by ID", err)
	}
}

func TestATermsQueryOnIDOverTheLengthLimitIsPointedToCollectingByID(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.JobMultiSource.SearchESDSL(context.Background(), idsQuery(2_000), nil)

	if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), byIDs) || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests, want an invalid argument that points to collecting by ID", err,
			len(*requests))
	}
}

func TestTheSortIsNotCountedInTheLengthLimit(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[1]`)

	response, err := client.CompanyMultiSource.SearchESDSL(context.Background(), queryOf(t, 15_000, "é"),
		&SearchESDSLParams{Sort: []string{"_score"}})

	if err != nil || len(*requests) != 1 || len(response.Data) != 1 {
		t.Fatalf("got %+v, %v after %d requests, want one request", response, err, len(*requests))
	}
}

func TestALineSeparatorCountsAsItsThreeUTF8BytesInTheLengthLimit(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)

	_, err := client.CompanyMultiSource.SearchESDSLPreview(context.Background(), queryOf(t, 15_000, "\u2028"), nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests, want one request", err, len(*requests))
	}
}

type escapedText string

func (text escapedText) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(text))
}

func TestTheLengthLimitCountsTheQueryAsTheAPIWritesIt(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[1]`)
	base := len(`{"match":{"company_name":""}}`)
	query := map[string]any{"match": map[string]any{"company_name": escapedText(strings.Repeat("&", 15_000-base))}}

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), query, nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests, want one request", err, len(*requests))
	}
}

func TestSearchAndCollectNamesTheQuerysOwnSortBeforeItsLength(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[]`)
	long := queryOf(t, 15_001, "é")
	long["sort"] = []string{"id"}

	_, err := client.CompanyMultiSource.SearchAndCollect(context.Background(), long, "id", 1, nil)

	if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "its own sort") || len(*requests) != 0 {
		t.Fatalf("got %v after %d requests, want the own sort refused", err, len(*requests))
	}
}

func TestALongQueryWithAShortIDListGetsNoPointerToCollectingByID(t *testing.T) {
	client, _ := recordingClient(t, http.StatusOK, nil, `[]`)
	query := map[string]any{"bool": map[string]any{
		"filter": []any{map[string]any{"terms": map[string]any{"id": []int{1, 2}}}},
		"must":   []any{queryOf(t, 15_001, "é")},
	}}

	_, err := client.JobMultiSource.SearchESDSL(context.Background(), query, nil)

	if !errors.Is(err, ErrInvalidArgument) || strings.Contains(err.Error(), byIDs) {
		t.Fatalf("got %v, want the length refused without the pointer to collecting by ID", err)
	}
}

func TestANegativeZeroCountsAsTheIntegerTheAPIReads(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `[1]`)
	base := len(`{"match":{"company_name":{"boost":0,"query":""}}}`)
	query := map[string]any{"match": map[string]any{"company_name": map[string]any{
		"boost": math.Copysign(0, -1), "query": strings.Repeat("a", 15_000-base),
	}}}

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), query, nil)

	if err != nil || len(*requests) != 1 {
		t.Fatalf("got %v after %d requests, want one request", err, len(*requests))
	}
}

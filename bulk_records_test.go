package coresignal

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	firstRequest  = "433869ec-0a98-4dcd-9b13-db4df58260f5"
	secondRequest = "9a1f2b3c-4d5e-4f60-8a7b-1c2d3e4f5a6b"
	thirdRequest  = "5c6d7e8f-9a0b-4c1d-8e2f-3a4b5c6d7e8f"
	firstFile     = "json/part-1234-example.json.gz"
	otherFile     = "json/part-5678-example.json.gz"
	perRequest    = 10_000
)

type bulkAnswer struct {
	status int
	body   []byte
}

type bulkServer struct {
	t        *testing.T
	mutex    sync.Mutex
	answers  map[string][]bulkAnswer
	requests []recorded
}

func newBulkServer(t *testing.T) (*Client, *bulkServer) {
	t.Helper()
	server := &bulkServer{t: t, answers: map[string][]bulkAnswer{}}
	client := serverClient(t, func(writer http.ResponseWriter, request *http.Request) {
		sent, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
		}
		server.mutex.Lock()
		defer server.mutex.Unlock()
		server.requests = append(server.requests, recorded{request.Method, request.URL.Path, "", sent})
		key := request.Method + " " + request.URL.Path
		queue := server.answers[key]
		if len(queue) == 0 {
			t.Errorf("no answer left for %s", key)
			writer.WriteHeader(http.StatusTeapot)
			return
		}
		server.answers[key] = queue[1:]
		writer.WriteHeader(queue[0].status)
		if _, err := writer.Write(queue[0].body); err != nil {
			t.Error(err)
		}
	})
	return client, server
}

func (s *bulkServer) answer(method, path string, status int, body []byte) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	key := method + " /cdapi/v2/data_requests/" + path
	s.answers[key] = append(s.answers[key], bulkAnswer{status, body})
}

func (s *bulkServer) started(dataset, kind, requestID string) {
	s.answer(http.MethodPost, dataset+"/"+kind, http.StatusCreated, []byte(`{"request_id": "`+requestID+`"}`))
}

func (s *bulkServer) ready(requestID string, files map[string][]byte, order ...string) {
	names, err := json.Marshal(map[string][]string{"data_request_files": order})
	if err != nil {
		s.t.Fatal(err)
	}
	s.answer(http.MethodGet, requestID+"/files", http.StatusOK, names)
	for _, name := range order {
		s.answer(http.MethodGet, requestID+"/files/"+name, http.StatusOK, files[name])
	}
}

func (s *bulkServer) sent() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	lines := make([]string, 0, len(s.requests))
	for _, request := range s.requests {
		lines = append(lines, request.method+" "+request.requestURI)
	}
	return lines
}

func (s *bulkServer) body(index int) []byte {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.requests[index].body
}

func jsonl(t *testing.T, records ...string) []byte {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write([]byte(strings.Join(records, "\n") + "\n\n")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

func bulkIDsOf[Record any](t *testing.T, records iter.Seq2[Record, error], id func(Record) *int64) ([]int64, error) {
	t.Helper()
	var ids []int64
	for record, err := range records {
		if err != nil {
			return ids, err
		}
		ids = append(ids, *id(record))
	}
	return ids, nil
}

func companyRecordID(record BulkRecord[MultiSourceCompanyResponseModel]) *int64 {
	return record.Data.ID
}

func employeeRecordID(record BulkRecord[MultiSourceEmployeeResponseModel]) *int64 {
	return record.Data.ID
}

func jobRecordID(record BulkRecord[MultiSourceJobResponseModel]) *int64 {
	return record.Data.ID
}

var noRecordsBody = []byte(`{"detail": "No records found"}`)

func checkNoRecords(t *testing.T, err error) {
	t.Helper()
	notFound, isNotFound := errors.AsType[*NotFoundError](err)
	_, isAPIError := errors.AsType[*APIError](err)
	if !errors.Is(err, ErrNoRecords) || !isNotFound || !isAPIError {
		t.Fatalf("got %v, want an error that matches ErrNoRecords, *NotFoundError and *APIError", err)
	}
	if notFound.StatusCode != http.StatusNotFound || notFound.Message != "No records found" ||
		!bytes.Equal(notFound.Body, noRecordsBody) || notFound.Attempts != 1 {
		t.Errorf("got status %d, message %q, body %s and %d attempts", notFound.StatusCode, notFound.Message,
			notFound.Body, notFound.Attempts)
	}
	if err.Error() != notFound.Error() || strings.Contains(err.Error(), firstRequest) {
		t.Errorf("got the text %q, want the not found error's own %q", err, notFound)
	}
}

func sequence(count int) []int64 {
	ids := make([]int64, count)
	for index := range ids {
		ids[index] = int64(index + 1)
	}
	return ids
}

func TestIterBulkCollectIDsStartsWaitsDownloadsAndGivesTheRecords(t *testing.T) {
	for _, dataset := range []string{"company_multi_source", "employee_multi_source", "job_multi_source"} {
		t.Run(dataset, func(t *testing.T) {
			client, server := newBulkServer(t)
			server.started(dataset, "ids", firstRequest)
			server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`, `{"id": 2}`)}, firstFile)
			ctx := context.Background()

			var ids []int64
			var err error
			switch dataset {
			case "company_multi_source":
				ids, err = bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(ctx, []int64{1, 2}, nil),
					companyRecordID)
			case "employee_multi_source":
				ids, err = bulkIDsOf(t, client.EmployeeMultiSource.IterBulkCollectIDs(ctx, []int64{1, 2}, nil),
					employeeRecordID)
			default:
				ids, err = bulkIDsOf(t, client.JobMultiSource.IterBulkCollectIDs(ctx, []int64{1, 2}, nil),
					jobRecordID)
			}

			want := []string{
				"POST /cdapi/v2/data_requests/" + dataset + "/ids",
				"GET /cdapi/v2/data_requests/" + firstRequest + "/files",
				"GET /cdapi/v2/data_requests/" + firstRequest + "/files/" + firstFile,
			}
			if err != nil || !slices.Equal(ids, []int64{1, 2}) || !slices.Equal(server.sent(), want) {
				t.Fatalf("got %v, %v after %v", ids, err, server.sent())
			}
			if !sameJSON(t, server.body(0), `{"ids": [1, 2]}`) {
				t.Fatalf("sent %s", server.body(0))
			}
		})
	}
}

func TestIterBulkCollectIDsGivesTheRecordsOfEveryFileInOrder(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{
		firstFile: jsonl(t, `{"id": 1}`), otherFile: jsonl(t, `{"id": 2}`, `{"id": 3}`),
	}, firstFile, otherFile)

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1, 2, 3}, nil),
		companyRecordID)

	if err != nil || !slices.Equal(ids, []int64{1, 2, 3}) {
		t.Fatalf("got %v, %v", ids, err)
	}
}

func TestIterBulkCollectIDsSendsMoreThan10000IDsAsRequestsOneAfterAnother(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("job_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`)}, firstFile)
	server.started("job_multi_source", "ids", secondRequest)
	server.ready(secondRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 10001}`)}, firstFile)
	all := sequence(perRequest + 1)

	ids, err := bulkIDsOf(t, client.JobMultiSource.IterBulkCollectIDs(context.Background(), all, nil), jobRecordID)

	if err != nil || !slices.Equal(ids, []int64{1, perRequest + 1}) {
		t.Fatalf("got %v, %v", ids, err)
	}
	if got := server.sent()[3]; got != "POST /cdapi/v2/data_requests/job_multi_source/ids" {
		t.Fatalf("the fourth request is %s, want the second start", got)
	}
	first, err := json.Marshal(map[string][]int64{"ids": all[:perRequest]})
	if err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, server.body(0), string(first)) || !sameJSON(t, server.body(3), `{"ids": [10001]}`) {
		t.Fatal("the requests did not split the IDs at 10,000")
	}
}

func TestIterBulkCollectIDsStartsNoFurtherRequestWhenTheLoopEndsEarly(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`, `{"id": 2}`)}, firstFile)

	for record, err := range client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), sequence(perRequest+1),
		nil) {
		if err != nil || *record.Data.ID != 1 {
			t.Fatalf("got %+v, %v", record, err)
		}
		break
	}

	starts := 0
	for _, request := range server.sent() {
		if strings.HasPrefix(request, http.MethodPost) {
			starts++
		}
	}
	if starts != 1 {
		t.Fatalf("%d requests were started, want 1", starts)
	}
}

func TestIterBulkCollectIDsCollectsAnIDGivenMoreThanOnceOnce(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("employee_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 7}`, `{"id": 8}`)}, firstFile)

	collected := client.EmployeeMultiSource.IterBulkCollectIDs(context.Background(), []int64{7, 8, 7, 8}, nil)
	_, err := bulkIDsOf(t, collected, employeeRecordID)

	if err != nil || !sameJSON(t, server.body(0), `{"ids": [7, 8]}`) {
		t.Fatalf("got %v and sent %s", err, server.body(0))
	}
}

func TestIterBulkCollectIDsSendsNoRequestForNoIDs(t *testing.T) {
	client, server := newBulkServer(t)

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), nil, nil),
		companyRecordID)

	if err != nil || len(ids) != 0 || len(server.sent()) != 0 {
		t.Fatalf("got %v, %v after %v", ids, err, server.sent())
	}
}

func TestIterBulkCollectIDsRefusesWhatItCannotUseBeforeAnyRequest(t *testing.T) {
	client, server := newBulkServer(t)
	zero := time.Duration(0)
	cases := map[string]struct {
		ids    []int64
		params *IterBulkCollectIDsParams
	}{
		"an ID of 0":          {[]int64{1, 0}, nil},
		"a zero PollInterval": {[]int64{1}, &IterBulkCollectIDsParams{PollInterval: &zero}},
		"a zero MaxWait":      {[]int64{1}, &IterBulkCollectIDsParams{MaxWait: &zero}},
	}
	for name, refused := range cases {
		t.Run(name, func(t *testing.T) {
			records := client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), refused.ids, refused.params)
			_, err := bulkIDsOf(t, records, companyRecordID)

			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("got %v, want an invalid argument", err)
			}
		})
	}
	if len(server.sent()) != 0 {
		t.Fatalf("requests were sent: %v", server.sent())
	}
}

func TestIterBulkCollectESDSLSendsTheQueryAndLimitAndGivesTheRecords(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "es_dsl", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`, `{"id": 2}`)}, firstFile)
	limit := 2
	query := map[string]any{"match": map[string]any{"company_name": "Example"}}

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectESDSL(context.Background(), query,
		&IterBulkCollectESDSLParams{Limit: &limit}), companyRecordID)

	if err != nil || !slices.Equal(ids, []int64{1, 2}) {
		t.Fatalf("got %v, %v", ids, err)
	}
	want := `{"es_dsl_query": {"query": {"match": {"company_name": "Example"}}}, "limit": 2}`
	if !sameJSON(t, server.body(0), want) {
		t.Fatalf("sent %s", server.body(0))
	}
}

func TestIterBulkCollectESDSLOfEveryDatasetUsesItsDataRequest(t *testing.T) {
	client, server := newBulkServer(t)
	query := map[string]any{"match_all": map[string]any{}}
	server.started("employee_multi_source", "es_dsl", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`)}, firstFile)
	server.started("job_multi_source", "es_dsl", secondRequest)
	server.ready(secondRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 2}`)}, firstFile)

	employees, employeeErr := bulkIDsOf(t,
		client.EmployeeMultiSource.IterBulkCollectESDSL(context.Background(), query, nil), employeeRecordID)
	jobs, jobErr := bulkIDsOf(t, client.JobMultiSource.IterBulkCollectESDSL(context.Background(), query, nil),
		jobRecordID)

	if err := errors.Join(employeeErr, jobErr); err != nil || !slices.Equal(employees, []int64{1}) ||
		!slices.Equal(jobs, []int64{2}) {
		t.Fatalf("got %v and %v, %v", employees, jobs, err)
	}
}

func TestIterBulkCollectESDSLRefusesAWrappedQueryBeforeAnyRequest(t *testing.T) {
	client, server := newBulkServer(t)

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectESDSL(context.Background(), wrappedQuery(), nil),
		companyRecordID)

	if !errors.Is(err, ErrInvalidArgument) || len(server.sent()) != 0 {
		t.Fatalf("got %v after %v", err, server.sent())
	}
}

func TestIterBulkCollectIDsEndsWithTheErrorOfALaterRequestAfterTheRecordsBeforeIt(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`)}, firstFile)
	server.answer(http.MethodPost, "company_multi_source/ids", http.StatusPaymentRequired,
		[]byte(`{"detail": "Insufficient credits"}`))

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(),
		sequence(perRequest+1), nil), companyRecordID)

	if _, isPayment := errors.AsType[*PaymentRequiredError](err); !isPayment || !slices.Equal(ids, []int64{1}) {
		t.Fatalf("got %v, %v", ids, err)
	}
}

func TestIterBulkCollectIDsGivesAnUnexpectedResponseForAStartWithoutARequestID(t *testing.T) {
	client, server := newBulkServer(t)
	server.answer(http.MethodPost, "company_multi_source/ids", http.StatusCreated, []byte(`{}`))

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1}, nil),
		companyRecordID)

	if !errors.Is(err, ErrUnexpectedResponse) {
		t.Fatalf("got %v, want an unexpected response", err)
	}
}

func TestIterBulkCollectIDsGivesAnErrorForADamagedFile(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: []byte("not gzip")}, firstFile)

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1}, nil),
		companyRecordID)

	if err == nil {
		t.Fatal("got no error for a file that is not gzip")
	}
}

func TestIterBulkCollectIDsLeavesNoTemporaryFile(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("TMPDIR", folder)
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`, `{"id": 2}`)}, firstFile)

	for _, err := range client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1, 2}, nil) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}

	if entries, err := os.ReadDir(folder); err != nil || len(entries) != 0 {
		t.Fatalf("the temporary folder holds %v, %v", entries, err)
	}
}

func TestIterBulkCollectIDsGivesARecordWithALineSeparatorInItsTextAsOneRecord(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("job_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{
		firstFile: jsonl(t, "{\"id\": 1, \"description\": \"a\u2028b\u2029c\"}", `{"id": 2}`),
	}, firstFile)

	var descriptions []string
	for record, err := range client.JobMultiSource.IterBulkCollectIDs(context.Background(), []int64{1, 2}, nil) {
		if err != nil {
			t.Fatal(err)
		}
		if record.Data.Description != nil {
			descriptions = append(descriptions, *record.Data.Description)
		}
	}

	if !slices.Equal(descriptions, []string{"a\u2028b\u2029c"}) {
		t.Fatalf("got %q", descriptions)
	}
}

func TestIterBulkCollectPassesOnProgressToTheWaitForTheRequestsFiles(t *testing.T) {
	client, server := newBulkServer(t)
	ctx := context.Background()
	query := map[string]any{"match_all": map[string]any{}}
	for _, kind := range []string{"ids", "es_dsl"} {
		server.started("company_multi_source", kind, firstRequest)
		server.answer(http.MethodGet, firstRequest+"/files", http.StatusAccepted, []byte(`{}`))
		server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`)}, firstFile)
	}
	var heard []WaitProgress
	onProgress := func(progress WaitProgress) error {
		heard = append(heard, progress)
		return nil
	}
	interval := time.Millisecond

	byID, idsErr := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(ctx, []int64{1},
		&IterBulkCollectIDsParams{PollInterval: &interval, OnProgress: onProgress}), companyRecordID)
	byQuery, queryErr := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectESDSL(ctx, query,
		&IterBulkCollectESDSLParams{PollInterval: &interval, OnProgress: onProgress}), companyRecordID)

	if err := errors.Join(idsErr, queryErr); err != nil || !slices.Equal(byID, []int64{1}) ||
		!slices.Equal(byQuery, []int64{1}) || len(heard) != 2 {
		t.Fatalf("got %v and %v, %v, heard %+v", byID, byQuery, err, heard)
	}
	for _, progress := range heard {
		if progress.RequestID != firstRequest || progress.Polls != 1 {
			t.Fatalf("heard %+v", heard)
		}
	}
}

func TestIterBulkCollectIDsEndsWithTheErrorOfOnProgressAndNamesTheRequest(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.answer(http.MethodGet, firstRequest+"/files", http.StatusAccepted, []byte(`{}`))
	stop := errors.New("stop waiting")

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1},
		&IterBulkCollectIDsParams{OnProgress: func(WaitProgress) error { return stop }}), companyRecordID)

	if !errors.Is(err, stop) || !strings.Contains(err.Error(), firstRequest) || len(server.sent()) != 2 {
		t.Fatalf("got %v after %v", err, server.sent())
	}
}

func TestIterBulkCollectIDsEndsASplitCollectWithANotFoundErrorOfOnProgressInsteadOfSkippingTheRequest(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.answer(http.MethodGet, firstRequest+"/files", http.StatusAccepted, []byte(`{}`))
	server.answer(http.MethodGet, secondRequest+"/files", http.StatusNotFound, []byte(`{"detail": "No records found"}`))
	ctx := context.Background()
	lookUp := func(WaitProgress) error {
		_, err := client.DataRequests.Files(ctx, secondRequest)
		return err
	}

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(ctx, sequence(perRequest+1),
		&IterBulkCollectIDsParams{OnProgress: lookUp}), companyRecordID)

	want := []string{
		"POST /cdapi/v2/data_requests/company_multi_source/ids",
		"GET /cdapi/v2/data_requests/" + firstRequest + "/files",
		"GET /cdapi/v2/data_requests/" + secondRequest + "/files",
	}
	if _, notFound := errors.AsType[*NotFoundError](err); !notFound || errors.Is(err, ErrNoRecords) ||
		!strings.Contains(err.Error(), firstRequest) || !slices.Equal(server.sent(), want) {
		t.Fatalf("got %v after %v", err, server.sent())
	}
}

func TestIterBulkCollectIDsGivesAPlainNotFoundErrorThatNamesTheRequestForAFirstFileNotFound(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.answer(http.MethodGet, firstRequest+"/files", http.StatusOK,
		[]byte(`{"data_request_files": ["`+firstFile+`"]}`))
	server.answer(http.MethodGet, firstRequest+"/files/"+firstFile, http.StatusNotFound,
		[]byte(`{"detail": "Not found"}`))

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1}, nil),
		companyRecordID)

	_, isNotFound := errors.AsType[*NotFoundError](err)
	if !isNotFound || errors.Is(err, ErrNoRecords) || !strings.Contains(err.Error(), firstRequest) {
		t.Fatalf("got %v, want a plain not found error that names the request", err)
	}
}

func TestIterBulkCollectESDSLGivesAPlainNotFoundErrorForALaterFileAfterTheRecordsBeforeIt(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "es_dsl", firstRequest)
	server.answer(http.MethodGet, firstRequest+"/files", http.StatusOK,
		[]byte(`{"data_request_files": ["`+firstFile+`", "`+otherFile+`"]}`))
	server.answer(http.MethodGet, firstRequest+"/files/"+firstFile, http.StatusOK, jsonl(t, `{"id": 1}`))
	server.answer(http.MethodGet, firstRequest+"/files/"+otherFile, http.StatusNotFound,
		[]byte(`{"detail": "Not found"}`))

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectESDSL(context.Background(),
		map[string]any{"match_all": map[string]any{}}, nil), companyRecordID)

	_, isNotFound := errors.AsType[*NotFoundError](err)
	if !isNotFound || errors.Is(err, ErrNoRecords) || !strings.Contains(err.Error(), firstRequest) ||
		!slices.Equal(ids, []int64{1}) {
		t.Fatalf("got %v, %v, want the first record and then a plain not found error", ids, err)
	}
}

func TestIterBulkCollectIDsDoesNotSkipAFileNotFoundOfALaterSplitRequest(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`)}, firstFile)
	server.started("company_multi_source", "ids", secondRequest)
	server.answer(http.MethodGet, secondRequest+"/files", http.StatusOK,
		[]byte(`{"data_request_files": ["`+firstFile+`"]}`))
	server.answer(http.MethodGet, secondRequest+"/files/"+firstFile, http.StatusNotFound,
		[]byte(`{"detail": "Not found"}`))

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(),
		sequence(perRequest+1), nil), companyRecordID)

	_, isNotFound := errors.AsType[*NotFoundError](err)
	if !isNotFound || errors.Is(err, ErrNoRecords) || !strings.Contains(err.Error(), secondRequest) ||
		!slices.Equal(ids, []int64{1}) {
		t.Fatalf("got %v, %v, want the first request's record and then a plain not found error", ids, err)
	}
}

func TestIterBulkCollectIDsStopsBeforeAnyRequestWhenNoTemporaryFileCanBeMade(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir()+"/missing")
	client, server := newBulkServer(t)

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1}, nil),
		companyRecordID)

	if err == nil || len(server.sent()) != 0 {
		t.Fatalf("got %v after %v, want an error before any request", err, server.sent())
	}
}

func TestIterBulkCollectIDsStopsReadingAFileWhenTheContextIsDone(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`, `{"id": 2}`, `{"id": 3}`)},
		firstFile)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var ids []int64
	var last error
	for record, err := range client.CompanyMultiSource.IterBulkCollectIDs(ctx, []int64{1, 2, 3}, nil) {
		if err != nil {
			last = err
			break
		}
		ids = append(ids, *record.Data.ID)
		cancel()
	}

	if !errors.Is(last, context.Canceled) || !slices.Equal(ids, []int64{1}) {
		t.Fatalf("got %v and %v, want one record and then the context's error", ids, last)
	}
}

func TestIterBulkCollectIDsGivesAnUnexpectedResponseForAStartWithANullBody(t *testing.T) {
	client, server := newBulkServer(t)
	server.answer(http.MethodPost, "company_multi_source/ids", http.StatusCreated, []byte(`null`))

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1}, nil),
		companyRecordID)

	if !errors.Is(err, ErrUnexpectedResponse) {
		t.Fatalf("got %v, want an unexpected response", err)
	}
}

func TestIterBulkCollectIDsSkipsASplitRequestThatMatchedNoRecords(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 1}`)}, firstFile)
	server.started("company_multi_source", "ids", secondRequest)
	server.answer(http.MethodGet, secondRequest+"/files", http.StatusNotFound, []byte(`{"detail": "No records found"}`))
	server.started("company_multi_source", "ids", thirdRequest)
	server.ready(thirdRequest, map[string][]byte{firstFile: jsonl(t, `{"id": 20001}`)}, firstFile)

	ids, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(),
		sequence(2*perRequest+1), nil), companyRecordID)

	if err != nil || !slices.Equal(ids, []int64{1, 2*perRequest + 1}) {
		t.Fatalf("got %v, %v", ids, err)
	}
}

func TestIterBulkCollectIDsGivesErrNoRecordsWhenNoSplitRequestMatchedAnyRecords(t *testing.T) {
	client, server := newBulkServer(t)
	server.started("company_multi_source", "ids", firstRequest)
	server.answer(http.MethodGet, firstRequest+"/files", http.StatusNotFound, noRecordsBody)
	server.started("company_multi_source", "ids", secondRequest)
	server.answer(http.MethodGet, secondRequest+"/files", http.StatusNotFound, noRecordsBody)

	_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(context.Background(),
		sequence(perRequest+1), nil), companyRecordID)

	checkNoRecords(t, err)
}

func TestIterBulkCollectGivesErrNoRecordsWhenTheRequestMatchedNoRecords(t *testing.T) {
	ctx := context.Background()
	query := map[string]any{"match_all": map[string]any{}}
	collects := []struct {
		dataset, kind string
		collect       func(t *testing.T, client *Client) error
	}{
		{"company_multi_source", "ids", func(t *testing.T, client *Client) error {
			_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectIDs(ctx, []int64{1}, nil), companyRecordID)
			return err
		}},
		{"company_multi_source", "es_dsl", func(t *testing.T, client *Client) error {
			_, err := bulkIDsOf(t, client.CompanyMultiSource.IterBulkCollectESDSL(ctx, query, nil), companyRecordID)
			return err
		}},
		{"employee_multi_source", "ids", func(t *testing.T, client *Client) error {
			_, err := bulkIDsOf(t, client.EmployeeMultiSource.IterBulkCollectIDs(ctx, []int64{1}, nil),
				employeeRecordID)
			return err
		}},
		{"employee_multi_source", "es_dsl", func(t *testing.T, client *Client) error {
			_, err := bulkIDsOf(t, client.EmployeeMultiSource.IterBulkCollectESDSL(ctx, query, nil), employeeRecordID)
			return err
		}},
		{"job_multi_source", "ids", func(t *testing.T, client *Client) error {
			_, err := bulkIDsOf(t, client.JobMultiSource.IterBulkCollectIDs(ctx, []int64{1}, nil), jobRecordID)
			return err
		}},
		{"job_multi_source", "es_dsl", func(t *testing.T, client *Client) error {
			_, err := bulkIDsOf(t, client.JobMultiSource.IterBulkCollectESDSL(ctx, query, nil), jobRecordID)
			return err
		}},
	}
	for _, each := range collects {
		t.Run(each.dataset+"/"+each.kind, func(t *testing.T) {
			client, server := newBulkServer(t)
			server.started(each.dataset, each.kind, firstRequest)
			server.answer(http.MethodGet, firstRequest+"/files", http.StatusNotFound, noRecordsBody)

			checkNoRecords(t, each.collect(t, client))
		})
	}
}

func TestWaitForFilesGivesAPlainNotFoundErrorForARequestThatMatchedNoRecords(t *testing.T) {
	client, server := newBulkServer(t)
	server.answer(http.MethodGet, firstRequest+"/files", http.StatusNotFound, noRecordsBody)

	_, err := client.DataRequests.WaitForFiles(context.Background(), firstRequest, nil)

	if _, isNotFound := errors.AsType[*NotFoundError](err); !isNotFound || errors.Is(err, ErrNoRecords) {
		t.Fatalf("got %v, want a plain not found error", err)
	}
}

func TestIterBulkCollectIDsKeepsTheRecordAsTheAPISentIt(t *testing.T) {
	client, server := newBulkServer(t)
	line := `{"id": 1, "company_name": 12345, "field_added_later": "x"}`
	server.started("company_multi_source", "ids", firstRequest)
	server.ready(firstRequest, map[string][]byte{firstFile: jsonl(t, line)}, firstFile)

	for record, err := range client.CompanyMultiSource.IterBulkCollectIDs(context.Background(), []int64{1}, nil) {
		if err != nil {
			t.Fatal(err)
		}
		if *record.Data.ID != 1 || !sameJSON(t, record.Body, line) {
			t.Fatalf("got %+v and %s, want the typed fields and the whole record", record.Data, record.Body)
		}
	}
}

package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	api       = "https://api.coresignal.com/cdapi/v2"
	requestID = "433869ec-0a98-4dcd-9b13-db4df58260f5"
	fileName  = "json/part-0001-example.json.gz"
	otherFile = "json/part-0002-example.json.gz"
	bulkQuery = `{"match": {"industry": "Software Development"}}`
)

var errNetwork = errors.New("tests must not reach the network: answer with useFakeAPI")

var companies = []map[string]any{
	{
		"id":              12345,
		"company_name":    "Example Inc",
		"website":         "https://www.example.com",
		"industry":        "Software Development",
		"hq_country":      "United States",
		"employees_count": 120,
	},
	{
		"id":              12346,
		"company_name":    "Example Labs",
		"website":         "https://www.example.org",
		"industry":        "Software Development",
		"hq_country":      "United States",
		"employees_count": nil,
	},
}

func TestMain(m *testing.M) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	dial := transport.DialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return nil, errNetwork
		}
		return dial(ctx, network, address)
	}
	transport.Proxy = nil
	http.DefaultTransport = transport
	os.Exit(m.Run())
}

type exchange struct {
	method string
	url    string
	body   string
	status int
	reply  string
}

type fakeAPI struct {
	t         *testing.T
	exchanges []exchange
}

func (f *fakeAPI) RoundTrip(request *http.Request) (*http.Response, error) {
	if len(f.exchanges) == 0 {
		f.t.Errorf("unexpected request %s %s", request.Method, request.URL)
		return nil, errors.New("unexpected request")
	}
	want := f.exchanges[0]
	f.exchanges = f.exchanges[1:]
	wantURL, err := url.Parse(want.url)
	if err != nil {
		return nil, err
	}
	if request.Method != want.method || request.URL.Scheme != wantURL.Scheme || request.URL.Host != wantURL.Host ||
		request.URL.Path != wantURL.Path || !reflect.DeepEqual(request.URL.Query(), wantURL.Query()) {
		f.t.Errorf("got request %s %s, want %s %s", request.Method, request.URL, want.method, want.url)
	}
	if key := request.Header.Get("apikey"); key != "test-key" {
		f.t.Errorf("got API key %q, want the one in CORESIGNAL_API_KEY", key)
	}
	if want.body != "" {
		sent, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(decoded(f.t, sent), decoded(f.t, []byte(want.body))) {
			f.t.Errorf("got body %s, want %s", sent, want.body)
		}
	}
	return &http.Response{
		StatusCode: cmp.Or(want.status, http.StatusOK),
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(want.reply)),
		Request:    request,
	}, nil
}

func useFakeAPI(t *testing.T, exchanges ...exchange) {
	t.Helper()
	t.Setenv("CORESIGNAL_API_KEY", "test-key")
	fake := &fakeAPI{t: t, exchanges: exchanges}
	guarded := http.DefaultTransport
	http.DefaultTransport = fake
	t.Cleanup(func() {
		http.DefaultTransport = guarded
		for _, missed := range fake.exchanges {
			t.Errorf("no request %s %s was sent", missed.method, missed.url)
		}
	})
}

func jsonOf(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func decoded(t *testing.T, content []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(content, &value); err != nil {
		t.Errorf("%s is not JSON: %v", content, err)
	}
	return value
}

func gzipped(t *testing.T, content string) string {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.String()
}

func started(t *testing.T, limit string) (string, exchange) {
	t.Helper()
	queryFile := filepath.Join(t.TempDir(), "query.json")
	if err := os.WriteFile(queryFile, []byte(bulkQuery), 0o600); err != nil {
		t.Fatal(err)
	}
	return queryFile, exchange{
		method: http.MethodPost,
		url:    api + "/data_requests/company_multi_source/es_dsl",
		body:   `{"es_dsl_query": {"query": ` + bulkQuery + `}, "limit": ` + limit + `}`,
		status: http.StatusCreated,
		reply:  `{"request_id": "` + requestID + `"}`,
	}
}

func TestSavesEveryRecordAsOneJSONLine(t *testing.T) {
	var lines strings.Builder
	var want []any
	for _, company := range companies {
		lines.WriteString(jsonOf(t, company) + "\n")
		want = append(want, decoded(t, []byte(jsonOf(t, company))))
	}
	queryFile, start := started(t, "2")
	useFakeAPI(t,
		start,
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files",
			reply:  `{"data_request_files": ["` + fileName + `"]}`,
		},
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files/" + fileName,
			reply:  gzipped(t, lines.String()),
		},
	)
	output := filepath.Join(t.TempDir(), "companies.jsonl")
	var messages bytes.Buffer

	status := run(t.Context(), []string{"-limit", "2", queryFile, output}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var got []any
	for line := range strings.Lines(string(content)) {
		got = append(got, decoded(t, []byte(line)))
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got the records %v, want %v", got, want)
	}
}

func TestAFileMissingAfterSomeRecordsWereWrittenStopsTheRun(t *testing.T) {
	first := jsonOf(t, companies[0]) + "\n"
	queryFile, start := started(t, "2")
	useFakeAPI(t,
		start,
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files",
			reply:  `{"data_request_files": ["` + fileName + `", "` + otherFile + `"]}`,
		},
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files/" + fileName,
			reply:  gzipped(t, first),
		},
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files/" + otherFile,
			status: http.StatusNotFound,
			reply:  `{"detail": "Not found"}`,
		},
	)
	output := filepath.Join(t.TempDir(), "companies.jsonl")
	var messages bytes.Buffer

	status := run(t.Context(), []string{"-limit", "2", queryFile, output}, &messages, &messages)

	if status != 1 {
		t.Fatalf("got exit status %d, want 1:\n%s", status, &messages)
	}
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := decoded(t, content), decoded(t, []byte(first)); !reflect.DeepEqual(got, want) {
		t.Errorf("got the file %q, want only the first record", content)
	}
}

func TestAFileMissingBeforeAnyRecordWasWrittenStopsTheRun(t *testing.T) {
	queryFile, start := started(t, "2")
	useFakeAPI(t,
		start,
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files",
			reply:  `{"data_request_files": ["` + fileName + `"]}`,
		},
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files/" + fileName,
			status: http.StatusNotFound,
			reply:  `{"detail": "Not found"}`,
		},
	)
	var messages bytes.Buffer

	status := run(t.Context(), []string{"-limit", "2", queryFile, filepath.Join(t.TempDir(), "companies.jsonl")},
		&messages, &messages)

	if status != 1 {
		t.Fatalf("got exit status %d, want 1:\n%s", status, &messages)
	}
}

func TestCollectsAtMost100CompaniesByDefault(t *testing.T) {
	queryFile, start := started(t, "100")
	useFakeAPI(t,
		start,
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files",
			status: http.StatusNotFound,
			reply:  `{"detail": "No records found"}`,
		},
	)
	var messages bytes.Buffer

	status := run(t.Context(), []string{queryFile, filepath.Join(t.TempDir(), "companies.jsonl")}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
}

func TestAQueryThatMatchesNothingLeavesAnEmptyFile(t *testing.T) {
	queryFile, start := started(t, "2")
	useFakeAPI(t,
		start,
		exchange{
			method: http.MethodGet,
			url:    api + "/data_requests/" + requestID + "/files",
			status: http.StatusNotFound,
			reply:  `{"detail": "No records found"}`,
		},
	)
	output := filepath.Join(t.TempDir(), "companies.jsonl")
	var messages bytes.Buffer

	status := run(t.Context(), []string{"-limit", "2", queryFile, output}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
	if content, err := os.ReadFile(output); err != nil || len(content) > 0 {
		t.Errorf("got the file %q (%v), want an empty file", content, err)
	}
}

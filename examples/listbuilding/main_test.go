package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
)

const api = "https://api.coresignal.com/cdapi/v2"

var (
	errNetwork  = errors.New("tests must not reach the network: answer with useFakeAPI")
	listColumns = []string{"id", "company_name", "website", "industry", "hq_country", "employees_count"}
	listFields  = url.Values{"fields": listColumns, "bundle": {"core_company_data"}}.Encode()
	companies   = []map[string]any{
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
)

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
	header http.Header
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
		if !sameJSON(sent, []byte(want.body)) {
			f.t.Errorf("got body %s, want %s", sent, want.body)
		}
	}
	header := http.Header{"Content-Type": {"application/json"}}
	for name, values := range want.header {
		header[http.CanonicalHeaderKey(name)] = values
	}
	return &http.Response{
		StatusCode: cmp.Or(want.status, http.StatusOK),
		Header:     header,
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

func sameJSON(first, second []byte) bool {
	var one, other any
	return json.Unmarshal(first, &one) == nil && json.Unmarshal(second, &other) == nil && reflect.DeepEqual(one, other)
}

func jsonOf(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestWritesTheCollectedCompaniesToACSVFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		useFakeAPI(t,
			exchange{
				method: http.MethodPost,
				url:    api + "/company_multi_source/search/filter?items_per_page=2&sort=id",
				body:   `{"hq_country_iso2": "US", "industry": "Software Development"}`,
				header: http.Header{"x-total-results": {"2"}},
				reply:  "[12345, 12346]",
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12345?" + listFields,
				reply:  jsonOf(t, companies[0]),
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12346?" + listFields,
				reply:  jsonOf(t, companies[1]),
			},
		)
		output := filepath.Join(t.TempDir(), "companies.csv")
		var messages bytes.Buffer

		status := run(t.Context(), []string{
			"-country", "US", "-industry", "Software Development", "-max-records", "2", output,
		}, &messages, &messages)

		if status != 0 {
			t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
		}
		want := [][]string{
			{"id", "company_name", "website", "industry", "hq_country", "employees_count"},
			{"12345", "Example Inc", "https://www.example.com", "Software Development", "United States", "120"},
			{"12346", "Example Labs", "https://www.example.org", "Software Development", "United States", ""},
		}
		if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
			t.Errorf("got rows %q, want %q", got, want)
		}
	})
}

func TestARunStoppedByAnErrorKeepsWhatItCollectedAndExitsWith1(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		useFakeAPI(t,
			exchange{
				method: http.MethodPost,
				url:    api + "/company_multi_source/search/filter?items_per_page=2&sort=id",
				body:   `{"hq_country_iso2": "US"}`,
				reply:  "[12345, 12346]",
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12345?" + listFields,
				reply:  jsonOf(t, companies[0]),
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12346?" + listFields,
				status: http.StatusPaymentRequired,
				reply:  `{"detail": "Insufficient credits"}`,
			},
		)
		output := filepath.Join(t.TempDir(), "companies.csv")
		var messages bytes.Buffer

		status := run(t.Context(), []string{"-country", "US", "-max-records", "2", output}, &messages, &messages)

		if status != 1 {
			t.Fatalf("got exit status %d, want 1:\n%s", status, &messages)
		}
		want := [][]string{
			{"id", "company_name", "website", "industry", "hq_country", "employees_count"},
			{"12345", "Example Inc", "https://www.example.com", "Software Development", "United States", "120"},
		}
		if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
			t.Errorf("got rows %q, want only the first company %q", got, want)
		}
	})
}

func TestAResumeFileLetsTheNextRunCarryOnWhereTheLastOneStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		useFakeAPI(t,
			exchange{
				method: http.MethodPost,
				url:    api + "/company_multi_source/search/filter?items_per_page=2&sort=id",
				body:   `{"hq_country_iso2": "US"}`,
				reply:  "[12345, 12346]",
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12345?" + listFields,
				reply:  jsonOf(t, companies[0]),
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12346?" + listFields,
				status: http.StatusPaymentRequired,
				reply:  `{"detail": "Insufficient credits"}`,
			},
			exchange{
				method: http.MethodGet,
				url:    api + "/company_multi_source/collect/12346?" + listFields,
				reply:  jsonOf(t, companies[1]),
			},
		)
		folder := t.TempDir()
		output := filepath.Join(folder, "companies.csv")
		resumeFile := filepath.Join(folder, "resume.json")
		args := []string{"-country", "US", "-max-records", "2", "-resume-file", resumeFile, output}
		var messages bytes.Buffer

		first := run(t.Context(), args, &messages, &messages)
		content, err := os.ReadFile(resumeFile)
		if err != nil {
			t.Fatal(err)
		}
		var saved struct {
			Pending []int64 `json:"pending"`
		}
		if err := json.Unmarshal(content, &saved); err != nil {
			t.Fatal(err)
		}
		second := run(t.Context(), args, &messages, &messages)

		if first != 1 || second != 0 {
			t.Fatalf("got exit statuses %d and %d, want 1 and 0:\n%s", first, second, &messages)
		}
		if !reflect.DeepEqual(saved.Pending, []int64{12346}) {
			t.Errorf("the first run saved the pending IDs %v, want [12346]", saved.Pending)
		}
		want := [][]string{
			{"id", "company_name", "website", "industry", "hq_country", "employees_count"},
			{"12345", "Example Inc", "https://www.example.com", "Software Development", "United States", "120"},
			{"12346", "Example Labs", "https://www.example.org", "Software Development", "United States", ""},
		}
		if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
			t.Errorf("got rows %q, want %q", got, want)
		}
		if _, err := os.Stat(resumeFile); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the resume file is still there: %v", err)
		}
	})
}

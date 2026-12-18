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
	"slices"
	"strings"
	"testing"
)

const api = "https://api.coresignal.com/cdapi/v2"

var (
	errNetwork   = errors.New("tests must not reach the network: answer with useFakeAPI")
	enrichFields = url.Values{
		"fields": {"company_name", "industry", "hq_country", "employees_count"},
		"bundle": {"core_company_data"},
	}.Encode()
	exampleCompany = map[string]any{
		"id":              12345,
		"company_name":    "Example Inc",
		"website":         "https://www.example.com",
		"industry":        "Software Development",
		"hq_country":      "United States",
		"employees_count": 120,
	}
	enrichedHeader = []string{"company_name", "industry", "hq_country", "employees_count"}
	enrichedCells  = []string{"Example Inc", "Software Development", "United States", "120"}
	emptyCells     = []string{"", "", "", ""}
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

func enriches(t *testing.T, website string, status int, reply string) exchange {
	t.Helper()
	if reply == "" {
		encoded, err := json.Marshal(exampleCompany)
		if err != nil {
			t.Fatal(err)
		}
		reply = string(encoded)
	}
	return exchange{
		method: http.MethodGet,
		url:    api + "/company_multi_source/enrich?website=" + website + "&" + enrichFields,
		status: status,
		reply:  reply,
	}
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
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

func TestAddsTheCompanyDataToEachRowAndKeepsItsColumns(t *testing.T) {
	useFakeAPI(t,
		enriches(t, "example.com", http.StatusOK, ""),
		enriches(t, "example.net", http.StatusNotFound, `{"detail": "Company not found"}`),
	)
	source := writeFile(t, "websites.csv", "account,website\nAcme,example.com\nNobody,example.net\nBlank,\n")
	output := filepath.Join(t.TempDir(), "enriched.csv")
	var messages bytes.Buffer

	status := run(t.Context(), []string{source, output}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
	want := [][]string{
		slices.Concat([]string{"account", "website"}, enrichedHeader),
		slices.Concat([]string{"Acme", "example.com"}, enrichedCells),
		slices.Concat([]string{"Nobody", "example.net"}, emptyCells),
		slices.Concat([]string{"Blank", ""}, emptyCells),
	}
	if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
		t.Errorf("got rows %q, want %q", got, want)
	}
}

func TestARowWithoutAMatchKeepsItsOwnValueInAColumnTheRecipeAdds(t *testing.T) {
	useFakeAPI(t,
		enriches(t, "example.com", http.StatusOK, ""),
		enriches(t, "example.net", http.StatusNotFound, `{"detail": "Company not found"}`),
	)
	source := writeFile(t, "websites.csv", "website,industry\nexample.com,Retail\nexample.net,Retail\n")
	output := filepath.Join(t.TempDir(), "enriched.csv")
	var messages bytes.Buffer

	status := run(t.Context(), []string{source, output}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
	want := [][]string{
		{"website", "industry", "company_name", "hq_country", "employees_count"},
		{"example.com", "Software Development", "Example Inc", "United States", "120"},
		{"example.net", "Retail", "", "", ""},
	}
	if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
		t.Errorf("got rows %q, want %q", got, want)
	}
}

func TestAWebsiteTheAPICannotMatchToOneCompanyLeavesItsRowEmptyAndTheRunGoesOn(t *testing.T) {
	answers := []struct {
		status int
		reply  string
	}{
		{http.StatusConflict, `{"detail": "More than one company has been found"}`},
		{http.StatusUnprocessableEntity, `{"detail": "Invalid website"}`},
	}
	for _, answer := range answers {
		t.Run(http.StatusText(answer.status), func(t *testing.T) {
			useFakeAPI(t,
				enriches(t, "N%2FA", answer.status, answer.reply),
				enriches(t, "example.com", http.StatusOK, ""),
			)
			source := writeFile(t, "websites.csv", "website\nN/A\nexample.com\n")
			output := filepath.Join(t.TempDir(), "enriched.csv")
			var messages bytes.Buffer

			status := run(t.Context(), []string{source, output}, &messages, &messages)

			if status != 0 {
				t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
			}
			want := [][]string{
				slices.Concat([]string{"website"}, enrichedHeader),
				slices.Concat([]string{"N/A"}, emptyCells),
				slices.Concat([]string{"example.com"}, enrichedCells),
			}
			if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
				t.Errorf("got rows %q, want %q", got, want)
			}
		})
	}
}

func TestAnErrorAboutTheAccountStopsTheLookupsAndStillWritesEveryRow(t *testing.T) {
	useFakeAPI(t, enriches(t, "example.com", http.StatusPaymentRequired, `{"detail": "Insufficient credits"}`))
	source := writeFile(t, "websites.csv", "account,website\nAcme,example.com\nOther,example.org\n")
	output := filepath.Join(t.TempDir(), "enriched.csv")
	var messages bytes.Buffer

	status := run(t.Context(), []string{source, output}, &messages, &messages)

	if status != 1 {
		t.Fatalf("got exit status %d, want 1:\n%s", status, &messages)
	}
	if !strings.Contains(messages.String(), "row 1 of 2, example.com: ") {
		t.Errorf("the output does not say where the lookups stopped:\n%s", &messages)
	}
	want := [][]string{
		slices.Concat([]string{"account", "website"}, enrichedHeader),
		slices.Concat([]string{"Acme", "example.com"}, emptyCells),
		slices.Concat([]string{"Other", "example.org"}, emptyCells),
	}
	if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
		t.Errorf("got rows %q, want %q", got, want)
	}
}

func TestAWebsiteOnSeveralRowsIsLookedUpOnce(t *testing.T) {
	useFakeAPI(t,
		enriches(t, "example.com", http.StatusOK, ""),
		enriches(t, "example.net", http.StatusNotFound, `{"detail": "Company not found"}`),
	)
	source := writeFile(t, "websites.csv", "website\nexample.com\n example.com\nexample.net\nexample.net\n")
	output := filepath.Join(t.TempDir(), "enriched.csv")
	var messages bytes.Buffer

	status := run(t.Context(), []string{source, output}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
	var names []string
	for _, row := range readCSV(t, output)[1:] {
		names = append(names, row[1])
	}
	if want := []string{"Example Inc", "Example Inc", "", ""}; !reflect.DeepEqual(names, want) {
		t.Errorf("got the company names %q, want %q", names, want)
	}
}

func TestReadsAFileSavedByExcelAndKeepsRowsWithMoreOrFewerCells(t *testing.T) {
	useFakeAPI(t,
		enriches(t, "example.com", http.StatusOK, ""),
		enriches(t, "example.org", http.StatusNotFound, `{"detail": "Company not found"}`),
	)
	source := writeFile(t, "websites.csv", "\ufeffwebsite,account\nexample.com,Acme,extra\nexample.org\n")
	output := filepath.Join(t.TempDir(), "enriched.csv")
	var messages bytes.Buffer

	status := run(t.Context(), []string{source, output}, &messages, &messages)

	if status != 0 {
		t.Fatalf("got exit status %d, want 0:\n%s", status, &messages)
	}
	want := [][]string{
		slices.Concat([]string{"website", "account"}, enrichedHeader),
		slices.Concat([]string{"example.com", "Acme"}, enrichedCells),
		slices.Concat([]string{"example.org", ""}, emptyCells),
	}
	if got := readCSV(t, output); !reflect.DeepEqual(got, want) {
		t.Errorf("got rows %q, want %q", got, want)
	}
}

func TestAFileWithoutAWebsiteColumnIsRefusedBeforeAnyRequest(t *testing.T) {
	useFakeAPI(t)
	source := writeFile(t, "accounts.csv", "account,domain\nAcme,example.com\n")
	output := filepath.Join(t.TempDir(), "enriched.csv")
	var messages bytes.Buffer

	status := run(t.Context(), []string{source, output}, &messages, &messages)

	if status != 2 {
		t.Fatalf("got exit status %d, want 2:\n%s", status, &messages)
	}
	if _, err := os.Stat(output); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the output file was written: %v", err)
	}
}

package coresignal

import (
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPathSegmentEscapesEverythingButUnreservedCharactersAndSlashes(t *testing.T) {
	cases := map[string]string{
		"example-inc":    "example-inc",
		"  example-inc ": "example-inc",
		"12345":          "12345",
		"https://www.example.com/company/example-inc#about": "https%3A//www.example.com/company/example-inc",
		"example inc":     "example%20inc",
		"a+b@c,d;e=f$g&h": "a%2Bb%40c%2Cd%3Be%3Df%24g%26h",
		"ünï~._-":         "%C3%BCn%C3%AF~._-",
		"percent%20":      "percent%2520",
	}
	for value, want := range cases {
		got, err := pathSegment(value)

		if err != nil || got != want {
			t.Fatalf("pathSegment(%q) = %q, %v, want %q", value, got, err, want)
		}
	}
}

func TestPathSegmentRefusesEmptyAndDotSegments(t *testing.T) {
	for _, value := range []string{"", "   ", "#about", " #about", ".", "..", "a/./b", "a/../b", "https://example.com/.."} {
		if _, err := pathSegment(value); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("pathSegment(%q) gave %v, want an invalid argument", value, err)
		}
	}
}

func TestIDSegmentTakesZeroAndUp(t *testing.T) {
	for id, want := range map[int64]string{0: "0", 12345: "12345", math.MaxInt64: "9223372036854775807"} {
		if got, err := idSegment(id); err != nil || got != want {
			t.Fatalf("idSegment(%d) = %q, %v", id, got, err)
		}
	}
	if _, err := idSegment(-1); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("idSegment(-1) gave %v, want an invalid argument", err)
	}
}

type exampleParams struct {
	Fields    []string  `url:"fields"`
	Page      *int      `url:"page"`
	Snapshot  *bool     `url:"snapshot"`
	Token     *string   `url:"snapshot_token"`
	Limit     *uint     `url:"limit"`
	Ratios    []float64 `url:"ratio"`
	Sort      []string  `json:"sort"`
	Ignored   *string   `url:"-"`
	unchecked string
}

func TestQueryValuesFollowTheURLTags(t *testing.T) {
	page := 2
	params := &exampleParams{
		Fields:    []string{"id", "company_name"},
		Page:      &page,
		Snapshot:  new(true),
		Token:     new(""),
		Limit:     new(uint(5)),
		Ratios:    []float64{0.5, 0.000001, 2},
		Sort:      []string{"id"},
		Ignored:   new("ignored"),
		unchecked: "unchecked",
	}

	got, err := queryValues(params)

	want := url.Values{
		"fields":         {"id", "company_name"},
		"page":           {"2"},
		"snapshot":       {"true"},
		"snapshot_token": {""},
		"limit":          {"5"},
		"ratio":          {"0.5", "0.000001", "2"},
	}
	if err != nil || got.Encode() != want.Encode() {
		t.Fatalf("got %v, %v, want %v", got, err, want)
	}
}

func TestQueryValuesRefuseANumberThatIsNotFinite(t *testing.T) {
	for _, ratio := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		got, err := queryValues(&exampleParams{Ratios: []float64{1, ratio}})

		if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "ratio") || got != nil {
			t.Fatalf("queryValues(%v) = %v, %v, want an invalid argument naming ratio", ratio, got, err)
		}
	}
}

func TestQueryValuesOfNothingAreEmpty(t *testing.T) {
	var params *exampleParams
	for _, value := range []any{nil, params, &exampleParams{}, "not a struct"} {
		if got, err := queryValues(value); err != nil || len(got) != 0 {
			t.Fatalf("queryValues(%#v) = %v, %v, want none", value, got, err)
		}
	}
}

func TestJSONBodyKeepsTextAsItIs(t *testing.T) {
	body, err := jsonBody(map[string]any{"query": map[string]any{"match": "<a> & <b>"}})

	if err != nil || string(body) != `{"query":{"match":"<a> & <b>"}}` {
		t.Fatalf("got %s, %v", body, err)
	}
}

func TestJSONBodyRefusesWhatJSONCannotCarry(t *testing.T) {
	for _, value := range []any{math.NaN(), math.Inf(1), make(chan int)} {
		if _, err := jsonBody(map[string]any{"value": value}); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("jsonBody(%v) gave %v, want an invalid argument", value, err)
		}
	}
}

type exampleRecord struct {
	ID   *int    `json:"id"`
	Name *string `json:"name"`
}

func TestDecodeLeavesAFieldOfAnotherTypeEmpty(t *testing.T) {
	record, err := decode[exampleRecord]([]byte(`{"id": "one", "name": "Example Inc", "new_field": [1]}`))

	if err != nil || record.ID != nil || record.Name == nil || *record.Name != "Example Inc" {
		t.Fatalf("got %+v, %v, want the name and no ID", record, err)
	}
}

func TestDecodeSkipsAListItemOfAnotherType(t *testing.T) {
	ids, err := decode[[]int64]([]byte(`[1, "two", 3, 4.5]`))

	if err != nil || !reflect.DeepEqual(ids, []int64{1, 3}) {
		t.Fatalf("got %v, %v", ids, err)
	}
}

type exampleCompany struct {
	ID         *int64                    `json:"id"`
	Name       *string                   `json:"company_name"`
	Locations  []exampleLocation         `json:"locations"`
	Parent     *exampleCompany           `json:"parent"`
	Counts     map[string]int            `json:"counts"`
	Founded    *int                      `json:"founded"`
	Extra      map[string]any            `json:"extra"`
	Ignored    *string                   `json:"-"`
	Websites   []string                  `json:"websites"`
	Categories map[string]*exampleRecord `json:"categories"`
}

type exampleLocation struct {
	Country *string `json:"country"`
	Primary *bool   `json:"is_primary"`
}

func TestDecodeLeavesOutEachValueOfAnotherTypeAtAnyDepth(t *testing.T) {
	body := `{
		"id": 7, "Company_Name": "Example Inc", "founded": "1999", "Ignored": "x",
		"locations": [{"country": "US", "is_primary": "yes"}, "Remote", {"country": 1}],
		"parent": {"id": "8", "company_name": "Example Holdings"},
		"counts": {"employees": 120, "offices": "two"},
		"extra": {"anything": [1, "a"]},
		"websites": {"main": "https://example.com"},
		"categories": {"first": {"id": 1, "name": 2}, "second": "none"}
	}`

	company, err := decode[exampleCompany]([]byte(body))

	if err != nil {
		t.Fatal(err)
	}
	want := exampleCompany{
		ID:         new(int64(7)),
		Name:       new("Example Inc"),
		Locations:  []exampleLocation{{Country: new("US")}, {}},
		Parent:     &exampleCompany{Name: new("Example Holdings")},
		Counts:     map[string]int{"employees": 120},
		Extra:      map[string]any{"anything": []any{float64(1), "a"}},
		Categories: map[string]*exampleRecord{"first": {ID: new(1)}},
	}
	if !reflect.DeepEqual(company, want) {
		got, _ := json.Marshal(company)
		wanted, _ := json.Marshal(want)
		t.Fatalf("got %s, want %s", got, wanted)
	}
}

func TestDecodeOfAnObjectOfAnotherTypeIsTheZeroValue(t *testing.T) {
	company, err := decode[exampleCompany]([]byte(`[1, 2]`))

	if err != nil || !reflect.DeepEqual(company, exampleCompany{}) {
		t.Fatalf("got %+v, %v", company, err)
	}
}

func TestDecodeOfAnEmptyBodyIsTheZeroValue(t *testing.T) {
	for _, body := range []string{"", "  \n"} {
		if record, err := decode[map[string]any]([]byte(body)); err != nil || record != nil {
			t.Fatalf("decode(%q) = %v, %v", body, record, err)
		}
	}
}

func TestDecodeRefusesABodyThatIsNotJSON(t *testing.T) {
	if _, err := decode[map[string]any]([]byte("<html>")); err == nil {
		t.Fatal("decoded HTML without an error")
	}
}

func TestIntHeaderReadsWholeNumbersOnly(t *testing.T) {
	cases := map[string]*int{"990": new(990), " 7 ": new(7), "+5": new(5), "-1": new(-1), "1.5": nil,
		"unknown": nil, "": nil, "99999999999999999999": nil}
	for value, want := range cases {
		got := intHeader(http.Header{"X-Credits-Remaining": {value}}, "x-credits-remaining")

		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Fatalf("intHeader(%q) = %v, want %v", value, got, want)
		}
	}
	if got := intHeader(http.Header{}, "x-credits-remaining"); got != nil {
		t.Fatalf("a missing header gave %v", *got)
	}
}

func TestCursorHeaderMarksTheLastPageWithNil(t *testing.T) {
	cases := map[string]*string{"cursor-1": new("cursor-1"), " cursor-2 ": new("cursor-2"), "None": nil, "": nil,
		"  ": nil}
	for value, want := range cases {
		got := cursorHeader(http.Header{"X-Next-Page-After": {value}}, "x-next-page-after")

		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Fatalf("cursorHeader(%q) = %v, want %v", value, got, want)
		}
	}
	if got := cursorHeader(http.Header{}, "x-next-page-after"); got != nil {
		t.Fatalf("a missing header gave %q", *got)
	}
}

func TestTextHeaderKeepsAnEmptyValue(t *testing.T) {
	if got := textHeader(http.Header{"X-Snapshot-Token": {""}}, "x-snapshot-token"); got == nil || *got != "" {
		t.Fatalf("got %v, want an empty token", got)
	}
	if got := textHeader(http.Header{}, "x-snapshot-token"); got != nil {
		t.Fatalf("a missing header gave %q", *got)
	}
}

func TestServerMessage(t *testing.T) {
	cases := []struct {
		body, reason string
		want         string
	}{
		{`{"detail": "First", "message": "Second"}`, "Bad Request", "First"},
		{`{"message": "First", "Error": "Second", "error": "Third"}`, "Bad Request", "First"},
		{`{"Error": "First", "error": "Second"}`, "Bad Request", "First"},
		{`{"error": "First"}`, "Bad Request", "First"},
		{`{"detail": "", "message": "Second"}`, "Bad Request", "Second"},
		{`{"detail": null, "message": "Second"}`, "Bad Request", "Second"},
		{`{"detail": 0, "message": "Second"}`, "Bad Request", "Second"},
		{`{"detail": [], "message": "Second"}`, "Bad Request", "Second"},
		{`{"detail": [{"loc": ["query", "after"], "msg": "bad"}]}`, "Bad Request", `[{"loc":["query","after"],"msg":"bad"}]`},
		{`{"detail": true}`, "Bad Request", "true"},
		{`{"code": 17}`, "Bad Request", "Bad Request"},
		{`"  Plain text in JSON  "`, "Bad Request", "Plain text in JSON"},
		{"  Bad gateway\n", "Bad Gateway", "Bad gateway"},
		{"   ", "Bad Gateway", "Bad Gateway"},
		{"", "Bad Gateway", "Bad Gateway"},
		{"[1, 2]", "Bad Request", "Bad Request"},
		{"null", "Bad Request", "Bad Request"},
		{"", "", "HTTP 599"},
		{"\xff broken", "Bad Gateway", "� broken"},
	}
	for _, test := range cases {
		if got := serverMessage([]byte(test.body), test.reason, 599); got != test.want {
			t.Fatalf("serverMessage(%q) = %q, want %q", test.body, got, test.want)
		}
	}
}

func TestReasonPhraseComesFromTheStatusLine(t *testing.T) {
	cases := map[string]string{"503 Slow Down": "Slow Down", "503": "Service Unavailable", "": "Service Unavailable"}
	for status, want := range cases {
		if got := reasonPhrase(status, 503); got != want {
			t.Fatalf("reasonPhrase(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestRetryAfterReadsSecondsAndDates(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	cases := map[string]*time.Duration{
		"2":                              new(2 * time.Second),
		" 1.5 ":                          new(1500 * time.Millisecond),
		"0":                              new(time.Duration(0)),
		"-3":                             new(time.Duration(0)),
		"1e300":                          new(time.Duration(math.MaxInt64)),
		"Mon, 30 Nov 2026 12:00:30 GMT":  new(30 * time.Second),
		"Wed, 21 Oct 2015 07:28:00 GMT":  new(time.Duration(0)),
		"Monday, 30-Nov-26 12:01:00 GMT": new(time.Minute),
		"Mon Nov 30 12:00:10 2026":       new(10 * time.Second),
		"soon":                           nil,
		"inf":                            nil,
		"1e999":                          nil,
		"0x10":                           nil,
		"":                               nil,
	}
	for value, want := range cases {
		got := retryAfter(http.Header{"Retry-After": {value}}, now)

		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Fatalf("retryAfter(%q) = %v, want %v", value, got, want)
		}
	}
	if got := retryAfter(http.Header{}, now); got != nil {
		t.Fatalf("a missing header gave %v", *got)
	}
}

func TestBackoffDoublesUpToAMinute(t *testing.T) {
	want := []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second,
		16 * time.Second, 32 * time.Second, time.Minute, time.Minute}
	for index, delay := range want {
		if got := backoffDelay(index + 1); got != delay {
			t.Fatalf("backoffDelay(%d) = %v, want %v", index+1, got, delay)
		}
	}
	if got := backoffDelay(1000); got != time.Minute {
		t.Fatalf("backoffDelay(1000) = %v", got)
	}
}

func withJitter(t *testing.T, random func() float64) {
	t.Helper()
	before := jitter
	jitter = random
	t.Cleanup(func() { jitter = before })
}

func TestBackoffCanBeAsShortAsHalfTheDelay(t *testing.T) {
	withJitter(t, func() float64 { return 0 })
	for attempts, lowest := range map[int]time.Duration{1: 250 * time.Millisecond, 2: 500 * time.Millisecond,
		12: 30 * time.Second} {
		if got := backoffDelay(attempts); got != lowest {
			t.Errorf("backoffDelay(%d) = %v, want %v", attempts, got, lowest)
		}
	}
}

func TestBackoffWaitsAreRandomFromHalfToAllOfTheDelay(t *testing.T) {
	withJitter(t, rand.Float64)
	seen := map[time.Duration]bool{}
	for range 200 {
		wait := backoffDelay(2)
		if wait < 500*time.Millisecond || wait > time.Second {
			t.Fatalf("backoffDelay(2) = %v, want 500ms to 1s", wait)
		}
		seen[wait] = true
	}
	if len(seen) < 2 {
		t.Fatalf("200 waits were all %v", seen)
	}
}

func TestARetryAfterIsWaitedExactly(t *testing.T) {
	withJitter(t, func() float64 { return 0 })
	delay, retry := retryDelay(http.StatusTooManyRequests, http.Header{"Retry-After": {"2"}}, 1, time.Now())
	if !retry || delay != 2*time.Second {
		t.Fatalf("retryDelay = %v, %v; want 2s, true", delay, retry)
	}
}

func TestRetryDelayOnlyFor429And503WithinAMinute(t *testing.T) {
	now := time.Now()
	cases := []struct {
		code       int
		retryAfter string
		delay      time.Duration
		retry      bool
	}{
		{429, "", time.Second, true},
		{503, "", time.Second, true},
		{429, "60", time.Minute, true},
		{503, "61", 61 * time.Second, false},
		{500, "", 0, false},
		{502, "1", 0, false},
		{404, "", 0, false},
	}
	for _, test := range cases {
		header := http.Header{}
		if test.retryAfter != "" {
			header.Set("Retry-After", test.retryAfter)
		}

		delay, retry := retryDelay(test.code, header, 2, now)

		if retry != test.retry || (retry && delay != test.delay) {
			t.Fatalf("retryDelay(%d, %q) = %v, %v", test.code, test.retryAfter, delay, retry)
		}
	}
}

func TestIsConnectFailure(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	cases := map[error]bool{
		refused: true,
		&url.Error{Op: "Get", URL: "https://api.example.com", Err: refused}:    true,
		&net.OpError{Op: "proxyconnect", Net: "tcp", Err: refused}:             true,
		&net.OpError{Op: "read", Net: "tcp", Err: errors.New("reset")}:         false,
		&url.Error{Op: "Get", URL: "https://api.example.com", Err: errNetwork}: false,
	}
	for err, want := range cases {
		if got := isConnectFailure(err); got != want {
			t.Fatalf("isConnectFailure(%v) = %v", err, got)
		}
	}
}

func TestCheckedBaseURLDropsTrailingSlashes(t *testing.T) {
	if got, err := checkedBaseURL("http://localhost:8080//"); err != nil || got != "http://localhost:8080" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestGoVersionIsTheRelease(t *testing.T) {
	cases := map[string]string{"go1.26.11": "1.26", "go1.27rc1": "1.27", "devel go1.28-abc123": "1.28", "custom": "unknown"}
	for version, want := range cases {
		if got := goVersion(version); got != want {
			t.Fatalf("goVersion(%q) = %q, want %q", version, got, want)
		}
	}
}

func TestHideAPIKey(t *testing.T) {
	if got := hideAPIKey("key test-key and test-key", "test-key"); got != "key [API key] and [API key]" {
		t.Fatalf("got %q", got)
	}
	if got := hideAPIKey("unchanged", ""); got != "unchanged" {
		t.Fatalf("got %q", got)
	}
}

func TestRequestHeaderIdentifiesTheSDK(t *testing.T) {
	header := requestHeader("test-key")

	if header.Get("apikey") != "test-key" || header.Get("x-request-source") != "sdk_go" ||
		!strings.HasPrefix(header.Get("User-Agent"), "coresignal-sdk-go/"+Version+" go/") {
		t.Fatalf("got %v", header)
	}
}

func TestCompactJSONKeepsWhatItCannotCompact(t *testing.T) {
	if got := compactJSON(json.RawMessage("{broken")); got != "{broken" {
		t.Fatalf("got %q", got)
	}
}

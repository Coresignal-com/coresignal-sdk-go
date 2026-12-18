package coresignal

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const (
	loggedCollectPath = "/cdapi/v2/company_multi_source/collect/1"
	loggedRequestID   = "0e8f3a52-3b8f-4d2c-9a51-6f0c2d7e4b19"
)

type loggedRecord struct {
	message string
	level   slog.Level
	attrs   map[string]slog.Value
}

type recordingHandler struct {
	mu      *sync.Mutex
	records *[]loggedRecord
	level   slog.Level
}

func newRecordingHandler(level slog.Level) recordingHandler {
	return recordingHandler{mu: &sync.Mutex{}, records: &[]loggedRecord{}, level: level}
}

func (h recordingHandler) Enabled(_ context.Context, level slog.Level) bool { return level >= h.level }

func (h recordingHandler) Handle(_ context.Context, record slog.Record) error {
	logged := loggedRecord{message: record.Message, level: record.Level, attrs: map[string]slog.Value{}}
	record.Attrs(func(attr slog.Attr) bool {
		logged.attrs[attr.Key] = attr.Value
		return true
	})
	h.mu.Lock()
	defer h.mu.Unlock()
	*h.records = append(*h.records, logged)
	return nil
}

func (h recordingHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h recordingHandler) WithGroup(string) slog.Handler { return h }

func (h recordingHandler) logged() []loggedRecord {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]loggedRecord(nil), *h.records...)
}

func TestALoggerGetsOneDebugRecordForEachAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler := newRecordingHandler(slog.LevelDebug)
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusServiceUnavailable, nil, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		}, WithLogger(slog.New(handler)))

		if _, err := collectOne(client); err != nil {
			t.Fatal(err)
		}

		records := handler.logged()
		want := []string{
			"GET " + loggedCollectPath + ": 503 in 0s, attempt 1, retrying in 500ms",
			"GET " + loggedCollectPath + ": 200 in 0s, attempt 2",
		}
		if len(records) != len(want) {
			t.Fatalf("got %d records, want %d", len(records), len(want))
		}
		for index, record := range records {
			if record.message != want[index] || record.level != slog.LevelDebug {
				t.Fatalf("record %d is %v %q, want DEBUG %q", index+1, record.level, record.message, want[index])
			}
		}
		first, second := records[0].attrs, records[1].attrs
		if first["method"].String() != "GET" || first["path"].String() != loggedCollectPath ||
			first["attempt"].Int64() != 1 || first["status_code"].Int64() != 503 ||
			first["retry_in"].Duration() != 500*time.Millisecond || first["duration"].Duration() != 0 {
			t.Fatalf("got the first record's attributes %v", first)
		}
		if _, found := second["retry_in"]; found || second["attempt"].Int64() != 2 || second["status_code"].Int64() != 200 {
			t.Fatalf("got the second record's attributes %v", second)
		}
	})
}

func TestEachAttemptLogsTheCorrelationIDOfItsOwnAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler := newRecordingHandler(slog.LevelDebug)
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusServiceUnavailable, http.Header{"X-Correlation-Id": {"correlation-1"}}, ""),
			status(http.StatusServiceUnavailable, nil, ""),
			status(http.StatusOK, http.Header{"X-Correlation-Id": {"correlation-3"}}, `{"id": 1}`),
		}, WithLogger(slog.New(handler)))

		if _, err := collectOne(client); err != nil {
			t.Fatal(err)
		}

		records := handler.logged()
		want := []string{
			"GET " + loggedCollectPath + ": 503 in 0s, attempt 1, correlation ID correlation-1, retrying in 500ms",
			"GET " + loggedCollectPath + ": 503 in 0s, attempt 2, retrying in 1s",
			"GET " + loggedCollectPath + ": 200 in 0s, attempt 3, correlation ID correlation-3",
		}
		wantIDs := []string{"correlation-1", "", "correlation-3"}
		if len(records) != len(want) {
			t.Fatalf("got %d records, want %d", len(records), len(want))
		}
		for index, record := range records {
			value, found := record.attrs["correlation_id"]
			if record.message != want[index] || found != (wantIDs[index] != "") ||
				(found && value.String() != wantIDs[index]) {
				t.Fatalf("record %d is %q with the correlation_id %v (present: %v), want %q with %q", index+1,
					record.message, value, found, want[index], wantIDs[index])
			}
		}
	})
}

func TestAFailureWithoutAResponseIsLoggedWithItsText(t *testing.T) {
	handler := newRecordingHandler(slog.LevelDebug)
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		failure(errors.New("connection reset by peer")),
	}, WithLogger(slog.New(handler)))

	_, err := collectOne(client)

	transportError, ok := errors.AsType[*TransportError](err)
	if !ok {
		t.Fatalf("got %v, want a *TransportError", err)
	}
	records := handler.logged()
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	attrs := records[0].attrs
	if _, found := attrs["status_code"]; found {
		t.Fatalf("got a status_code for a failure: %v", attrs)
	}
	if _, found := attrs["retry_in"]; found {
		t.Fatalf("got a retry_in for a failure that is not retried: %v", attrs)
	}
	if _, found := attrs["correlation_id"]; found {
		t.Fatalf("got a correlation_id for a failure without a response: %v", attrs)
	}
	if text := attrs["error"].String(); text == "" || text != transportError.Message {
		t.Fatalf("got the error %q, want %q", text, transportError.Message)
	}
}

func TestTheTextOfAFailureLeavesOutTheQueryString(t *testing.T) {
	handler := newRecordingHandler(slog.LevelDebug)
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		failure(errors.New("connection reset by peer")),
	}, WithLogger(slog.New(handler)))
	perPage := 5

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(), map[string]any{"match_all": map[string]any{}},
		&SearchESDSLParams{ItemsPerPage: &perPage})

	if !strings.Contains(err.Error(), "items_per_page=5") {
		t.Fatalf("the test expects the URL in the error, got %v", err)
	}
	records := handler.logged()
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	text := records[0].attrs["error"].String()
	if !strings.Contains(text, "connection reset by peer") || strings.Contains(text, "items_per_page") ||
		strings.Contains(records[0].message, "items_per_page") {
		t.Fatalf("got the record %q with the error %q", records[0].message, text)
	}
}

func TestADownloadWhoseWriterFailsIsLoggedWithItsStatus(t *testing.T) {
	handler := newRecordingHandler(slog.LevelDebug)
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, "gzip bytes"),
	}, WithLogger(slog.New(handler)))
	full := errors.New("no space left on device")

	err := client.DataRequests.Download(context.Background(), loggedRequestID, "part-1.json.gz", failingWriter{full})

	if !errors.Is(err, full) {
		t.Fatalf("got %v, want the writer's error", err)
	}
	records := handler.logged()
	if len(records) != 1 || records[0].attrs["status_code"].Int64() != 200 {
		t.Fatalf("got %v", records)
	}
	if _, found := records[0].attrs["error"]; found {
		t.Fatalf("got an error attribute for an answered request: %v", records[0].attrs)
	}
}

func TestALoggerTurnedOnDuringARequestLogsTheWholePath(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		level := new(slog.LevelVar)
		level.Set(slog.LevelInfo)
		handler := newRecordingHandler(slog.LevelDebug)
		turnOn := func(request *http.Request) (*http.Response, error) {
			level.Set(slog.LevelDebug)
			return fakeResponse(request, http.StatusServiceUnavailable, nil, ""), nil
		}
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			turnOn,
			status(http.StatusOK, nil, `{"id": 1}`),
		}, WithLogger(slog.New(levelHandler{handler, level})))

		if _, err := collectOne(client); err != nil {
			t.Fatal(err)
		}

		records := handler.logged()
		if len(records) != 2 || records[1].attrs["path"].String() != loggedCollectPath {
			t.Fatalf("got %v", records)
		}
	})
}

type levelHandler struct {
	recordingHandler
	level *slog.LevelVar
}

func (h levelHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func TestALoggerAboveDebugGetsNothing(t *testing.T) {
	handler := newRecordingHandler(slog.LevelInfo)
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, `{"id": 1}`),
	}, WithLogger(slog.New(handler)))

	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}

	if records := handler.logged(); len(records) != 0 {
		t.Fatalf("got %v", records)
	}
}

func TestANilLoggerLogsNothing(t *testing.T) {
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, `{"id": 1}`),
	}, WithLogger(nil))

	if _, err := collectOne(client); err != nil {
		t.Fatal(err)
	}
}

func TestADownloadIsLoggedLikeAnyRequest(t *testing.T) {
	handler := newRecordingHandler(slog.LevelDebug)
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, "gzip bytes"),
	}, WithLogger(slog.New(handler)))

	if err := client.DataRequests.Download(context.Background(), loggedRequestID, "part-1.json.gz", io.Discard); err != nil {
		t.Fatal(err)
	}

	records := handler.logged()
	path := "/cdapi/v2/data_requests/" + loggedRequestID + "/files/part-1.json.gz"
	if len(records) != 1 || records[0].attrs["path"].String() != path || records[0].attrs["status_code"].Int64() != 200 {
		t.Fatalf("got %v", records)
	}
}

func TestTheAPIKeyTheQueryAndTheBodiesAreNeverLogged(t *testing.T) {
	var written bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&written, &slog.HandlerOptions{Level: slog.LevelDebug}))
	client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		status(http.StatusOK, nil, `["Response body marker"]`),
	}, WithLogger(logger))
	perPage := 5

	_, err := client.CompanyMultiSource.SearchESDSL(context.Background(),
		map[string]any{"match": map[string]any{"company_name": "Request body marker"}},
		&SearchESDSLParams{ItemsPerPage: &perPage})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(written.String(), "/cdapi/v2/company_multi_source/search/es_dsl") {
		t.Fatalf("got no record of the search: %q", written.String())
	}
	for _, secret := range []string{testKey, "items_per_page", "Request body marker", "Response body marker"} {
		if strings.Contains(written.String(), secret) {
			t.Fatalf("the log holds %q: %q", secret, written.String())
		}
	}
}

func TestACollectByProfileLogsProfileInItsPlace(t *testing.T) {
	for _, profile := range []string{"example-inc", "https://www.professional-network.com/company/example-inc"} {
		handler := newRecordingHandler(slog.LevelDebug)
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusOK, nil, `{"id": 1}`),
		}, WithLogger(slog.New(handler)))

		if _, err := client.CompanyMultiSource.Collect(context.Background(), profile, nil); err != nil {
			t.Fatal(err)
		}

		records := handler.logged()
		if len(records) != 1 || records[0].attrs["path"].String() != "/cdapi/v2/company_multi_source/collect/<profile>" ||
			strings.Contains(records[0].message, "example-inc") {
			t.Fatalf("got %v for %q", records, profile)
		}
	}
}

func TestTheMessageRoundsTheDurationToMilliseconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		handler := newRecordingHandler(slog.LevelDebug)
		slow := func(request *http.Request) (*http.Response, error) {
			time.Sleep(84316291 * time.Nanosecond)
			return fakeResponse(request, http.StatusOK, nil, `{"id": 1}`), nil
		}
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){slow}, WithLogger(slog.New(handler)))

		if _, err := collectOne(client); err != nil {
			t.Fatal(err)
		}

		records := handler.logged()
		if len(records) != 1 || records[0].message != "GET "+loggedCollectPath+": 200 in 84ms, attempt 1" ||
			records[0].attrs["duration"].Duration() != 84316291*time.Nanosecond {
			t.Fatalf("got %v", records)
		}
	})
}

func TestTheMessageRoundsTheWaitToTheMillisecondAndTheAttributeKeepsIt(t *testing.T) {
	withJitter(t, func() float64 { return 0.487388 })
	synctest.Test(t, func(t *testing.T) {
		handler := newRecordingHandler(slog.LevelDebug)
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusServiceUnavailable, nil, ""),
			status(http.StatusOK, nil, `{"id": 1}`),
		}, WithLogger(slog.New(handler)))

		if _, err := collectOne(client); err != nil {
			t.Fatal(err)
		}

		first := handler.logged()[0]
		want := "GET " + loggedCollectPath + ": 503 in 0s, attempt 1, retrying in 372ms"
		if first.message != want {
			t.Fatalf("got %q, want %q", first.message, want)
		}
		if got := first.attrs["retry_in"].Duration().Round(time.Microsecond); got != 371847*time.Microsecond {
			t.Fatalf("got retry_in %v, want 371.847ms", got)
		}
	})
}

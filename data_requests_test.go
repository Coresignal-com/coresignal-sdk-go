package coresignal

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"
)

const exampleRequestID = "3f2b8c1e-5a4d-4e6f-9b7a-1c2d3e4f5a6b"

func TestFilesGetsTheFileNamesOfARequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil,
		`{"data_request_files": ["part-1.json.gz", "part-2.json.gz"]}`)

	response, err := client.DataRequests.Files(context.Background(), " {3F2B8C1E-5A4D-4E6F-9B7A-1C2D3E4F5A6B} ")

	if err != nil || !slices.Equal(response.Data.DataRequestFiles, []string{"part-1.json.gz", "part-2.json.gz"}) {
		t.Fatalf("got %+v, %v", response, err)
	}
	if uris := requestURIs(*requests); !slices.Equal(uris, []string{"/cdapi/v2/data_requests/" + exampleRequestID +
		"/files"}) {
		t.Fatalf("sent %v", uris)
	}
}

func TestFilesWhileTheDataIsPreparedIsA202WithoutFiles(t *testing.T) {
	client, _ := recordingClient(t, http.StatusAccepted, nil, `{"message": "The data is being prepared"}`)

	response, err := client.DataRequests.Files(context.Background(), exampleRequestID)

	if err != nil || response.StatusCode != http.StatusAccepted || len(response.Data.DataRequestFiles) != 0 {
		t.Fatalf("got %+v, %v", response, err)
	}
}

func TestDataRequestsRefuseARequestIDThatIsNotOneBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)
	ctx := context.Background()

	for _, requestID := range []string{"", "request-1", exampleRequestID[:35], exampleRequestID[:35] + "g"} {
		_, files := client.DataRequests.Files(ctx, requestID)
		_, waited := client.DataRequests.WaitForFiles(ctx, requestID, &WaitForFilesParams{MaxWait: new(time.Millisecond)})
		downloaded := client.DataRequests.Download(ctx, requestID, "part-1.json.gz", &bytes.Buffer{})

		for _, err := range []error{files, waited, downloaded} {
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("%q gave %v", requestID, err)
			}
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestWaitForFilesChecksEveryPollIntervalUntilTheFilesAreReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusAccepted, nil, `{}`),
			status(http.StatusAccepted, nil, `{}`),
			status(http.StatusOK, nil, `{"data_request_files": ["part-1.json.gz"]}`),
		})
		start := time.Now()

		files, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID,
			&WaitForFilesParams{PollInterval: new(3 * time.Second)})

		if err != nil || !slices.Equal(files, []string{"part-1.json.gz"}) || len(transport.requests) != 3 ||
			time.Since(start) != 6*time.Second {
			t.Fatalf("got %v, %v after %d requests and %v", files, err, len(transport.requests), time.Since(start))
		}
	})
}

func TestWaitForFilesGivesErrFilesNotReadyAfterMaxWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		preparing := status(http.StatusAccepted, nil, `{}`)
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			preparing, preparing, preparing, preparing,
		})
		start := time.Now()

		_, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID,
			&WaitForFilesParams{MaxWait: new(25 * time.Second)})

		if !errors.Is(err, ErrFilesNotReady) || !errors.Is(err, context.DeadlineExceeded) ||
			!strings.Contains(err.Error(), exampleRequestID) || len(transport.requests) != 4 ||
			time.Since(start) != 25*time.Second {
			t.Fatalf("got %v after %d requests and %v", err, len(transport.requests), time.Since(start))
		}
	})
}

func TestWaitForFilesStopsWithTheContextErrorWhileItWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusAccepted, nil, `{}`),
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		time.AfterFunc(5*time.Second, cancel)

		_, err := client.DataRequests.WaitForFiles(ctx, exampleRequestID, nil)

		if !errors.Is(err, context.Canceled) || errors.Is(err, ErrFilesNotReady) || len(transport.requests) != 1 {
			t.Fatalf("got %v after %d requests", err, len(transport.requests))
		}
	})
}

func TestWaitForFilesCallsOnProgressAfterEachCheckThatFindsNoFiles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusAccepted, nil, `{}`),
			status(http.StatusAccepted, nil, `{}`),
			status(http.StatusOK, nil, `{"data_request_files": ["part-1.json.gz"]}`),
		})
		var heard []WaitProgress

		files, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID, &WaitForFilesParams{
			OnProgress: func(progress WaitProgress) error {
				heard = append(heard, progress)
				return nil
			},
		})

		want := []WaitProgress{
			{RequestID: exampleRequestID, Polls: 1, Waited: 0},
			{RequestID: exampleRequestID, Polls: 2, Waited: 10 * time.Second},
		}
		if err != nil || !slices.Equal(files, []string{"part-1.json.gz"}) || !slices.Equal(heard, want) {
			t.Fatalf("got %v, %v, heard %+v", files, err, heard)
		}
	})
}

func TestWaitForFilesDoesNotCallOnProgressWhenTheFilesAreReadyAtOnce(t *testing.T) {
	client, _ := recordingClient(t, http.StatusOK, nil, `{"data_request_files": ["part-1.json.gz"]}`)
	calls := 0

	_, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID, &WaitForFilesParams{
		OnProgress: func(WaitProgress) error {
			calls++
			return nil
		},
	})

	if err != nil || calls != 0 {
		t.Fatalf("got %v after %d calls", err, calls)
	}
}

func TestWaitForFilesCallsOnProgressAfterTheLastCheckBeforeErrFilesNotReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		preparing := status(http.StatusAccepted, nil, `{}`)
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){preparing, preparing, preparing})
		var heard []WaitProgress

		_, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID, &WaitForFilesParams{
			MaxWait: new(15 * time.Second),
			OnProgress: func(progress WaitProgress) error {
				heard = append(heard, progress)
				return nil
			},
		})

		want := []WaitProgress{
			{RequestID: exampleRequestID, Polls: 1, Waited: 0},
			{RequestID: exampleRequestID, Polls: 2, Waited: 10 * time.Second},
			{RequestID: exampleRequestID, Polls: 3, Waited: 15 * time.Second},
		}
		if !errors.Is(err, ErrFilesNotReady) || !slices.Equal(heard, want) {
			t.Fatalf("got %v, heard %+v", err, heard)
		}
	})
}

func TestWaitForFilesEndsWithTheErrorOnProgressReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusAccepted, nil, `{}`),
		})
		stop := errors.New("stop waiting")
		start := time.Now()

		_, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID, &WaitForFilesParams{
			OnProgress: func(WaitProgress) error { return stop },
		})

		if err != stop || len(transport.requests) != 1 || time.Since(start) != 0 {
			t.Fatalf("got %v after %d requests and %v", err, len(transport.requests), time.Since(start))
		}
	})
}

func TestWaitForFilesEndsWithTheContextErrorWhenCtxIsDoneWhileOnProgressRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			status(http.StatusAccepted, nil, `{}`),
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		_, err := client.DataRequests.WaitForFiles(ctx, exampleRequestID, &WaitForFilesParams{
			MaxWait: new(time.Second),
			OnProgress: func(WaitProgress) error {
				cancel()
				time.Sleep(2 * time.Second)
				return nil
			},
		})

		if !errors.Is(err, context.Canceled) || errors.Is(err, ErrFilesNotReady) {
			t.Fatalf("got %v, want the context's error", err)
		}
	})
}

func TestWaitForFilesReturnsAnErrorFromFilesAtOnce(t *testing.T) {
	client, requests := recordingClient(t, http.StatusPaymentRequired, nil, `{"detail": "Insufficient credits"}`)

	_, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID, nil)

	if payment, found := errors.AsType[*PaymentRequiredError](err); !found || payment.Message != "Insufficient credits" ||
		len(*requests) != 1 {
		t.Fatalf("got %v after %d requests", err, len(*requests))
	}
}

func TestWaitForFilesRefusesAPollIntervalOrMaxWaitThatIsNotPositive(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)

	for _, length := range []time.Duration{0, -time.Second} {
		for _, params := range []*WaitForFilesParams{{PollInterval: &length, MaxWait: new(time.Millisecond)},
			{MaxWait: &length}} {
			if _, err := client.DataRequests.WaitForFiles(context.Background(), exampleRequestID, params); !errors.Is(err,
				ErrInvalidArgument) {
				t.Fatalf("%+v gave %v", params, err)
			}
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestDownloadWritesTheFileAsTheAPISendsIt(t *testing.T) {
	content := "\x1f\x8b\x08\x00 gzip-compressed JSON"
	client, requests := recordingClient(t, http.StatusOK, http.Header{"Content-Type": {"application/gzip"}}, content)
	var file bytes.Buffer

	err := client.DataRequests.Download(context.Background(), exampleRequestID, " exports/part #1.json.gz ", &file)

	if err != nil || file.String() != content {
		t.Fatalf("got %q, %v", file.String(), err)
	}
	want := "/cdapi/v2/data_requests/" + exampleRequestID + "/files/exports/part%20%231.json.gz"
	if uris := requestURIs(*requests); !slices.Equal(uris, []string{want}) {
		t.Fatalf("sent %v", uris)
	}
}

func TestDownloadOfAMissingFileIsANotFoundErrorAndWritesNothing(t *testing.T) {
	client, _ := recordingClient(t, http.StatusNotFound, nil, `{"detail": "File not found"}`)
	var file bytes.Buffer

	err := client.DataRequests.Download(context.Background(), exampleRequestID, "part-9.json.gz", &file)

	if notFound, found := errors.AsType[*NotFoundError](err); !found || notFound.Message != "File not found" ||
		file.Len() != 0 {
		t.Fatalf("got %v and wrote %q", err, file.String())
	}
}

func TestDownloadRefusesAFileNameOrDestinationItCannotUseBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusOK, nil, `{}`)
	ctx := context.Background()
	var noDestination io.Writer

	for _, fileName := range []string{"", " ", "exports//part-1.json.gz", "../part-1.json.gz", "exports/.", "/part"} {
		if err := client.DataRequests.Download(ctx, exampleRequestID, fileName, &bytes.Buffer{}); !errors.Is(err,
			ErrInvalidArgument) {
			t.Fatalf("%q gave %v", fileName, err)
		}
	}
	var notOpened *os.File
	var noBuffer *bytes.Buffer
	for _, destination := range []io.Writer{noDestination, notOpened, noBuffer} {
		if err := client.DataRequests.Download(ctx, exampleRequestID, "part-1.json.gz", destination); !errors.Is(err,
			ErrInvalidArgument) {
			t.Fatalf("the nil destination %#v gave %v", destination, err)
		}
	}
	if len(*requests) != 0 {
		t.Fatalf("sent %d requests", len(*requests))
	}
}

func TestADownloadThatFailsPartWayLeavesWhatArrivedAndIsNotSentAgain(t *testing.T) {
	client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
		func(request *http.Request) (*http.Response, error) {
			response := fakeResponse(request, http.StatusOK, nil, "")
			response.Body = io.NopCloser(io.MultiReader(strings.NewReader("first half"),
				iotest.ErrReader(io.ErrUnexpectedEOF)))
			return response, nil
		},
		status(http.StatusOK, nil, "the whole file"),
	})
	var file bytes.Buffer

	err := client.DataRequests.Download(context.Background(), exampleRequestID, "part-1.json.gz", &file)

	if _, found := errors.AsType[*TransportError](err); !found || !errors.Is(err, io.ErrUnexpectedEOF) ||
		file.String() != "first half" || len(transport.requests) != 1 {
		t.Fatalf("got %v and %q after %d requests", err, file.String(), len(transport.requests))
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestADownloadWhoseDestinationFailsGivesTheDestinationsError(t *testing.T) {
	client, _ := recordingClient(t, http.StatusOK, nil, "the whole file")
	full := errors.New("the disk is full")

	err := client.DataRequests.Download(context.Background(), exampleRequestID, "part-1.json.gz", failingWriter{full})

	if !errors.Is(err, full) || isAs[*TransportError](err) {
		t.Fatalf("got %#v", err)
	}
}

type stalledBody struct {
	ctx  context.Context
	sent bool
}

func (b *stalledBody) Read(buffer []byte) (int, error) {
	if !b.sent {
		b.sent = true
		return copy(buffer, "first half"), nil
	}
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}

func TestADownloadWaitsForEachPartOfTheFileForTheTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _ := scriptedClient(t, []func(*http.Request) (*http.Response, error){
			func(request *http.Request) (*http.Response, error) {
				response := fakeResponse(request, http.StatusOK, nil, "")
				response.Body = io.NopCloser(&stalledBody{ctx: request.Context()})
				return response, nil
			},
		})
		var file bytes.Buffer
		start := time.Now()

		err := client.DataRequests.Download(context.Background(), exampleRequestID, "part-1.json.gz", &file,
			WithTimeout(5*time.Second))

		if _, found := errors.AsType[*TransportError](err); !found || !errors.Is(err, context.DeadlineExceeded) ||
			file.String() != "first half" || time.Since(start) != 5*time.Second {
			t.Fatalf("got %v and %q after %v", err, file.String(), time.Since(start))
		}
	})
}

func TestADataRequestsGroupWithoutAClientRefusesEveryCall(t *testing.T) {
	var requests DataRequests
	var zero Client
	ctx := context.Background()

	for _, group := range []*DataRequests{&requests, zero.DataRequests} {
		_, files := group.Files(ctx, exampleRequestID)
		_, waited := group.WaitForFiles(ctx, exampleRequestID, nil)
		downloaded := group.Download(ctx, exampleRequestID, "part-1.json.gz", &bytes.Buffer{})

		for _, err := range []error{files, waited, downloaded} {
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("got %v", err)
			}
		}
	}
}

func TestBulkCollectIDsSendsTheIDsAndTheWebhook(t *testing.T) {
	client, requests := recordingClient(t, http.StatusCreated, nil, `{"request_id": "`+exampleRequestID+`"}`)

	response, err := client.CompanyMultiSource.BulkCollectIDs(context.Background(), []int64{12345, 12346},
		&BulkCollectIDsParams{WebhookURL: new("https://example.com/hook")})

	if err != nil || response.StatusCode != http.StatusCreated || deref(response.Data.RequestID) != exampleRequestID {
		t.Fatalf("got %+v, %v", response, err)
	}
	sent := (*requests)[0]
	if sent.method != http.MethodPost || sent.requestURI != "/cdapi/v2/data_requests/company_multi_source/ids" ||
		!sameJSON(t, sent.body, `{"ids": [12345, 12346], "webhook_url": "https://example.com/hook"}`) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestBulkCollectIDsWithoutIDsSendsAnEmptyList(t *testing.T) {
	client, requests := recordingClient(t, http.StatusUnprocessableEntity, nil, `{"detail": "No IDs"}`)

	_, err := client.JobMultiSource.BulkCollectIDs(context.Background(), nil, nil)

	if !isAs[*RequestValidationError](err) || string((*requests)[0].body) != `{"ids":[]}` {
		t.Fatalf("got %v after sending %s", err, (*requests)[0].body)
	}
}

func TestBulkCollectIDsRefusesAnIDBelowOneBeforeAnyRequest(t *testing.T) {
	client, requests := recordingClient(t, http.StatusCreated, nil, `{}`)

	_, employees := client.EmployeeMultiSource.BulkCollectIDs(context.Background(), []int64{1, 0}, nil)
	_, jobs := client.JobMultiSource.BulkCollectIDs(context.Background(), []int64{-5}, nil)

	if !errors.Is(employees, ErrInvalidArgument) || !errors.Is(jobs, ErrInvalidArgument) || len(*requests) != 0 {
		t.Fatalf("got %v and %v after %d requests", employees, jobs, len(*requests))
	}
}

func TestBulkCollectESDSLSendsTheQueryTheLimitAndTheWebhook(t *testing.T) {
	client, requests := recordingClient(t, http.StatusCreated, nil, `{"request_id": "`+exampleRequestID+`"}`)
	query := map[string]any{"match": map[string]any{"headline": "Data Engineer"}}

	response, err := client.EmployeeMultiSource.BulkCollectESDSL(context.Background(), query,
		&BulkCollectESDSLParams{Limit: new(100), WebhookURL: new("https://example.com/hook")})

	if err != nil || deref(response.Data.RequestID) != exampleRequestID {
		t.Fatalf("got %+v, %v", response, err)
	}
	sent := (*requests)[0]
	want := `{"es_dsl_query": {"query": {"match": {"headline": "Data Engineer"}}}, "limit": 100,
		"webhook_url": "https://example.com/hook"}`
	if sent.requestURI != "/cdapi/v2/data_requests/employee_multi_source/es_dsl" || !sameJSON(t, sent.body, want) {
		t.Fatalf("sent %+v with the body %s", sent, sent.body)
	}
}

func TestBulkCollectESDSLOfARequestInProgressIsA409AndANilQueryIsRefused(t *testing.T) {
	client, requests := recordingClient(t, http.StatusConflict, nil, `{"detail": "An identical request is in progress"}`)

	_, conflict := client.JobMultiSource.BulkCollectESDSL(context.Background(), matchAll(), nil)
	_, refused := client.CompanyMultiSource.BulkCollectESDSL(context.Background(), nil, nil)

	if apiError, found := errors.AsType[*APIError](conflict); !found || apiError.StatusCode != http.StatusConflict ||
		errorType(conflict) != "api_status" || !errors.Is(refused, ErrInvalidArgument) || len(*requests) != 1 {
		t.Fatalf("got %v and %v after %d requests", conflict, refused, len(*requests))
	}
}

func errorType(err error) string {
	switch {
	case isAs[*RequestValidationError](err), isAs[*AuthenticationError](err), isAs[*PaymentRequiredError](err),
		isAs[*NotFoundError](err), isAs[*RateLimitError](err), isAs[*ServerError](err):
		return "specific"
	case isAs[*APIError](err):
		return "api_status"
	}
	return "other"
}

func TestEveryGroupStartsBulkCollectRequestsForItsOwnDataset(t *testing.T) {
	client, requests := recordingClient(t, http.StatusCreated, nil, `{"request_id": "`+exampleRequestID+`"}`)
	ctx := context.Background()
	calls := []func() (*Response[DataRequestCreated], error){
		func() (*Response[DataRequestCreated], error) {
			return client.CompanyMultiSource.BulkCollectESDSL(ctx, matchAll(), nil)
		},
		func() (*Response[DataRequestCreated], error) {
			return client.EmployeeMultiSource.BulkCollectIDs(ctx, []int64{1}, nil)
		},
		func() (*Response[DataRequestCreated], error) {
			return client.JobMultiSource.BulkCollectESDSL(ctx, matchAll(), nil)
		},
	}

	for _, call := range calls {
		if response, err := call(); err != nil || deref(response.Data.RequestID) != exampleRequestID {
			t.Fatalf("got %+v, %v", response, err)
		}
	}

	want := []string{"/cdapi/v2/data_requests/company_multi_source/es_dsl",
		"/cdapi/v2/data_requests/employee_multi_source/ids", "/cdapi/v2/data_requests/job_multi_source/es_dsl"}
	if uris := requestURIs(*requests); !slices.Equal(uris, want) {
		t.Fatalf("sent %v", uris)
	}
}

type halfWriter struct{}

func (halfWriter) Write(content []byte) (int, error) { return len(content) / 2, nil }

func TestADownloadWhoseDestinationWritesLessThanItWasGivenIsAShortWrite(t *testing.T) {
	client, _ := recordingClient(t, http.StatusOK, nil, "the whole file")

	err := client.DataRequests.Download(context.Background(), exampleRequestID, "part-1.json.gz", halfWriter{})

	if !errors.Is(err, io.ErrShortWrite) || isAs[*TransportError](err) {
		t.Fatalf("got %#v", err)
	}
}

func TestARequestIDIsReadAsPythonReadsAUUID(t *testing.T) {
	upper := strings.ToUpper(exampleRequestID)
	for _, requestID := range []string{exampleRequestID, " " + upper + " ", "{" + exampleRequestID + "}",
		"urn:uuid:" + exampleRequestID, "{urn:uuid:" + upper + "}", strings.ReplaceAll(exampleRequestID, "-", "")} {
		if segment, err := requestIDSegment(requestID); err != nil || segment != exampleRequestID {
			t.Fatalf("%q gave %q, %v", requestID, segment, err)
		}
	}
	for _, requestID := range []string{"URN:UUID:" + exampleRequestID, "uuid-" + exampleRequestID,
		exampleRequestID + "0"} {
		if _, err := requestIDSegment(requestID); !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("%q gave %v", requestID, err)
		}
	}
}

func TestADownloadIsRetriedAfterA429OrA503AndWritesOnlyTheFile(t *testing.T) {
	for _, code := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		synctest.Test(t, func(t *testing.T) {
			client, transport := scriptedClient(t, []func(*http.Request) (*http.Response, error){
				status(code, nil, `{"detail": "Try again later"}`),
				status(http.StatusOK, nil, "the whole file"),
			})
			var file bytes.Buffer

			err := client.DataRequests.Download(context.Background(), exampleRequestID, "part-1.json.gz", &file)

			if err != nil || file.String() != "the whole file" || len(transport.requests) != 2 {
				t.Fatalf("%d: got %v and %q after %d requests", code, err, file.String(), len(transport.requests))
			}
		})
	}
}

package coresignal

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"time"
)

const (
	dataRequestsPath    = "/cdapi/v2/data_requests"
	defaultPollInterval = 10 * time.Second
	defaultMaxWait      = 30 * time.Minute
	bulkIDsPerRequest   = 10_000
)

// ErrFilesNotReady is wrapped by the error WaitForFiles returns when a Bulk Collect request's files are not ready
// after MaxWait. The request keeps running, so calling WaitForFiles again waits for the same request. The error also
// matches context.DeadlineExceeded.
var ErrFilesNotReady = errors.New("coresignal: the files of the data request are not ready")

// DataRequestCreated is the body of a response that started a Bulk Collect request.
type DataRequestCreated struct {
	// RequestID is the request's ID, to pass to the functions of Client.DataRequests.
	RequestID *string `json:"request_id,omitempty"`
}

// BulkRecord is one record that a Bulk Collect in one call, such as CompanyMultiSource.IterBulkCollectIDs, gives.
type BulkRecord[R any] struct {
	// Data holds the fields of the record its type knows.
	Data R
	// Body is the record exactly as the API sent it, with any field added since.
	Body json.RawMessage
}

// DataRequestFiles is the body of a response about a Bulk Collect request's files.
type DataRequestFiles struct {
	// DataRequestFiles lists the names of the files to download. It is empty while the data is being prepared.
	DataRequestFiles []string `json:"data_request_files,omitempty"`
}

// WaitProgress tells how a wait for a Bulk Collect request's files is going. OnProgress gets one after each check that
// finds the files not ready yet.
type WaitProgress struct {
	// RequestID is the request_id of the request being waited for.
	RequestID string
	// Polls is how many times its files have been checked so far, this check included.
	Polls int
	// Waited is the time since the wait for this request began.
	Waited time.Duration
}

// WaitForFilesParams holds the settings of WaitForFiles. A nil *WaitForFilesParams checks every 10 seconds for up to
// 30 minutes.
type WaitForFilesParams struct {
	// PollInterval is the time between two checks. It is 10 seconds when nil.
	PollInterval *time.Duration
	// MaxWait is the time to wait in all before giving up. It is 30 minutes when nil.
	MaxWait *time.Duration
	// OnProgress is called with a WaitProgress after each check that finds the files not ready yet, unless it is nil.
	// The time it takes counts toward MaxWait, which does not interrupt it. An error it returns ends the wait, and
	// WaitForFiles returns that error.
	OnProgress func(WaitProgress) error
}

// DataRequests holds the functions of Bulk Collect requests: check whether their files are ready, wait for them and
// download them. Use it as Client.DataRequests.
//
// Start a request with BulkCollectIDs or BulkCollectESDSL on a dataset group, such as Client.CompanyMultiSource, and
// pass the RequestID it returns to these functions:
//
//	started, err := client.CompanyMultiSource.BulkCollectIDs(ctx, []int64{12345, 12346}, nil)
//	// check err, and that started.Data.RequestID is not nil
//	files, err := client.DataRequests.WaitForFiles(ctx, *started.Data.RequestID, nil)
//	// check err, then Download each file to an io.Writer, such as an *os.File
type DataRequests struct {
	client *Client
}

// Format prints only the group's name, so printing it with any fmt verb never shows the API key.
func (DataRequests) Format(state fmt.State, _ rune) {
	_, _ = fmt.Fprint(state, "coresignal.DataRequests")
}

// Files checks whether a Bulk Collect request's data is ready, and gets the names of its files when it is.
//
// Once the data is ready, the status is 200 and DataRequestFiles lists the files. While the data is being prepared,
// the status is 202 and DataRequestFiles is empty. The error wraps ErrInvalidArgument when requestID is not a request
// ID. It is a *PaymentRequiredError when the account does not have enough credits for the request, a *NotFoundError
// when the request matched no records or more than 30 days have passed since the request, and a
// *RequestValidationError when it matched more than 10,000 records.
func (d *DataRequests) Files(
	ctx context.Context, requestID string, options ...RequestOption,
) (*Response[DataRequestFiles], error) {
	segment, err := requestIDSegment(requestID)
	if err != nil {
		return nil, err
	}
	call := exchange{method: http.MethodGet, path: dataRequestsPath + "/" + segment + "/files"}
	return request[DataRequestFiles](ctx, d.clientOrNil(), call, options)
}

// WaitForFiles waits until a Bulk Collect request's data is ready, and gets the names of its files to pass to
// Download.
//
// It calls Files every params.PollInterval until the API lists the files, and params.OnProgress after each check that
// finds them not ready yet. An error from Files, such as a *PaymentRequiredError, or from OnProgress, is returned at
// once: a *NotFoundError from Files means the request matched no records, or more than 30 days have passed since the
// request. The error wraps ErrFilesNotReady when the files are not ready after params.MaxWait; the request keeps
// running, so calling WaitForFiles again waits for the same request. It is the context's error when ctx is done while
// it waits, and it wraps ErrInvalidArgument, before any request, when requestID is not a request ID or PollInterval or
// MaxWait is not greater than 0.
func (d *DataRequests) WaitForFiles(
	ctx context.Context, requestID string, params *WaitForFilesParams, options ...RequestOption,
) ([]string, error) {
	pollInterval, maxWait, err := checkedWait(params)
	if err != nil {
		return nil, err
	}
	if _, err := requestIDSegment(requestID); err != nil {
		return nil, err
	}
	start := time.Now()
	deadline := start.Add(maxWait)
	for polls := 1; ; polls++ {
		response, err := d.Files(ctx, requestID, options...)
		if err != nil {
			return nil, err
		}
		if names := response.Data.DataRequestFiles; len(names) > 0 {
			return slices.Clone(names), nil
		}
		if params != nil && params.OnProgress != nil {
			progress := WaitProgress{RequestID: strings.TrimSpace(requestID), Polls: polls, Waited: time.Since(start)}
			if err := params.OnProgress(progress); err != nil {
				return nil, err
			}
			if err := stopped(ctx, nil); err != nil {
				return nil, err
			}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, filesNotReady{requestID: strings.TrimSpace(requestID), maxWait: maxWait}
		}
		if err := wait(ctx, min(pollInterval, remaining)); err != nil {
			return nil, err
		}
	}
}

// Download saves one file of a Bulk Collect request into destination, such as an *os.File or a bytes.Buffer, as the
// API sends it: gzip-compressed JSON.
//
// The content is written as it arrives, and destination is not closed. A download that fails leaves in destination
// what had arrived, so start again with an empty one. Each file can be downloaded as often as needed within 30 days of
// the request. The error wraps ErrInvalidArgument, before any request, when requestID is not a request ID, fileName is
// not a file name or destination is nil, such as an *os.File that os.Create did not open. It is a *NotFoundError when
// the request has no such file or more than 30 days have passed, a *PaymentRequiredError when the account did not have
// enough credits for the request, a *TransportError when the connection fails before the whole file has arrived, and
// the error of destination's Write when that fails, or io.ErrShortWrite when it writes less than it was given.
func (d *DataRequests) Download(
	ctx context.Context, requestID, fileName string, destination io.Writer, options ...RequestOption,
) error {
	segment, err := requestIDSegment(requestID)
	if err != nil {
		return err
	}
	name, err := fileNameSegment(fileName)
	if err != nil {
		return err
	}
	if isNil(destination) {
		return invalidArgument("the destination must not be nil")
	}
	client := d.clientOrNil()
	if client == nil {
		return groupWithoutClient()
	}
	call := exchange{method: http.MethodGet, path: dataRequestsPath + "/" + segment + "/files/" + name,
		sink: destination}
	_, err = client.send(ctx, call, options)
	return err
}

func (d *DataRequests) clientOrNil() *Client {
	if d == nil {
		return nil
	}
	return d.client
}

type filesNotReady struct {
	requestID string
	maxWait   time.Duration
}

func (e filesNotReady) Error() string {
	return fmt.Sprintf("coresignal: the files of data request %s were not ready after %v", e.requestID, e.maxWait)
}

func (e filesNotReady) Is(target error) bool {
	return target == ErrFilesNotReady || target == context.DeadlineExceeded
}

type noRecords struct{ *NotFoundError }

func (e noRecords) Unwrap() error { return e.NotFoundError }

func (e noRecords) Is(target error) bool { return target == ErrNoRecords }

func isNil(destination io.Writer) bool {
	if destination == nil {
		return true
	}
	value := reflect.ValueOf(destination)
	switch value.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan, reflect.Interface:
		return value.IsNil()
	}
	return false
}

func requestIDSegment(requestID string) (string, error) {
	text := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(requestID), "urn:", ""), "uuid:", "")
	text = strings.ReplaceAll(strings.Trim(text, "{}"), "-", "")
	if len(text) != 32 || strings.Trim(text, "0123456789abcdefABCDEF") != "" {
		return "", invalidArgument("the request ID must be the RequestID a bulk collect function returned")
	}
	text = strings.ToLower(text)
	return text[0:8] + "-" + text[8:12] + "-" + text[12:16] + "-" + text[16:20] + "-" + text[20:], nil
}

func fileNameSegment(fileName string) (string, error) {
	parts := strings.Split(strings.TrimSpace(fileName), "/")
	for index, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", invalidArgument(
				"the file name must be a name from DataRequestFiles, without an empty, . or .. path segment")
		}
		parts[index] = escapePathPart(part)
	}
	return strings.Join(parts, "/"), nil
}

func (d dataset[Record, Preview, Params]) dataRequestPath(kind string) string {
	return dataRequestsPath + "/" + path.Base(d.path) + "/" + kind
}

type bulkIDsBody struct {
	IDs        []int64 `json:"ids"`
	WebhookURL *string `json:"webhook_url,omitempty"`
}

type bulkESDSLBody struct {
	ESDSLQuery esDSLBody `json:"es_dsl_query"`
	Limit      *int      `json:"limit,omitempty"`
	WebhookURL *string   `json:"webhook_url,omitempty"`
}

func (d dataset[Record, Preview, Params]) bulkCollectIDs(
	ctx context.Context, ids []int64, params *BulkCollectIDsParams, options []RequestOption,
) (*Response[DataRequestCreated], error) {
	sent := bulkIDsBody{IDs: []int64{}}
	for _, id := range ids {
		if id < 1 {
			return nil, invalidArgument(fmt.Sprintf("every ID must be 1 or greater; %d is not", id))
		}
		sent.IDs = append(sent.IDs, id)
	}
	if params != nil {
		sent.WebhookURL = params.WebhookURL
	}
	body, err := jsonBody(sent)
	if err != nil {
		return nil, err
	}
	call := exchange{method: http.MethodPost, path: d.dataRequestPath("ids"), body: body}
	return request[DataRequestCreated](ctx, d.client, call, options)
}

func (d dataset[Record, Preview, Params]) bulkCollectESDSL(
	ctx context.Context, query map[string]any, params *BulkCollectESDSLParams, options []RequestOption,
) (*Response[DataRequestCreated], error) {
	if err := checkedQuery(query); err != nil {
		return nil, err
	}
	sent := bulkESDSLBody{ESDSLQuery: esDSLBody{Query: query}}
	if params != nil {
		sent.Limit, sent.WebhookURL = params.Limit, params.WebhookURL
	}
	body, err := jsonBody(sent)
	if err != nil {
		return nil, err
	}
	call := exchange{method: http.MethodPost, path: d.dataRequestPath("es_dsl"), body: body}
	return request[DataRequestCreated](ctx, d.client, call, options)
}

func checkedWait(params *WaitForFilesParams) (time.Duration, time.Duration, error) {
	pollInterval, maxWait := defaultPollInterval, defaultMaxWait
	if params != nil && params.PollInterval != nil {
		pollInterval = *params.PollInterval
	}
	if params != nil && params.MaxWait != nil {
		maxWait = *params.MaxWait
	}
	if pollInterval <= 0 {
		return 0, 0, invalidArgument("PollInterval must be greater than 0")
	}
	if maxWait <= 0 {
		return 0, 0, invalidArgument("MaxWait must be greater than 0")
	}
	return pollInterval, maxWait, nil
}

func bulkIDBatches(ids []int64) ([][]int64, error) {
	seen := make(map[int64]bool, len(ids))
	var unique []int64
	for _, id := range ids {
		if id < 1 {
			return nil, invalidArgument(fmt.Sprintf("every ID must be 1 or greater; %d is not", id))
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	var batches [][]int64
	for batch := range slices.Chunk(unique, bulkIDsPerRequest) {
		batches = append(batches, batch)
	}
	return batches, nil
}

func (d dataset[Record, Preview, Params]) iterBulkCollectIDs(
	ctx context.Context, ids []int64, params *IterBulkCollectIDsParams, options []RequestOption,
) iter.Seq2[BulkRecord[Record], error] {
	var wait WaitForFilesParams
	if params != nil {
		wait = WaitForFilesParams{PollInterval: params.PollInterval, MaxWait: params.MaxWait, OnProgress: params.OnProgress}
	}
	return func(yield func(BulkRecord[Record], error) bool) {
		batches, err := bulkIDBatches(ids)
		if err == nil {
			_, _, err = checkedWait(&wait)
		}
		if err != nil {
			var zero BulkRecord[Record]
			yield(zero, err)
			return
		}
		starts := make([]func() (*Response[DataRequestCreated], error), 0, len(batches))
		for _, batch := range batches {
			starts = append(starts, func() (*Response[DataRequestCreated], error) {
				return d.bulkCollectIDs(ctx, batch, nil, options)
			})
		}
		d.bulkRecords(ctx, starts, &wait, options, yield)
	}
}

func (d dataset[Record, Preview, Params]) iterBulkCollectESDSL(
	ctx context.Context, query map[string]any, params *IterBulkCollectESDSLParams, options []RequestOption,
) iter.Seq2[BulkRecord[Record], error] {
	var wait WaitForFilesParams
	var limit *int
	if params != nil {
		wait = WaitForFilesParams{PollInterval: params.PollInterval, MaxWait: params.MaxWait, OnProgress: params.OnProgress}
		limit = params.Limit
	}
	return func(yield func(BulkRecord[Record], error) bool) {
		if _, _, err := checkedWait(&wait); err != nil {
			var zero BulkRecord[Record]
			yield(zero, err)
			return
		}
		start := func() (*Response[DataRequestCreated], error) {
			return d.bulkCollectESDSL(ctx, query, &BulkCollectESDSLParams{Limit: limit}, options)
		}
		d.bulkRecords(ctx, []func() (*Response[DataRequestCreated], error){start}, &wait, options, yield)
	}
}

func (d dataset[Record, Preview, Params]) bulkRecords(
	ctx context.Context, starts []func() (*Response[DataRequestCreated], error), wait *WaitForFilesParams,
	options []RequestOption, yield func(BulkRecord[Record], error) bool,
) {
	var zero BulkRecord[Record]
	if len(starts) == 0 {
		return
	}
	file, err := os.CreateTemp("", "coresignal-*.json.gz")
	if err != nil {
		yield(zero, err)
		return
	}
	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()
	reporting := reportingWait(wait)
	requests := &DataRequests{client: d.client}
	var nothingMatched *NotFoundError
	anythingMatched := false
	for _, start := range starts {
		started, err := start()
		if err == nil && started.Data.RequestID == nil {
			err = unexpectedResponse("the API started the data request without a request_id")
		}
		if err != nil {
			yield(zero, err)
			return
		}
		requestID := *started.Data.RequestID
		fileNames, err := requests.WaitForFiles(ctx, requestID, reporting, options...)
		if failed, fromProgress := errors.AsType[progressError](err); fromProgress {
			yield(zero, startedRequestError(requestID, failed.err))
			return
		}
		if empty, matchedNothing := errors.AsType[*NotFoundError](err); matchedNothing {
			nothingMatched = empty
			continue
		}
		if err != nil {
			yield(zero, startedRequestError(requestID, err))
			return
		}
		anythingMatched = true
		more, err := d.requestRecords(ctx, requests, requestID, fileNames, file, options, yield)
		if err != nil {
			yield(zero, startedRequestError(requestID, err))
			return
		}
		if !more {
			return
		}
	}
	if nothingMatched != nil && !anythingMatched {
		yield(zero, noRecords{nothingMatched})
	}
}

type progressError struct{ err error }

func (e progressError) Error() string { return e.err.Error() }

func reportingWait(wait *WaitForFilesParams) *WaitForFilesParams {
	if wait == nil || wait.OnProgress == nil {
		return wait
	}
	onProgress := wait.OnProgress
	reporting := *wait
	reporting.OnProgress = func(progress WaitProgress) error {
		if err := onProgress(progress); err != nil {
			return progressError{err}
		}
		return nil
	}
	return &reporting
}

func startedRequestError(requestID string, err error) error {
	return fmt.Errorf("coresignal: data request %s was started, so Client.DataRequests can still wait for it and "+
		"download its files: %w", requestID, err)
}

func (d dataset[Record, Preview, Params]) requestRecords(
	ctx context.Context, requests *DataRequests, requestID string, fileNames []string, file *os.File,
	options []RequestOption, yield func(BulkRecord[Record], error) bool,
) (bool, error) {
	for _, fileName := range fileNames {
		more, err := d.fileRecords(ctx, requests, requestID, fileName, file, options, yield)
		if err != nil {
			return false, fmt.Errorf("file %s: %w", fileName, err)
		}
		if !more {
			return false, nil
		}
	}
	return true, nil
}

func (d dataset[Record, Preview, Params]) fileRecords(
	ctx context.Context, requests *DataRequests, requestID, fileName string, file *os.File, options []RequestOption,
	yield func(BulkRecord[Record], error) bool,
) (bool, error) {
	if err := file.Truncate(0); err != nil {
		return false, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	if err := requests.Download(ctx, requestID, fileName, file, options...); err != nil {
		return false, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	unpacked, err := gzip.NewReader(file)
	if err != nil {
		return false, err
	}
	defer func() { _ = unpacked.Close() }()
	decoder := json.NewDecoder(unpacked)
	for {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		var line json.RawMessage
		err := decoder.Decode(&line)
		if errors.Is(err, io.EOF) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		record, err := decode[Record](line)
		if err != nil {
			return false, err
		}
		if !yield(BulkRecord[Record]{Data: record, Body: line}, nil) {
			return false, nil
		}
	}
}

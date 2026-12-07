package coresignal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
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

// DataRequestFiles is the body of a response about a Bulk Collect request's files.
type DataRequestFiles struct {
	// DataRequestFiles lists the names of the files to download. It is empty while the data is being prepared.
	DataRequestFiles []string `json:"data_request_files,omitempty"`
}

// WaitForFilesParams holds the settings of WaitForFiles. A nil *WaitForFilesParams checks every 10 seconds for up to
// 30 minutes.
type WaitForFilesParams struct {
	// PollInterval is the time between two checks. It is 10 seconds when nil.
	PollInterval *time.Duration
	// MaxWait is the time to wait in all before giving up. It is 30 minutes when nil.
	MaxWait *time.Duration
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
// when the request matched no records, and a *RequestValidationError when it matched more than 10,000 records.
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
// It calls Files every params.PollInterval until the API lists the files. An error from Files, such as a
// *PaymentRequiredError, is returned at once. The error wraps ErrFilesNotReady when the files are not ready after
// params.MaxWait; the request keeps running, so calling WaitForFiles again waits for the same request. It is the
// context's error when ctx is done while it waits, and it wraps ErrInvalidArgument, before any request, when requestID
// is not a request ID or PollInterval or MaxWait is not greater than 0.
func (d *DataRequests) WaitForFiles(
	ctx context.Context, requestID string, params *WaitForFilesParams, options ...RequestOption,
) ([]string, error) {
	pollInterval, maxWait := defaultPollInterval, defaultMaxWait
	if params != nil && params.PollInterval != nil {
		pollInterval = *params.PollInterval
	}
	if params != nil && params.MaxWait != nil {
		maxWait = *params.MaxWait
	}
	if pollInterval <= 0 {
		return nil, invalidArgument("PollInterval must be greater than 0")
	}
	if maxWait <= 0 {
		return nil, invalidArgument("MaxWait must be greater than 0")
	}
	if _, err := requestIDSegment(requestID); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(maxWait)
	for {
		response, err := d.Files(ctx, requestID, options...)
		if err != nil {
			return nil, err
		}
		if names := response.Data.DataRequestFiles; len(names) > 0 {
			return slices.Clone(names), nil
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
	if query == nil {
		return nil, invalidArgument("the query must not be nil")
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

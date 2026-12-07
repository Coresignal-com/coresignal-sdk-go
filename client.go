package coresignal

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"reflect"
	"sync/atomic"
	"time"
)

// Client is a client for the Coresignal API.
//
// Create one client with NewClient and reuse it for all requests: it keeps a pool of open connections and is safe for
// concurrent use. A Client made any other way, such as the zero Client, has nil endpoint groups: calling the functions
// of a dataset group, such as CompanyMultiSource, panics, and those of DataRequests and AgenticSearch return an error
// wrapping ErrInvalidArgument. Every request identifies the SDK to the API. A request is retried automatically only
// when it cannot have run: a 429 or 503 response, or a failure before a connection was made, such as a refused
// connection or a connection timeout. Any other failure is returned at once, so your code decides whether to send the
// request again. Printing a Client or one of its endpoint groups never shows its API key.
type Client struct {
	// CompanyMultiSource holds the functions of Multi-source Company Data.
	CompanyMultiSource *CompanyMultiSource
	// EmployeeMultiSource holds the functions of Multi-source Employee Data.
	EmployeeMultiSource *EmployeeMultiSource
	// JobMultiSource holds the functions of Multi-source Jobs Data.
	JobMultiSource *JobMultiSource
	// DataRequests holds the functions of Bulk Collect requests, to get the files a bulk collect function started.
	DataRequests *DataRequests
	// AgenticSearch holds the functions of Agentic Search, which turns a prompt into a query of one of the datasets.
	AgenticSearch *AgenticSearch

	http       *http.Client
	baseURL    string
	apiKey     func() string
	header     func() http.Header
	timeout    time.Duration
	maxRetries int
}

// Format prints the client's base URL and settings for every verb of the fmt package, and never its API key.
func (c Client) Format(state fmt.State, _ rune) {
	_, _ = fmt.Fprintf(state, "coresignal.Client{baseURL: %q, timeout: %v, maxRetries: %d}", c.baseURL, c.timeout,
		c.maxRetries)
}

// Option is a setting of NewClient.
type Option interface {
	apply(s *settings)
}

// RequestOption is a setting of one request, passed last to any function that sends requests. Every RequestOption is
// also an Option: given to NewClient, it applies to every request.
type RequestOption interface {
	Option
	requestOption()
}

type settings struct {
	apiKey     *string
	baseURL    *string
	httpClient *http.Client
	timeout    *time.Duration
	maxRetries *int
}

type clientOption func(s *settings)

func (o clientOption) apply(s *settings) { o(s) }

type requestOption func(s *settings)

func (o requestOption) apply(s *settings) { o(s) }

func (requestOption) requestOption() {}

// WithAPIKey sets your Coresignal API key. Without it, NewClient reads the CORESIGNAL_API_KEY environment variable.
// Spaces and line breaks around the key are removed.
func WithAPIKey(apiKey string) Option {
	return clientOption(func(s *settings) { s.apiKey = &apiKey })
}

// WithBaseURL sets the address of the API without /cdapi, an http or https URL such as https://api.coresignal.com,
// the default. Change it only for testing.
func WithBaseURL(baseURL string) Option {
	return clientOption(func(s *settings) { s.baseURL = &baseURL })
}

// WithHTTPClient sets the http.Client that sends the requests, for example one whose Transport goes through a proxy.
//
// The client never follows redirects, so the API key never goes to another host: it sends the requests with a copy
// of httpClient whose CheckRedirect stops at the first response. A Timeout on httpClient limits each request as a
// whole, on top of WithTimeout. Without this option, the client uses its own http.Client with a copy of
// http.DefaultTransport, made when NewClient runs. The copy speaks HTTP/1.1 and keeps its idle connections open for
// the API, unless your program replaced http.DefaultTransport with another kind of RoundTripper, which is then used
// as it is, or gave it a TLS dialer of its own, which then agrees the protocol. The retry rules are written for
// HTTP/1.1: over HTTP/2 a GET that the server refuses before running it, as in a graceful shutdown, comes back as a
// *TransportError instead of being sent again.
func WithHTTPClient(httpClient *http.Client) Option {
	return clientOption(func(s *settings) { s.httpClient = httpClient })
}

// WithTimeout sets how long to wait at each step of a request before giving up: while connecting, for the response to
// start, and each time the client waits for more of it. It is not a limit on the whole request: use a context with a
// deadline for that. The default is 60 seconds. A request that runs out of time gives a *TransportError for which
// errors.Is(err, context.DeadlineExceeded) is true, as one stopped by the context's deadline does.
//
// Without WithHTTPClient, connecting is also limited to 10 seconds, so an unreachable API fails fast and the request
// is retried. A request whose connection was not made in time is retried too.
func WithTimeout(timeout time.Duration) RequestOption {
	return requestOption(func(s *settings) { s.timeout = &timeout })
}

// WithMaxRetries sets how many times to retry a request that cannot have run. The default is 2, so a request is sent
// at most 3 times. Use 0 to turn retries off.
func WithMaxRetries(maxRetries int) RequestOption {
	return requestOption(func(s *settings) { s.maxRetries = &maxRetries })
}

func applied[O Option](options []O) settings {
	var s settings
	for _, option := range options {
		if Option(option) != nil {
			option.apply(&s)
		}
	}
	return s
}

// NewClient creates a client. Without options, it reads the API key from the CORESIGNAL_API_KEY environment
// variable, and it sends requests to https://api.coresignal.com with a 60-second timeout and 2 retries.
//
// The error wraps ErrInvalidArgument when there is no API key, the key contains characters an HTTP header cannot
// carry, or an option is out of range. It never contains the key.
func NewClient(options ...Option) (*Client, error) {
	s := applied(options)
	key := os.Getenv(apiKeyEnvVar)
	if s.apiKey != nil {
		key = *s.apiKey
	}
	apiKey, err := checkedAPIKey(key)
	if err != nil {
		return nil, err
	}
	baseURL := defaultBaseURL
	if s.baseURL != nil {
		baseURL = *s.baseURL
	}
	if baseURL, err = checkedBaseURL(baseURL); err != nil {
		return nil, err
	}
	timeout, maxRetries, err := s.request(defaultTimeout, defaultMaxRetries)
	if err != nil {
		return nil, err
	}
	header := requestHeader(apiKey)
	client := &Client{
		http:       httpClient(s.httpClient),
		baseURL:    baseURL,
		apiKey:     func() string { return apiKey },
		header:     header.Clone,
		timeout:    timeout,
		maxRetries: maxRetries,
	}
	client.CompanyMultiSource = &CompanyMultiSource{
		dataset: dataset[MultiSourceCompanyResponseModel, MultiSourceCompanyPreview, CompanyCollectParams]{
			client: client, path: "/cdapi/v2/company_multi_source",
		},
	}
	client.EmployeeMultiSource = &EmployeeMultiSource{
		dataset: dataset[MultiSourceEmployeeResponseModel, MultiSourceEmployeePreview, EmployeeCollectParams]{
			client: client, path: "/cdapi/v2/employee_multi_source",
		},
	}
	client.JobMultiSource = &JobMultiSource{
		dataset: dataset[MultiSourceJobResponseModel, MultiSourceJobPreview, JobCollectParams]{
			client: client, path: "/cdapi/v2/job_multi_source",
		},
	}
	client.DataRequests = &DataRequests{client: client}
	client.AgenticSearch = &AgenticSearch{client: client}
	return client, nil
}

// CloseIdleConnections closes the connections the client keeps open between requests, for a client you no longer
// need. They also close on their own after a while. The client can still send requests afterwards. With
// WithHTTPClient, it closes the idle connections of that http.Client.
func (c *Client) CloseIdleConnections() {
	c.http.CloseIdleConnections()
}

func (s settings) request(timeout time.Duration, maxRetries int) (time.Duration, int, error) {
	if s.timeout != nil {
		if err := checkedTimeout(*s.timeout); err != nil {
			return 0, 0, err
		}
		timeout = *s.timeout
	}
	if s.maxRetries != nil {
		if err := checkedMaxRetries(*s.maxRetries); err != nil {
			return 0, 0, err
		}
		maxRetries = *s.maxRetries
	}
	return timeout, maxRetries, nil
}

func stopAtFirstResponse(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func httpClient(custom *http.Client) *http.Client {
	var client http.Client
	if custom != nil {
		client = *custom
	} else {
		client.Transport = defaultTransport()
	}
	client.CheckRedirect = stopAtFirstResponse
	return &client
}

func defaultTransport() http.RoundTripper {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	clone := transport.Clone()
	//lint:ignore SA1019 a default transport may still dial TLS through the deprecated field
	if clone.DialTLSContext == nil && clone.DialTLS == nil {
		clone.Protocols = new(http.Protocols)
		clone.Protocols.SetHTTP1(true)
		if clone.TLSClientConfig != nil {
			clone.TLSClientConfig.NextProtos = []string{"http/1.1"}
		}
	}
	clone.MaxIdleConnsPerHost = cmp.Or(clone.MaxIdleConnsPerHost, clone.MaxIdleConns, maxIdleConnections)
	dial := clone.DialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	clone.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, connectTimeout)
		defer cancel()
		return dial(ctx, network, address)
	}
	return clone
}

type exchange struct {
	method string
	path   string
	params any
	query  url.Values
	body   []byte
	sink   io.Writer
}

type sinkWriter struct {
	sink io.Writer
	err  error
}

func (w *sinkWriter) Write(content []byte) (int, error) {
	written, err := w.sink.Write(content)
	if err == nil && written != len(content) {
		err = io.ErrShortWrite
	}
	if err != nil {
		w.err = err
		return min(max(written, 0), len(content)), err
	}
	return written, nil
}

type writeError struct{ err error }

func (e *writeError) Error() string { return e.err.Error() }

func (e *writeError) Unwrap() error { return e.err }

type reply struct {
	statusCode int
	reason     string
	header     http.Header
	body       []byte
	attempts   int
}

type stepReader struct {
	body    io.Reader
	timer   *time.Timer
	timeout time.Duration
}

func (r *stepReader) Read(buffer []byte) (int, error) {
	r.timer.Reset(r.timeout)
	read, err := r.body.Read(buffer)
	r.timer.Stop()
	return read, err
}

type contextDone struct {
	err    error
	cause  error
	detail string
}

func (e *contextDone) Error() string { return e.detail }

func (e *contextDone) Unwrap() error { return e.err }

func (e *contextDone) Is(target error) bool {
	return target != nil && reflect.TypeOf(target).Comparable() && target == e.cause
}

func stopped(ctx context.Context, err error) error {
	contextError := ctx.Err()
	if contextError == nil {
		return err
	}
	cause := context.Cause(ctx)
	if err == nil {
		if cause == contextError {
			return contextError
		}
		return &contextDone{err: contextError, cause: cause, detail: contextError.Error() + ": " + cause.Error()}
	}
	if cause == contextError && errors.Is(err, contextError) {
		return err
	}
	return &contextDone{err: contextError, cause: cause, detail: fmt.Sprintf("%v (%v)", contextError, err)}
}

func wait(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return stopped(ctx, nil)
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return stopped(ctx, nil)
	case <-timer.C:
		return nil
	}
}

func (c *Client) send(ctx context.Context, call exchange, options []RequestOption) (*reply, error) {
	if ctx == nil {
		return nil, invalidArgument("the context must not be nil")
	}
	timeout, maxRetries, err := applied(options).request(c.timeout, c.maxRetries)
	if err != nil {
		return nil, err
	}
	query, err := queryValues(call.params)
	if err != nil {
		return nil, err
	}
	for name, values := range call.query {
		query[name] = append(query[name], values...)
	}
	target := c.baseURL + call.path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	mayHaveRun := false
	for attempts := 1; ; attempts++ {
		if ctx.Err() != nil {
			return nil, c.transportError(stopped(ctx, nil), attempts-1, !mayHaveRun)
		}
		answer, cannotHaveRun, err := c.attempt(ctx, call, target, timeout)
		if written, failed := errors.AsType[*writeError](err); failed {
			return nil, written.err
		}
		if err != nil {
			mayHaveRun = mayHaveRun || !cannotHaveRun
			if cannotHaveRun && ctx.Err() == nil && attempts <= maxRetries {
				if err := wait(ctx, backoffDelay(attempts)); err != nil {
					return nil, c.transportError(err, attempts, !mayHaveRun)
				}
				continue
			}
			return nil, c.transportError(stopped(ctx, err), attempts, !mayHaveRun)
		}
		answer.attempts = attempts
		if answer.statusCode >= 200 && answer.statusCode < 300 {
			return answer, nil
		}
		now := time.Now()
		if attempts <= maxRetries {
			if delay, retry := retryDelay(answer.statusCode, answer.header, attempts, now); retry {
				if err := wait(ctx, delay); err != nil {
					return nil, c.transportError(err, attempts, !mayHaveRun)
				}
				continue
			}
		}
		return nil, c.apiError(answer, now)
	}
}

func (c *Client) attempt(ctx context.Context, call exchange, target string, timeout time.Duration) (
	*reply, bool, error,
) {
	attemptCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var connecting, connected atomic.Bool
	attemptCtx = httptrace.WithClientTrace(attemptCtx, &httptrace.ClientTrace{
		GetConn: func(string) { connecting.Store(true) },
		GotConn: func(httptrace.GotConnInfo) { connected.Store(true) },
	})
	noAnswer := fmt.Errorf("no answer from the API within %v: %w", timeout, context.DeadlineExceeded)
	timer := time.AfterFunc(timeout, func() { cancel(noAnswer) })
	defer timer.Stop()
	var body io.Reader = emptyBody{}
	if call.body != nil {
		body = bytes.NewReader(call.body)
	}
	httpRequest, err := http.NewRequestWithContext(attemptCtx, call.method, target, body)
	if err != nil {
		return nil, false, err
	}
	httpRequest.Header = c.header()
	if call.body != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(httpRequest)
	timer.Stop()
	timedOut := errors.Is(context.Cause(attemptCtx), noAnswer)
	if err != nil {
		cannotHaveRun := !connected.Load() && (connecting.Load() || isConnectFailure(err))
		if timedOut {
			err = timeoutError(noAnswer, err)
		}
		return nil, cannotHaveRun, err
	}
	defer response.Body.Close()
	received := &stepReader{body: response.Body, timer: timer, timeout: timeout}
	if call.sink != nil && response.StatusCode >= 200 && response.StatusCode < 300 {
		sink := &sinkWriter{sink: call.sink}
		if _, err := io.Copy(sink, received); err != nil {
			if sink.err != nil {
				return nil, false, &writeError{sink.err}
			}
			if errors.Is(context.Cause(attemptCtx), noAnswer) {
				err = timeoutError(noAnswer, err)
			}
			return nil, false, err
		}
		return &reply{
			statusCode: response.StatusCode,
			reason:     reasonPhrase(response.Status, response.StatusCode),
			header:     response.Header,
		}, false, nil
	}
	data, err := io.ReadAll(received)
	if err != nil {
		if errors.Is(context.Cause(attemptCtx), noAnswer) {
			err = timeoutError(noAnswer, err)
		}
		return nil, false, err
	}
	return &reply{
		statusCode: response.StatusCode,
		reason:     reasonPhrase(response.Status, response.StatusCode),
		header:     response.Header,
		body:       data,
	}, false, nil
}

type emptyBody struct{}

func (emptyBody) Read([]byte) (int, error) { return 0, io.EOF }

func (emptyBody) Close() error { return nil }

func timeoutError(noAnswer, err error) error {
	if errors.Is(err, noAnswer) {
		return err
	}
	return fmt.Errorf("%w (%v)", noAnswer, err)
}

func (c *Client) transportError(err error, attempts int, unsent bool) *TransportError {
	return &TransportError{Message: hideAPIKey(err.Error(), c.apiKey()), Attempts: attempts, Err: err, unsent: unsent}
}

func (c *Client) apiError(answer *reply, now time.Time) error {
	message := serverMessage(answer.body, answer.reason, answer.statusCode)
	base := APIError{
		StatusCode: answer.statusCode,
		Message:    message,
		Body:       answer.body,
		Header:     answer.header,
		Attempts:   answer.attempts,
		RetryAfter: retryAfter(answer.header, now),
		text:       hideAPIKey(fmt.Sprintf("coresignal: %d %s", answer.statusCode, message), c.apiKey()),
	}
	switch answer.statusCode {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return &RequestValidationError{base}
	case http.StatusUnauthorized, http.StatusForbidden:
		return &AuthenticationError{base}
	case http.StatusPaymentRequired:
		return &PaymentRequiredError{base}
	case http.StatusNotFound:
		return &NotFoundError{base}
	case http.StatusTooManyRequests:
		return &RateLimitError{base}
	}
	if answer.statusCode >= http.StatusInternalServerError {
		return &ServerError{base}
	}
	return &base
}

func groupWithoutClient() error {
	return invalidArgument("this endpoint group was made by hand: use the groups of a Client from NewClient")
}

func request[T any](ctx context.Context, c *Client, call exchange, options []RequestOption) (*Response[T], error) {
	if c == nil {
		return nil, groupWithoutClient()
	}
	answer, err := c.send(ctx, call, options)
	if err != nil {
		return nil, err
	}
	data, err := decode[T](answer.body)
	if err != nil {
		return nil, &TransportError{
			Message:  "the response body is not JSON: " + err.Error(),
			Attempts: answer.attempts,
			Err:      err,
		}
	}
	return &Response[T]{
		Data:             data,
		Body:             answer.body,
		StatusCode:       answer.statusCode,
		Header:           answer.header,
		Attempts:         answer.attempts,
		CreditsRemaining: intHeader(answer.header, "x-credits-remaining"),
		CreditsCharged:   intHeader(answer.header, "x-credits-charged"),
		TotalResults:     intHeader(answer.header, "x-total-results"),
		TotalPages:       intHeader(answer.header, "x-total-pages"),
		NextPageAfter:    cursorHeader(answer.header, "x-next-page-after"),
		SnapshotToken:    textHeader(answer.header, "x-snapshot-token"),
	}, nil
}

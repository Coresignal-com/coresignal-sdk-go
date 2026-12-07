package coresignal

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

// ErrInvalidArgument is wrapped by the error a function returns, before it sends any request, for an argument or a
// setting it cannot use, such as WithMaxRetries(-1), or when NewClient finds no usable API key. Check for it with
// errors.Is.
var ErrInvalidArgument = errors.New("coresignal: invalid argument")

func invalidArgument(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalidArgument, message)
}

// ErrUnexpectedResponse is wrapped by the error a function returns when the API answered with a success status, but
// the answer lacks what the function needs, such as GetQueryByNLQuery getting no query. The request was sent and may
// have been charged. Check for it with errors.Is.
var ErrUnexpectedResponse = errors.New("coresignal: unexpected response")

func unexpectedResponse(message string) error {
	return fmt.Errorf("%w: %s", ErrUnexpectedResponse, message)
}

// APIError is an error status from the API.
//
// The statuses that need different handling come as a more specific error that wraps an APIError:
// RequestValidationError, AuthenticationError, PaymentRequiredError, NotFoundError, RateLimitError and ServerError.
// Any other error status comes as an APIError itself. errors.As or errors.AsType with *APIError matches all of them.
type APIError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Message is the server's own error message, unchanged. When the response has none, it is the HTTP status text.
	Message string
	// Body is the response body exactly as the API sent it.
	Body []byte
	// Header holds the response headers.
	Header http.Header
	// Attempts is how many times the request was sent, retries included.
	Attempts int
	// RetryAfter is how long the API asked to wait before trying again, from its Retry-After header, or nil when it
	// did not say. The API sends it with 429 responses and sometimes with 503.
	RetryAfter *time.Duration

	text string
}

// Error returns the status code and the server's message. It never contains the API key, even when the server's
// message does.
func (e *APIError) Error() string {
	if e.text != "" {
		return e.text
	}
	return fmt.Sprintf("coresignal: %d %s", e.StatusCode, e.Message)
}

// RequestValidationError is a 400 or 422 response: the API did not accept the request. Message and Body say which
// parameters it rejected.
type RequestValidationError struct{ APIError }

// Unwrap returns the APIError with the facts of the response.
func (e *RequestValidationError) Unwrap() error { return &e.APIError }

// AuthenticationError is a 401 or 403 response: the API key is missing, wrong, or not allowed to use the endpoint.
type AuthenticationError struct{ APIError }

// Unwrap returns the APIError with the facts of the response.
func (e *AuthenticationError) Unwrap() error { return &e.APIError }

// PaymentRequiredError is a 402 response: the account does not have enough credits for the request.
type PaymentRequiredError struct{ APIError }

// Unwrap returns the APIError with the facts of the response.
func (e *PaymentRequiredError) Unwrap() error { return &e.APIError }

// NotFoundError is a 404 response: the requested record or page does not exist.
type NotFoundError struct{ APIError }

// Unwrap returns the APIError with the facts of the response.
func (e *NotFoundError) Unwrap() error { return &e.APIError }

// RateLimitError is a 429 response: too many requests in a short time.
//
// The client already retried the request before returning this error, unless the API asked to wait longer than a
// minute. RetryAfter says how long the API asked to wait.
type RateLimitError struct{ APIError }

// Unwrap returns the APIError with the facts of the response.
func (e *RateLimitError) Unwrap() error { return &e.APIError }

// ServerError is a 5xx response: the API failed to handle the request.
//
// Only 503 is retried automatically. A 500, 502 or 504 is returned at once.
type ServerError struct{ APIError }

// Unwrap returns the APIError with the facts of the response.
func (e *ServerError) Unwrap() error { return &e.APIError }

// TransportError is a request that failed without a complete, readable response.
//
// Causes include a refused connection, a timeout, a connection closed after the request was sent, a context that was
// canceled or reached its deadline, and a response body that is not JSON. Only failures before a connection was made,
// such as a refused connection or a connection timeout, are retried. errors.Is and errors.As reach the original
// error, such as a *net.OpError. A request that ran out of time or that its context stopped matches the context's
// error instead and may keep the transport's own error in Message only: errors.Is(err, context.DeadlineExceeded) is
// true when it ran out of time, by WithTimeout or by the context's deadline, and errors.Is(err, context.Canceled)
// when the context was canceled. When the context carries a cause of its own, such as the first error of an
// errgroup, errors.Is matches that cause itself and nothing the cause wraps, and errors.As does not reach it, so a
// request stopped because of another request's error is never taken for that error.
type TransportError struct {
	// Message says what went wrong. It never contains the API key.
	Message string
	// Attempts is how many times the request was sent, retries included.
	Attempts int
	// Err is the original error or, for a request that ran out of time or that its context stopped, an error that
	// unwraps to the context's error.
	Err    error
	unsent bool
}

// Error returns what went wrong.
func (e *TransportError) Error() string {
	return "coresignal: " + e.Message
}

// Unwrap returns the original error.
func (e *TransportError) Unwrap() error { return e.Err }

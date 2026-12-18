package coresignal

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ErrInvalidArgument is wrapped by the error a function returns, before it sends any request, for an argument or a
// setting it cannot use, such as WithMaxRetries(-1), or when NewClient finds no usable API key. Check for it with
// errors.Is.
var ErrInvalidArgument = errors.New("coresignal: invalid argument")

func invalidArgument(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalidArgument, message)
}

// ErrCreditLimit is matched by the *CreditLimitError a CollectManyByID, CollectMany, SearchAndCollect or
// SearchFilterAndCollect run returns as StoppedBy when it stopped at its MaxCredits. Check for it with errors.Is.
var ErrCreditLimit = errors.New("coresignal: credit limit")

// CreditLimitError is the StoppedBy error of a CollectManyByID, CollectMany, SearchAndCollect or SearchFilterAndCollect
// run whose next collect would have taken the credits it was charged over MaxCredits. The run stops before its next
// request, a search page or a collect, and does not send it: SearchAndCollect and SearchFilterAndCollect carry on from
// there with Resume, and CollectManyByID and CollectMany list the keys they did not try in NotCollected. The run
// returns it in its result, not as the function's error. errors.Is(err, ErrCreditLimit) matches it, and errors.As
// gives its numbers.
type CreditLimitError struct {
	// MaxCredits is the MaxCredits the run was given.
	MaxCredits int
	// CreditsCharged is the credits the run was charged, added up from the x-credits-charged header of its collects.
	CreditsCharged int
}

// Error describes the stop, with the limit and the credits charged.
func (e *CreditLimitError) Error() string {
	return fmt.Sprintf("%v: the run stopped at MaxCredits %d: it was charged %d credits, and the next collect would go "+
		"over the limit", ErrCreditLimit, e.MaxCredits, e.CreditsCharged)
}

// Unwrap returns ErrCreditLimit, so that errors.Is matches it.
func (e *CreditLimitError) Unwrap() error { return ErrCreditLimit }

// ErrNoRecords is matched by the error IterBulkCollectIDs and IterBulkCollectESDSL give when their request, or every
// one of their requests, matched no records (404), so there is nothing to deliver. Check for it with errors.Is. That
// error wraps the API's *NotFoundError: errors.As and errors.AsType with *NotFoundError or *APIError match it, though a
// type assertion to *NotFoundError does not, and its Error text is the NotFoundError's, with the server's message
// unchanged. Any other 404, such as a file that cannot be
// downloaded, gives a plain *NotFoundError that does not match ErrNoRecords. Client.DataRequests gives a plain
// *NotFoundError for a request that matched no records too, since the API answers the same 404 once 30 days have
// passed since a request.
var ErrNoRecords = errors.New("coresignal: the Bulk Collect matched no records")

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
	// Hint says what to do next, for a 401, 402, 403 or 429, such as checking the API key or getting more credits.
	// It is empty for any other status. Error prints it after the server's message.
	Hint string
	// CorrelationID is the ID of the request, from the response's x-correlation-id header, or nil when the response
	// has none. Include it when you contact support about this call.
	CorrelationID *string

	text string
}

// Error returns the status code, the server's message and the hint. It never contains the API key, even when the
// server's message does.
func (e *APIError) Error() string {
	if e.text != "" {
		return e.text
	}
	return errorText(e.StatusCode, e.Message, e.Hint)
}

func errorText(statusCode int, message, hint string) string {
	text := fmt.Sprintf("coresignal: %d %s", statusCode, message)
	if hint == "" {
		return text
	}
	if !strings.HasSuffix(message, ".") && !strings.HasSuffix(message, "!") && !strings.HasSuffix(message, "?") {
		text += "."
	}
	return text + " Hint: " + hint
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

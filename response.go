package coresignal

import (
	"encoding/json"
	"net/http"
)

// Response is a successful API response: the data the API sent, decoded, plus the facts from its headers.
//
// A header the API did not send gives nil. Data holds the fields its type knows, so a field the API added after this
// version of the SDK is only in Body, which always holds the body exactly as the API sent it. When a value in the body
// has a type that Data cannot hold, such as text where a number was expected, Data leaves that value out, a field
// stays nil and a list skips the item, and the call still succeeds.
type Response[T any] struct {
	// Data is the response body, decoded.
	Data T
	// Body is the response body exactly as the API sent it.
	Body json.RawMessage
	// StatusCode is the HTTP status code.
	StatusCode int
	// Header holds all response headers.
	Header http.Header
	// Attempts is how many times the request was sent, retries included.
	Attempts int
	// CreditsRemaining is the number of credits left on the account after this request.
	CreditsRemaining *int
	// CreditsCharged is the number of credits this request deducted from the account, or nil when the API did not send
	// it. A request that is not charged, such as a search other than a preview, gives nil.
	CreditsCharged *int
	// TotalResults is how many results the query matched in total.
	TotalResults *int
	// TotalPages is how many pages of results the query has in total.
	TotalPages *int
	// NextPageAfter is the cursor to pass as After to get the next page of results, or nil on the last page.
	NextPageAfter *string
	// SnapshotToken is the token that keeps paging on the same snapshot of results.
	SnapshotToken *string
	// CorrelationID is the ID of this request, from the x-correlation-id header, or nil when the API did not send it.
	// Include it when you contact support about this call.
	CorrelationID *string
}

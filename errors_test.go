package coresignal

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestEveryStatusErrorUnwrapsToItsAPIError(t *testing.T) {
	base := APIError{StatusCode: 404, Message: "Company not found"}
	errs := []error{
		&RequestValidationError{base},
		&AuthenticationError{base},
		&PaymentRequiredError{base},
		&NotFoundError{base},
		&RateLimitError{base},
		&ServerError{base},
		&base,
	}
	for _, err := range errs {
		wrapped := fmt.Errorf("collect: %w", err)

		var target *APIError
		viaAs := errors.As(wrapped, &target)
		viaAsType, ok := errors.AsType[*APIError](wrapped)

		if !viaAs || !ok || target != viaAsType || target.Message != "Company not found" {
			t.Fatalf("%T does not unwrap to its APIError", err)
		}
	}
}

func TestAStatusErrorMatchesOnlyItsOwnType(t *testing.T) {
	err := error(&NotFoundError{APIError{StatusCode: 404}})

	if _, ok := errors.AsType[*NotFoundError](err); !ok {
		t.Fatal("a NotFoundError is not a *NotFoundError")
	}
	if _, ok := errors.AsType[*RateLimitError](err); ok {
		t.Fatal("a NotFoundError is a *RateLimitError")
	}
	var server *ServerError
	if errors.As(err, &server) {
		t.Fatal("a NotFoundError is a *ServerError")
	}
}

func TestAnAPIErrorSaysItsStatusAndMessage(t *testing.T) {
	err := &NotFoundError{APIError{StatusCode: 404, Message: "Company not found"}}

	if err.Error() != "coresignal: 404 Company not found" {
		t.Fatalf("got %q", err.Error())
	}
}

func TestAnAPIErrorPrintsItsHintAfterTheMessage(t *testing.T) {
	hint := "Check that the API key passed to the client, or in CORESIGNAL_API_KEY, is valid."
	for message, printed := range map[string]string{
		"Invalid API key":                "coresignal: 401 Invalid API key. Hint: ",
		"No valid API Key was provided.": "coresignal: 401 No valid API Key was provided. Hint: ",
		"Check the key!":                 "coresignal: 401 Check the key! Hint: ",
	} {
		err := &AuthenticationError{APIError{StatusCode: 401, Message: message, Hint: hint}}

		if err.Error() != printed+hint {
			t.Errorf("%q: got %q", message, err.Error())
		}
	}
}

func TestErrorHints(t *testing.T) {
	seconds := func(value float64) *time.Duration {
		wait := time.Duration(value * float64(time.Second))
		return &wait
	}
	rateLimit := "The API limits requests per second per API key. "
	cases := []struct {
		status int
		wait   *time.Duration
		path   string
		want   string
	}{
		{401, nil, "/cdapi/v2/company_multi_source/collect/1", "Check that the API key passed to the client, or in CORESIGNAL_API_KEY, is valid."},
		{402, nil, "/cdapi/v2/company_multi_source/collect/1", "Discuss your credit needs with your account manager or explore available plans in the self-service platform."},
		{402, nil, "/cdapi/v2/data_requests/company_multi_source/es_dsl", "Collect fewer records, with Limit or fewer IDs, or discuss your credit needs with your account manager or explore available plans in the self-service platform."},
		{402, nil, "/asapi/v1/fast", "Add more credits to continue."},
		{403, nil, "/cdapi/v2/company_multi_source/collect/1", "This API key cannot use this service. Check that you use the right team's API key."},
		{404, nil, "/cdapi/v2/company_multi_source/collect/1", ""},
		{500, nil, "/cdapi/v2/company_multi_source/collect/1", ""},
		{429, seconds(1.5), "", rateLimit + "Wait 2 seconds and retry."},
		{429, seconds(0.2), "", rateLimit + "Wait 1 second and retry."},
		{429, seconds(0), "", rateLimit + "Wait and retry later."},
		{429, nil, "", rateLimit + "Wait and retry later."},
	}
	for _, c := range cases {
		if got := errorHint(c.status, c.wait, c.path); got != c.want {
			t.Errorf("%d %v %s: got %q, want %q", c.status, c.wait, c.path, got, c.want)
		}
	}
}

func TestATransportErrorUnwrapsToTheOriginalError(t *testing.T) {
	err := error(&TransportError{Message: "context deadline exceeded", Attempts: 1, Err: context.DeadlineExceeded})

	if !errors.Is(err, context.DeadlineExceeded) || err.Error() != "coresignal: context deadline exceeded" {
		t.Fatalf("got %v", err)
	}
}

func TestAnInvalidArgumentWrapsErrInvalidArgument(t *testing.T) {
	err := invalidArgument("max retries must be 0 or greater")

	if !errors.Is(err, ErrInvalidArgument) ||
		err.Error() != "coresignal: invalid argument: max retries must be 0 or greater" {
		t.Fatalf("got %v", err)
	}
}

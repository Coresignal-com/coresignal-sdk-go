package coresignal

import (
	"context"
	"errors"
	"fmt"
	"testing"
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

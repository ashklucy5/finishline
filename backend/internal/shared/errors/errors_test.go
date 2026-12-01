package errors

import (
	stderrors "errors"
	"testing"
)

func TestNewPreservesCodeAndMessage(t *testing.T) {
	got := New(
		CodeInvalidArgument,
		"title is required",
	)

	if got.Code() != CodeInvalidArgument {
		t.Fatalf("unexpected error code: %q", got.Code())
	}

	if got.Message() != "title is required" {
		t.Fatalf("unexpected message: %q", got.Message())
	}

	if got.Error() != "title is required" {
		t.Fatalf("unexpected Error(): %q", got.Error())
	}
}

func TestWrapPreservesCause(t *testing.T) {
	cause := stderrors.New("database unavailable")

	got := Wrap(
		CodeUnavailable,
		"save project",
		cause,
	)

	if !stderrors.Is(got, cause) {
		t.Fatal("wrapped error does not preserve its cause")
	}

	if !IsCode(got, CodeUnavailable) {
		t.Fatal("application error code was not preserved")
	}

	if got.Message() != "save project" {
		t.Fatalf("unexpected message: %q", got.Message())
	}
}

func TestCodeOfFindsWrappedApplicationError(t *testing.T) {
	applicationError := New(
		CodeConflict,
		"revision conflict",
	)

	wrapped := stderrors.Join(
		stderrors.New("outer failure"),
		applicationError,
	)

	code, ok := CodeOf(wrapped)

	if !ok {
		t.Fatal("CodeOf did not find application error")
	}

	if code != CodeConflict {
		t.Fatalf("got %q, want %q", code, CodeConflict)
	}
}

func TestCodeOfUnknownError(t *testing.T) {
	code, ok := CodeOf(stderrors.New("unknown"))

	if ok || code != "" {
		t.Fatalf("unexpected result: (%q, %v)", code, ok)
	}
}

func TestNilApplicationErrorMethods(t *testing.T) {
	var applicationError *Error

	if applicationError.Error() != "<nil>" {
		t.Fatal("unexpected nil Error() result")
	}

	if applicationError.Code() != "" {
		t.Fatal("nil error should have an empty code")
	}

	if applicationError.Message() != "" {
		t.Fatal("nil error should have an empty message")
	}

	if applicationError.Unwrap() != nil {
		t.Fatal("nil error should have no cause")
	}
}

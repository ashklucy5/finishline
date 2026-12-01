package errors

import (
	stderrors "errors"
	"strings"
)

// Code identifies a stable, machine-readable application error category.
type Code string

const (
	CodeInvalidArgument    Code = "invalid_argument"
	CodeNotFound           Code = "not_found"
	CodeConflict           Code = "conflict"
	CodeFailedPrecondition Code = "failed_precondition"
	CodeUnauthenticated    Code = "unauthenticated"
	CodePermissionDenied   Code = "permission_denied"
	CodeUnavailable        Code = "unavailable"
	CodeCanceled           Code = "canceled"
	CodeInternal           Code = "internal"
)

// Error carries a stable code and a safe, human-readable message.
// The underlying cause is retained for errors.Is and errors.As.
type Error struct {
	code    Code
	message string
	cause   error
}

// New creates an application error without an underlying cause.
func New(code Code, message string) *Error {
	return &Error{
		code:    code,
		message: strings.TrimSpace(message),
	}
}

// Wrap creates an application error while preserving its cause.
func Wrap(code Code, message string, cause error) *Error {
	return &Error{
		code:    code,
		message: strings.TrimSpace(message),
		cause:   cause,
	}
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}

	if e.message != "" {
		return e.message
	}

	if e.code != "" {
		return string(e.code)
	}

	return "application error"
}

// Unwrap exposes the underlying cause to errors.Is and errors.As.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.cause
}

// Code returns the stable machine-readable error code.
func (e *Error) Code() Code {
	if e == nil {
		return ""
	}

	return e.code
}

// Message returns the application-authored message without the cause.
func (e *Error) Message() string {
	if e == nil {
		return ""
	}

	return e.message
}

// CodeOf finds an application error in an error chain.
func CodeOf(err error) (Code, bool) {
	var applicationError *Error

	if !stderrors.As(err, &applicationError) ||
		applicationError == nil {
		return "", false
	}

	return applicationError.Code(), true
}

// IsCode reports whether an error contains the requested application code.
func IsCode(err error, code Code) bool {
	actual, ok := CodeOf(err)

	return ok && actual == code
}

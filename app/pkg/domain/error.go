package domain

import (
	"fmt"
	"slices"
)

// ErrorCode names the kind of failure a request ended on; the error handler gives each its status.
type ErrorCode string

// The kinds of failure a request can end on.
const (
	ErrorCodeValidation     ErrorCode = "validation"
	ErrorCodeAuthentication ErrorCode = "authentication"
	ErrorCodeAuthorization  ErrorCode = "authorization"
	ErrorCodeNotFound       ErrorCode = "not_found"
	ErrorCodeRateLimit      ErrorCode = "rate_limit"
	ErrorCodeDatabase       ErrorCode = "database"
	ErrorCodeInternal       ErrorCode = "internal"
)

// ErrorCodes lists every ErrorCode.
var ErrorCodes = []ErrorCode{
	ErrorCodeValidation,
	ErrorCodeAuthentication,
	ErrorCodeAuthorization,
	ErrorCodeNotFound,
	ErrorCodeRateLimit,
	ErrorCodeDatabase,
	ErrorCodeInternal,
}

// IsValid reports whether c is one of the ErrorCodes.
func (c ErrorCode) IsValid() bool {
	return slices.Contains(ErrorCodes, c)
}

// The sentences a user reads where the cause is none of their business.
const (
	messageRateLimit = "Too many requests. Please wait a moment and try again."
	messageInternal  = "Something went wrong. Please try again."
)

// AppError is the error a handler returns. Message is the sentence its user reads; Err is what caused it, which
// only the log sees.
type AppError struct {
	Code    ErrorCode
	Message string
	Details string
	Err     error
}

// Error returns the error as the log prints it: the message, then its cause.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap returns the error's cause, so that errors.Is and errors.As see through it.
func (e *AppError) Unwrap() error {
	return e.Err
}

// NewValidationError returns the error of a request whose values cannot be taken, with what is wrong with them.
func NewValidationError(message string, details ...string) *AppError {
	e := &AppError{Code: ErrorCodeValidation, Message: message}
	if len(details) > 0 {
		e.Details = details[0]
	}
	return e
}

// NewAuthenticationError returns the error of a request that must sign in first.
func NewAuthenticationError(message string) *AppError {
	return &AppError{Code: ErrorCodeAuthentication, Message: message}
}

// NewAuthorizationError returns the error of a request its sender may not make.
func NewAuthorizationError(message string) *AppError {
	return &AppError{Code: ErrorCodeAuthorization, Message: message}
}

// NewNotFoundError returns the error of a request for something that is not there, named as its user knows it.
func NewNotFoundError(resource string) *AppError {
	return &AppError{Code: ErrorCodeNotFound, Message: fmt.Sprintf("We could not find that %s.", resource)}
}

// NewRateLimitError returns the error of a sender who asked too often.
func NewRateLimitError() *AppError {
	return &AppError{Code: ErrorCodeRateLimit, Message: messageRateLimit}
}

// NewDatabaseError returns the error of a request the database failed; the user reads nothing of the cause.
func NewDatabaseError(err error) *AppError {
	return &AppError{Code: ErrorCodeDatabase, Message: messageInternal, Err: err}
}

// NewInternalError returns the error of a request the program itself failed; the user reads nothing of the cause.
func NewInternalError(err error) *AppError {
	return &AppError{Code: ErrorCodeInternal, Message: messageInternal, Err: err}
}

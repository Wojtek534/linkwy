package domain

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppError_KeepsItsCauseFromTheUser(t *testing.T) {
	cause := errors.New("disk I/O error at /data/linkwy.db")
	tests := []struct {
		name        string
		err         *AppError
		wantCode    ErrorCode
		wantMessage string
		wantError   string
	}{
		{name: "a validation error", err: NewValidationError("Invalid link address", "it has no host"), wantCode: ErrorCodeValidation, wantMessage: "Invalid link address", wantError: "Invalid link address"},
		{name: "a missing object", err: NewNotFoundError("catalog"), wantCode: ErrorCodeNotFound, wantMessage: "We could not find that catalog.", wantError: "We could not find that catalog."},
		{name: "a database failure", err: NewDatabaseError(cause), wantCode: ErrorCodeDatabase, wantMessage: messageInternal, wantError: messageInternal + ": " + cause.Error()},
		{name: "an internal failure", err: NewInternalError(cause), wantCode: ErrorCodeInternal, wantMessage: messageInternal, wantError: messageInternal + ": " + cause.Error()},
		{name: "a rate limit", err: NewRateLimitError(), wantCode: ErrorCodeRateLimit, wantMessage: messageRateLimit, wantError: messageRateLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantCode, tt.err.Code)
			assert.Equal(t, tt.wantMessage, tt.err.Message)
			assert.NotContains(t, tt.err.Message, "linkwy.db")
			assert.Equal(t, tt.wantError, tt.err.Error())
			assert.True(t, tt.err.Code.IsValid())
		})
	}
	require.ErrorIs(t, NewDatabaseError(cause), cause)
	assert.Equal(t, "it has no host", NewValidationError("Invalid link address", "it has no host").Details)
}

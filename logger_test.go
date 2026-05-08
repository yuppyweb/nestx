package smartdb_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/yuppyweb/smartdb"
)

// TestLogger verifies that the Logger interface can be implemented and used without panicking.
type mockDebugLog struct {
	ctx  context.Context
	msg  string
	args []any
}

// mockErrorLog captures error log entries for testing purposes.
type mockErrorLog struct {
	ctx  context.Context
	err  error
	args []any
}

// mockLogger is a simple implementation of the Logger interface that captures log entries for testing.
type mockLogger struct {
	mu       sync.Mutex
	debugLog []mockDebugLog
	errorLog []mockErrorLog
}

// NewMockLogger creates a new instance of mockLogger.
func (m *mockLogger) Debug(ctx context.Context, msg string, args ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.debugLog = append(m.debugLog, mockDebugLog{
		ctx:  ctx,
		msg:  msg,
		args: args,
	})
}

// Error captures error log entries in the mockLogger for later verification.
func (m *mockLogger) Error(ctx context.Context, err error, args ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.errorLog = append(m.errorLog, mockErrorLog{
		ctx:  ctx,
		err:  err,
		args: args,
	})
}

// Ensure mockLogger implements the Logger interface.
var _ smartdb.Logger = (*mockLogger)(nil)

// TestNopLogger verifies that NopLogger implements the Logger interface without panicking.
func TestNopLogger(t *testing.T) {
	t.Parallel()

	log := smartdb.NewNopLogger()
	ctx := context.Background()

	// Test that NopLogger implements the Logger interface without panicking
	log.Debug(ctx, "this is a debug message", smartdb.LogArgs{"key": "value"})
	log.Error(ctx, errors.New("error message"), smartdb.LogArgs{"key": "value"})
}

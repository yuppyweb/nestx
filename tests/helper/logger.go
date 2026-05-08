//go:build integration

// Package helper provides testing utilities and configuration for integration tests.
// This file specifically provides a [Logger] implementation for structured test logging.
package helper

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// Logger provides thread-safe logging for integration tests with support for
// info, error, and print-style log levels. It stores all log messages and
// can output them at the end of test execution.
type Logger struct {
	// store holds all logged messages as strings.
	store []string

	// mu synchronizes access to store and flags.
	mu sync.Mutex

	// debug controls whether to print all logs or only errors.
	debug bool

	// hasErr tracks whether any error has been logged.
	hasErr bool
}

// NewLogger creates a new Logger instance configured with the Debug setting.
// The returned Logger is ready to use for logging test operations.
func NewLogger() *Logger {
	log := new(Logger)
	log.debug = Debug

	return log
}

// Infof logs an informational message formatted with the provided arguments.
// The message is prefixed with a timestamp and "INFO" level indicator.
func (l *Logger) Infof(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	time := time.Now().Format(time.RFC3339)
	msg := fmt.Sprintf(format, args...)
	logMsg := fmt.Sprintf("[%s] INFO: %s\n", time, msg)

	l.store = append(l.store, logMsg)
}

// Errorf logs an error message formatted with the provided arguments and sets the error flag.
// The message is prefixed with a timestamp and "ERROR" level indicator.
// If any error is logged, PrintLogs will fail the test.
func (l *Logger) Errorf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.hasErr = true

	time := time.Now().Format(time.RFC3339)
	msg := fmt.Sprintf(format, args...)
	logMsg := fmt.Sprintf("[%s] ERROR: %s\n", time, msg)

	l.store = append(l.store, logMsg)
}

// Printf logs a message using the Printf format (equivalent to Infof).
func (l *Logger) Printf(format string, args ...any) {
	l.Infof(format, args...)
}

// PrintLogs prints all collected log messages to the test output.
// If any error messages were logged, it fails the test with all collected logs.
// If debug mode is enabled, it prints all logs; otherwise, only errors trigger output.
func (l *Logger) PrintLogs(t *testing.T) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.hasErr {
		t.Fatalf("\n%s", strings.Join(l.store, ""))
	}

	if l.debug {
		fmt.Print(strings.Join(l.store, ""))
	}
}

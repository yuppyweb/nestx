package smartdb_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/yuppyweb/smartdb"
)

// mockGenerator is a simple implementation of the Generator interface for testing purposes.
type mockSQLResult struct{}

// LastInsertId returns a fixed value for testing.
func (m *mockSQLResult) LastInsertId() (int64, error) {
	return 0, nil
}

// RowsAffected returns a fixed value for testing.
func (m *mockSQLResult) RowsAffected() (int64, error) {
	return 0, nil
}

// Ensure mockSQLResult implements the driver.Result interface.
type mockContextDatabaser struct {
	ctx    context.Context
	opts   *sql.TxOptions
	query  string
	args   []any
	sqlTx  *sql.Tx
	result sql.Result
	stmt   *sql.Stmt
	rows   *sql.Rows
	row    *sql.Row
	err    error
}

// BeginTx captures the context and options for testing and returns a mock transaction.
func (m *mockContextDatabaser) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	m.ctx = ctx
	m.opts = opts

	return m.sqlTx, m.err
}

// ExecContext captures the context, query, and arguments for testing and returns a mock result.
func (m *mockContextDatabaser) ExecContext(
	ctx context.Context,
	query string,
	args ...any,
) (sql.Result, error) {
	m.ctx = ctx
	m.query = query
	m.args = args

	return m.result, m.err
}

// PingContext captures the context for testing and returns a mock error if set.
func (m *mockContextDatabaser) PingContext(ctx context.Context) error {
	m.ctx = ctx

	return m.err
}

// PrepareContext captures the context and query for testing and returns a mock statement.
func (m *mockContextDatabaser) PrepareContext(
	ctx context.Context,
	query string,
) (*sql.Stmt, error) {
	m.ctx = ctx
	m.query = query

	return m.stmt, m.err
}

// QueryContext captures the context, query, and arguments for testing and returns mock rows.
func (m *mockContextDatabaser) QueryContext(
	ctx context.Context,
	query string,
	args ...any,
) (*sql.Rows, error) {
	m.ctx = ctx
	m.query = query
	m.args = args

	return m.rows, m.err
}

// QueryRowContext captures the context, query, and arguments for testing and returns a mock row.
func (m *mockContextDatabaser) QueryRowContext(
	ctx context.Context,
	query string,
	args ...any,
) *sql.Row {
	m.ctx = ctx
	m.query = query
	m.args = args

	return m.row
}

// Ensure mockContextDatabaser implements the ContextDatabaser interface.
var _ smartdb.ContextDatabaser = (*mockContextDatabaser)(nil)

// TestNewSmartDB_WithoutDB verifies that creating a SmartDB instance with a nil database returns an error.
func TestNewSmartDB_WithoutDB(t *testing.T) {
	t.Parallel()

	_, err := smartdb.New(nil)
	if err == nil {
		t.Error("expected error when creating SmartDB with nil DB, got nil")
	}

	if !errors.Is(err, smartdb.ErrDatabaseNil) {
		t.Errorf("expected error %v, got %v", smartdb.ErrDatabaseNil, err)
	}
}

// TestNewSmartDB_WithOptions verifies that SmartDB can be created with custom options.
func TestNewSmartDB_WithOptions(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	mockGen := new(mockGenerator)
	mockLog := new(mockLogger)
	txOpts := &sql.TxOptions{
		Isolation: sql.LevelSerializable,
		ReadOnly:  true,
	}

	smartDB, err := smartdb.New(
		mockDB,
		smartdb.WithGenerator(mockGen),
		smartdb.WithLogger(mockLog),
		smartdb.WithTxOptions(txOpts),
	)
	if err != nil {
		t.Errorf("unexpected error creating SmartDB with options: %v", err)
	}

	if smartDB == nil {
		t.Error("expected non-nil SmartDB instance, got nil")
	}
}

// TestNewSmartDB_WithoutLoger verifies that SmartDB can be created without a logger and all methods work.
func TestNewSmartDB_WithoutLoger(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)

	smartDB, err := smartdb.New(mockDB)
	if err != nil {
		t.Errorf("unexpected error creating SmartDB without logger: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	_, _ = smartDB.BeginTx(context.Background(), nil)
	_, _ = smartDB.ExecContext(context.Background(), "SELECT 1")
	_, _ = smartDB.PrepareContext(context.Background(), "SELECT 1")
	_, _ = smartDB.QueryContext(context.Background(), "SELECT 1")
	_, _ = smartDB.BeginContext(context.Background())
	_ = smartDB.QueryRowContext(context.Background(), "SELECT 1")
	_ = smartDB.PingContext(context.Background())
	_ = smartDB.CommitContext(context.Background())
	_ = smartDB.RollbackContext(context.Background())
}

// TestNewSmartDB_WithNilOption verifies that creating a SmartDB with a nil option returns an error.
func TestNewSmartDB_WithNilOption(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)

	_, err := smartdb.New(mockDB, nil)
	if err == nil {
		t.Error("expected error when creating SmartDB with nil option, got nil")
	}

	if !errors.Is(err, smartdb.ErrInvalidOption) {
		t.Errorf("expected error %v, got %v", smartdb.ErrInvalidOption, err)
	}
}

// TestNewSmartDB_WithNilGeneratorOption verifies that creating a SmartDB with a nil generator option returns an error.
func TestNewSmartDB_WithNilGeneratorOption(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)

	_, err := smartdb.New(mockDB, smartdb.WithGenerator(nil))
	if err == nil {
		t.Error("expected error when creating SmartDB with nil generator, got nil")
	}

	if !errors.Is(err, smartdb.ErrNilGenerator) {
		t.Errorf("expected error %v, got %v", smartdb.ErrNilGenerator, err)
	}
}

// TestNewSmartDB_WithNilTxOptionsOption verifies that creating a SmartDB with nil TxOptions returns an error.
func TestNewSmartDB_WithNilTxOptionsOption(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)

	_, err := smartdb.New(mockDB, smartdb.WithTxOptions(nil))
	if err == nil {
		t.Error("expected error when creating SmartDB with nil TxOptions, got nil")
	}

	if !errors.Is(err, smartdb.ErrNilTxOptions) {
		t.Errorf("expected error %v, got %v", smartdb.ErrNilTxOptions, err)
	}
}

// TestNewSmartDB_WithNilLoggerOption verifies that creating a SmartDB with a nil logger option returns an error.
func TestNewSmartDB_WithNilLoggerOption(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)

	_, err := smartdb.New(mockDB, smartdb.WithLogger(nil))
	if err == nil {
		t.Error("expected error when creating SmartDB with nil logger, got nil")
	}

	if !errors.Is(err, smartdb.ErrNilLogger) {
		t.Errorf("expected error %v, got %v", smartdb.ErrNilLogger, err)
	}
}

// TestSmartDB_BeginTx verifies that BeginTx correctly initiates a transaction with optional options.
func TestSmartDB_BeginTx(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		opts *sql.TxOptions
	}{
		{
			name: "default options",
			opts: nil,
		},
		{
			name: "custom options",
			opts: &sql.TxOptions{
				Isolation: sql.LevelSerializable,
				ReadOnly:  true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB := new(mockContextDatabaser)
			log := new(mockLogger)
			ctx := context.WithValue(
				context.Background(),
				&mockTxContextKey{},
				"test-smartdb-begin-tx",
			)

			smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
			if err != nil {
				t.Errorf("unexpected error creating SmartDB: %v", err)
			}

			if smartDB == nil {
				t.Fatal("expected non-nil SmartDB instance, got nil")
			}

			mockDB.sqlTx = new(sql.Tx)

			tx, err := smartDB.BeginTx(ctx, tc.opts)
			if err != nil {
				t.Errorf("unexpected error beginning transaction: %v", err)
			}

			if tx == nil {
				t.Error("expected non-nil transaction, got nil")
			}

			if mockDB.ctx != ctx {
				t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
			}

			if mockDB.opts != tc.opts {
				t.Errorf("expected TxOptions %v, got %v", tc.opts, mockDB.opts)
			}

			if len(log.debugLog) != 1 {
				t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
			}

			if log.debugLog[0].ctx != ctx {
				t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
			}

			if log.debugLog[0].msg != "smartdb: beginning sql transaction" {
				t.Errorf(
					"expected log message 'smartdb: beginning sql transaction', got '%s'",
					log.debugLog[0].msg,
				)
			}

			if len(log.debugLog[0].args) != 1 {
				t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
			}

			arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
			if !ok {
				t.Errorf(
					"expected log argument of type smartdb.LogArgs, got %T",
					log.debugLog[0].args[0],
				)
			}

			if len(arg) != 1 {
				t.Fatalf("expected 1 log argument key-value pair, got %d", len(arg))
			}

			if (arg)["options"] != tc.opts {
				t.Errorf(
					"expected log argument 'options' to be %v, got %v",
					tc.opts,
					(arg)["options"],
				)
			}
		})
	}
}

// TestSmartDB_BeginTx_Error verifies that BeginTx properly handles and wraps errors from the underlying database.
func TestSmartDB_BeginTx_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-begin-tx-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.err = expectedErr

	_, err = smartDB.BeginTx(ctx, nil)
	if err == nil {
		t.Error("expected error beginning transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrBeginSQLTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrBeginSQLTx, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: beginning sql transaction" {
		t.Errorf(
			"expected log message 'smartdb: beginning sql transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 1 {
		t.Fatalf("expected 1 log argument key-value pair, got %d", len(arg))
	}

	if (arg)["options"] != (*sql.TxOptions)(nil) {
		t.Errorf("expected log argument 'options' to be nil, got %v", (arg)["options"])
	}
}

// TestSmartDB_ExecContext verifies that ExecContext properly executes SQL commands with context and arguments.
func TestSmartDB_ExecContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(context.Background(), &mockTxContextKey{}, "test-smartdb-exec-context")

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.result = new(mockSQLResult)

	result, err := smartDB.ExecContext(ctx, "SELECT 1", 5, "arg")
	if err != nil {
		t.Errorf("unexpected error executing query: %v", err)
	}

	if result != mockDB.result {
		t.Errorf("expected result %v, got %v", mockDB.result, result)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if mockDB.query != "SELECT 1" {
		t.Errorf("expected query 'SELECT 1', got '%s'", mockDB.query)
	}

	if len(mockDB.args) != 2 {
		t.Fatalf("expected 2 query arguments, got %d", len(mockDB.args))
	}

	if mockDB.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockDB.args[0])
	}

	if mockDB.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockDB.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: executing query in database" {
		t.Errorf(
			"expected log message 'smartdb: executing query in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Error("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_ExecContext_Error verifies that ExecContext properly handles and logs execution errors.
func TestSmartDB_ExecContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-exec-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.err = expectedErr

	_, err = smartDB.ExecContext(ctx, "SELECT 1", 5, "arg")
	if err == nil {
		t.Error("expected error executing query, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrExecInDB) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrExecInDB, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: executing query in database" {
		t.Errorf(
			"expected log message 'smartdb: executing query in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Error("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_ExecContext_WithTx verifies that ExecContext works correctly when a transaction context is active.
func TestSmartDB_ExecContext_WithTx(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-exec-context-with-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockResult := new(mockSQLResult)
	mockTx := new(mockTx)
	mockTx.result = mockResult

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	result, err := smartDB.ExecContext(ctxWithTx, "SELECT 1", 5, "arg")
	if err != nil {
		t.Errorf("unexpected error executing query with transaction: %v", err)
	}

	if result != mockResult {
		t.Errorf("expected result to be %v, got %v", mockResult, result)
	}

	if mockTx.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, mockTx.ctx)
	}

	if mockTx.query != "SELECT 1" {
		t.Errorf("expected transaction to receive query 'SELECT 1', got '%s'", mockTx.query)
	}

	if len(mockTx.args) != 2 {
		t.Fatalf("expected transaction to receive 2 query arguments, got %d", len(mockTx.args))
	}

	if mockTx.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockTx.args[0])
	}

	if mockTx.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockTx.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: executing query in transaction" {
		t.Errorf(
			"expected log message 'smartdb: executing query in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Errorf("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_ExecContext_WithTxError verifies that ExecContext properly
// handles and logs errors when a transaction context is active.
func TestSmartDB_ExecContext_WithTxError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-exec-context-with-tx-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockTx := new(mockTx)
	mockTx.err = expectedErr

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	_, err = smartDB.ExecContext(ctxWithTx, "SELECT 1", 5, "arg")
	if err == nil {
		t.Error("expected error executing query with transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrExecInTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrExecInTx, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: executing query in transaction" {
		t.Errorf(
			"expected log message 'smartdb: executing query in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Errorf("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_PingContext verifies that PingContext checks the database connection with context.
func TestSmartDB_PingContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(context.Background(), &mockTxContextKey{}, "test-smartdb-ping-context")

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	err = smartDB.PingContext(ctx)
	if err != nil {
		t.Errorf("unexpected error pinging database: %v", err)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: pinging database connection" {
		t.Errorf(
			"expected log message 'smartdb: pinging database connection', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_PingContext_Error verifies that PingContext properly handles and logs connection errors.
func TestSmartDB_PingContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-ping-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.err = expectedErr

	err = smartDB.PingContext(ctx)
	if err == nil {
		t.Error("expected error pinging database, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrPingDB) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrPingDB, err)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: pinging database connection" {
		t.Errorf(
			"expected log message 'smartdb: pinging database connection', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_PrepareContext verifies that PrepareContext prepares a statement with context.
func TestSmartDB_PrepareContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-prepare-context",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockStmt := new(sql.Stmt)
	mockDB.stmt = mockStmt

	stmt, err := smartDB.PrepareContext(ctx, "SELECT 1")
	if err != nil {
		t.Errorf("unexpected error preparing statement: %v", err)
	}

	if stmt != mockStmt {
		t.Errorf("expected statement to be %v, got %v", mockStmt, stmt)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if mockDB.query != "SELECT 1" {
		t.Errorf("expected query 'SELECT 1', got '%s'", mockDB.query)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: preparing statement in database" {
		t.Errorf(
			"expected log message 'smartdb: preparing statement in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 1 {
		t.Fatalf("expected 1 log argument key-value pair, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}
}

// TestSmartDB_PrepareContext_Error verifies that PrepareContext properly handles and logs preparation errors.
func TestSmartDB_PrepareContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-prepare-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.err = expectedErr

	_, err = smartDB.PrepareContext(ctx, "SELECT 1")
	if err == nil {
		t.Error("expected error preparing statement, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrPrepareInDB) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrPrepareInDB, err)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if mockDB.query != "SELECT 1" {
		t.Errorf("expected query 'SELECT 1', got '%s'", mockDB.query)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: preparing statement in database" {
		t.Errorf(
			"expected log message 'smartdb: preparing statement in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 1 {
		t.Fatalf("expected 1 log argument key-value pair, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}
}

// TestSmartDB_PrepareContext_WithTx verifies that PrepareContext works correctly when a transaction context is active.
func TestSmartDB_PrepareContext_WithTx(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-prepare-context-with-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockStmt := new(sql.Stmt)
	mockTx := new(mockTx)
	mockTx.stmt = mockStmt

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	stmt, err := smartDB.PrepareContext(ctxWithTx, "SELECT 1")
	if err != nil {
		t.Errorf("unexpected error preparing statement with transaction: %v", err)
	}

	if stmt != mockStmt {
		t.Errorf("expected statement to be %v, got %v", mockStmt, stmt)
	}

	if mockTx.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, mockTx.ctx)
	}

	if mockTx.query != "SELECT 1" {
		t.Errorf("expected transaction to receive query 'SELECT 1', got '%s'", mockTx.query)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: preparing statement in transaction" {
		t.Errorf(
			"expected log message 'smartdb: preparing statement in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 1 {
		t.Fatalf("expected 1 log argument key-value pair, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}
}

// TestSmartDB_PrepareContext_WithTxError verifies that PrepareContext
// properly handles errors when a transaction context is active.
func TestSmartDB_PrepareContext_WithTxError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-prepare-context-with-tx-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockTx := new(mockTx)
	mockTx.err = expectedErr

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	_, err = smartDB.PrepareContext(ctxWithTx, "SELECT 1")
	if err == nil {
		t.Error("expected error preparing statement with transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrPrepareInTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrPrepareInTx, err)
	}

	if mockTx.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, mockTx.ctx)
	}

	if mockTx.query != "SELECT 1" {
		t.Errorf("expected transaction to receive query 'SELECT 1', got '%s'", mockTx.query)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: preparing statement in transaction" {
		t.Errorf(
			"expected log message 'smartdb: preparing statement in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 1 {
		t.Fatalf("expected 1 log argument key-value pair, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}
}

// TestSmartDB_QueryContext verifies that QueryContext executes a query and retrieves rows with context.
func TestSmartDB_QueryContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-query-context",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockRows := new(sql.Rows)
	mockDB.rows = mockRows

	rows, err := smartDB.QueryContext(ctx, "SELECT 1", 5, "arg")
	if err != nil {
		t.Errorf("unexpected error executing query: %v", err)
	}

	if rows != mockDB.rows {
		t.Errorf("expected rows to be %v, got %v", mockDB.rows, rows)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if mockDB.query != "SELECT 1" {
		t.Errorf("expected query 'SELECT 1', got '%s'", mockDB.query)
	}

	if len(mockDB.args) != 2 {
		t.Fatalf("expected 2 query arguments, got %d", len(mockDB.args))
	}

	if mockDB.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockDB.args[0])
	}

	if mockDB.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockDB.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: querying rows in database" {
		t.Errorf(
			"expected log message 'smartdb: querying rows in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Error("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_QueryContext_Error verifies that QueryContext properly handles and logs query execution errors.
func TestSmartDB_QueryContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-query-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.err = expectedErr

	_, err = smartDB.QueryContext(ctx, "SELECT 1", 5, "arg")
	if err == nil {
		t.Error("expected error executing query, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrQueryInDB) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrQueryInDB, err)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if mockDB.query != "SELECT 1" {
		t.Errorf("expected query 'SELECT 1', got '%s'", mockDB.query)
	}

	if len(mockDB.args) != 2 {
		t.Fatalf("expected 2 query arguments, got %d", len(mockDB.args))
	}

	if mockDB.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockDB.args[0])
	}

	if mockDB.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockDB.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: querying rows in database" {
		t.Errorf(
			"expected log message 'smartdb: querying rows in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Error("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_QueryContext_WithTx verifies that QueryContext works correctly when a transaction context is active.
func TestSmartDB_QueryContext_WithTx(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-query-context-with-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockRows := new(sql.Rows)
	mockTx := new(mockTx)
	mockTx.rows = mockRows

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	rows, err := smartDB.QueryContext(ctxWithTx, "SELECT 1", 5, "arg")
	if err != nil {
		t.Errorf("unexpected error executing query with transaction: %v", err)
	}

	if rows != mockTx.rows {
		t.Errorf("expected rows to be %v, got %v", mockTx.rows, rows)
	}

	if mockTx.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, mockTx.ctx)
	}

	if mockTx.query != "SELECT 1" {
		t.Errorf("expected transaction to receive query 'SELECT 1', got '%s'", mockTx.query)
	}

	if len(mockTx.args) != 2 {
		t.Fatalf("expected transaction to receive 2 query arguments, got %d", len(mockTx.args))
	}

	if mockTx.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockTx.args[0])
	}

	if mockTx.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockTx.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: querying rows in transaction" {
		t.Errorf(
			"expected log message 'smartdb: querying rows in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Errorf("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_QueryContext_WithTxError verifies that QueryContext properly
// handles errors when a transaction context is active.
func TestSmartDB_QueryContext_WithTxError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-query-context-with-tx-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockTx := new(mockTx)
	mockTx.err = expectedErr

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	_, err = smartDB.QueryContext(ctxWithTx, "SELECT 1", 5, "arg")
	if err == nil {
		t.Error("expected error executing query with transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrQueryInTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrQueryInTx, err)
	}

	if mockTx.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, mockTx.ctx)
	}

	if mockTx.query != "SELECT 1" {
		t.Errorf("expected transaction to receive query 'SELECT 1', got '%s'", mockTx.query)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: querying rows in transaction" {
		t.Errorf(
			"expected log message 'smartdb: querying rows in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Errorf("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_QueryRowContext verifies that QueryRowContext executes a query and retrieves a single row with context.
func TestSmartDB_QueryRowContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-queryrow-context",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockRow := new(sql.Row)
	mockDB.row = mockRow

	row := smartDB.QueryRowContext(ctx, "SELECT 1", 5, "arg")
	if row != mockDB.row {
		t.Errorf("expected row to be %v, got %v", mockDB.row, row)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if mockDB.query != "SELECT 1" {
		t.Errorf("expected query 'SELECT 1', got '%s'", mockDB.query)
	}

	if len(mockDB.args) != 2 {
		t.Fatalf("expected 2 query arguments, got %d", len(mockDB.args))
	}

	if mockDB.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockDB.args[0])
	}

	if mockDB.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockDB.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: querying single row in database" {
		t.Errorf(
			"expected log message 'smartdb: querying single row in database', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Errorf("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_QueryRowContext_WithTx verifies that QueryRowContext works
// correctly when a transaction context is active.
func TestSmartDB_QueryRowContext_WithTx(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-queryrow-context-with-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockRow := new(sql.Row)
	mockTx := new(mockTx)
	mockTx.row = mockRow

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(nil, mockTx))

	row := smartDB.QueryRowContext(ctxWithTx, "SELECT 1", 5, "arg")
	if row != mockTx.row {
		t.Errorf("expected row to be %v, got %v", mockTx.row, row)
	}

	if mockTx.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, mockTx.ctx)
	}

	if mockTx.query != "SELECT 1" {
		t.Errorf("expected transaction to receive query 'SELECT 1', got '%s'", mockTx.query)
	}

	if len(mockTx.args) != 2 {
		t.Fatalf("expected transaction to receive 2 query arguments, got %d", len(mockTx.args))
	}

	if mockTx.args[0] != 5 {
		t.Errorf("expected first query argument to be 5, got %v", mockTx.args[0])
	}

	if mockTx.args[1] != "arg" {
		t.Errorf("expected second query argument to be 'arg', got %v", mockTx.args[1])
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: querying single row in transaction" {
		t.Errorf(
			"expected log message 'smartdb: querying single row in transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 1 {
		t.Fatalf("expected 1 log argument, got %d", len(log.debugLog[0].args))
	}

	arg, ok := log.debugLog[0].args[0].(smartdb.LogArgs)
	if !ok {
		t.Errorf("expected log argument of type smartdb.LogArgs, got %T", log.debugLog[0].args[0])
	}

	if len(arg) != 2 {
		t.Fatalf("expected 2 log argument key-value pairs, got %d", len(arg))
	}

	if (arg)["query"] != "SELECT 1" {
		t.Errorf("expected log argument 'query' to be 'SELECT 1', got %v", (arg)["query"])
	}

	if (arg)["args"] == nil {
		t.Errorf("expected log argument 'args' to be non-nil, got nil")
	}

	args, ok := (arg)["args"].([]any)
	if !ok {
		t.Errorf("expected log argument 'args' to be of type []any, got %T", (arg)["args"])
	}

	if len(args) != 2 {
		t.Fatalf("expected log argument 'args' to have 2 elements, got %d", len(args))
	}

	if args[0] != 5 {
		t.Errorf("expected first element of log argument 'args' to be 5, got %v", args[0])
	}

	if args[1] != "arg" {
		t.Errorf("expected second element of log argument 'args' to be 'arg', got %v", args[1])
	}
}

// TestSmartDB_BeginContext verifies that BeginContext starts a new transaction context.
func TestSmartDB_BeginContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-begintx-context",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx := new(sql.Tx)
	mockDB.sqlTx = sqlTx

	beginCtx, err := smartDB.BeginContext(ctx)
	if err != nil {
		t.Errorf("unexpected error beginning transaction: %v", err)
	}

	if beginCtx == nil {
		t.Fatal("expected non-nil transaction context, got nil")
	}

	txCtx, ok := smartdb.TxFromContext(beginCtx)
	if !ok {
		t.Error("expected to retrieve transaction context from context, got nil")
	}

	if txCtx == nil {
		t.Fatal("expected non-nil transaction context, got nil")
	}

	txContext := smartdb.NewTxContext(sqlTx, sqlTx)

	if *txCtx != *txContext {
		t.Errorf("expected transaction context to be %v, got %v", txContext, txCtx)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if len(log.debugLog) != 2 {
		t.Fatalf("expected 2 debug log entries, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: beginning top-level transaction" {
		t.Errorf(
			"expected log message 'smartdb: beginning top-level transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_BeginContext_Error verifies that BeginContext properly handles and logs errors starting a transaction.
func TestSmartDB_BeginContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-begintx-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	mockDB.err = expectedErr

	_, err = smartDB.BeginContext(ctx)
	if err == nil {
		t.Error("expected error beginning transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrBeginCtxTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrBeginCtxTx, err)
	}

	if mockDB.ctx != ctx {
		t.Errorf("expected context %v, got %v", ctx, mockDB.ctx)
	}

	if len(log.debugLog) != 2 {
		t.Fatalf("expected 2 debug log entries, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: beginning top-level transaction" {
		t.Errorf(
			"expected log message 'smartdb: beginning top-level transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_BeginContext_WithTx verifies that BeginContext works correctly
// when called within an existing transaction context.
func TestSmartDB_BeginContext_WithTx(t *testing.T) {
	t.Parallel()

	mockDB, conn := openMockDBConn(t)
	gen := new(mockGenerator)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-begintx-context-with-existing-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log), smartdb.WithGenerator(gen))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx, err := mockDB.BeginTx(ctx, nil)
	if err != nil {
		t.Errorf("unexpected error beginning transaction: %v", err)
	}

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, new(mockTx)))

	savepointName := "test_savepoint1"
	gen.savepointName = savepointName

	beginCtx, err := smartDB.BeginContext(ctxWithTx)
	if err != nil {
		t.Errorf("unexpected error beginning transaction with existing transaction: %v", err)
	}

	if beginCtx == nil {
		t.Fatal("expected non-nil transaction context, got nil")
	}

	txCtx, ok := smartdb.TxFromContext(beginCtx)
	if !ok {
		t.Error("expected to retrieve transaction context from context, got nil")
	}

	if txCtx == nil {
		t.Fatal("expected non-nil transaction context, got nil")
	}

	if conn.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, conn.ctx)
	}

	if conn.query != "SAVEPOINT "+savepointName {
		t.Errorf("expected query to be 'SAVEPOINT %s', got '%s'", savepointName, conn.query)
	}

	if len(conn.args) != 0 {
		t.Fatalf("expected 0 query arguments, got %d", len(conn.args))
	}

	if len(log.debugLog) != 2 {
		t.Fatalf("expected 2 debug log entries, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: beginning nested transaction" {
		t.Errorf(
			"expected log message 'smartdb: beginning nested transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_BeginContext_WithTxSavepointNameError verifies that
// BeginContext properly handles savepoint name generation errors.
func TestSmartDB_BeginContext_WithTxSavepointNameError(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	gen := new(mockGenerator)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-begintx-context-with-existing-tx-name-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log), smartdb.WithGenerator(gen))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx := new(sql.Tx)
	mockTx := new(mockTx)
	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, mockTx))

	expectedErr := errors.New("test error")
	gen.err = expectedErr

	_, err = smartDB.BeginContext(ctxWithTx)
	if err == nil {
		t.Error(
			"expected error beginning transaction with existing transaction and name generation error, got nil",
		)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrSavepointName) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrSavepointName, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: beginning nested transaction" {
		t.Errorf(
			"expected log message 'smartdb: beginning nested transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_BeginContext_WithTxNewSavepointError verifies that
// BeginContext properly handles savepoint creation errors.
func TestSmartDB_BeginContext_WithTxNewSavepointError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB, conn := openMockDBConn(t)
	gen := new(mockGenerator)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-begintx-context-with-existing-tx_newsavepoint-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log), smartdb.WithGenerator(gen))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	conn.err = expectedErr

	sqlTx, err := mockDB.BeginTx(ctx, nil)
	if err != nil {
		t.Errorf("unexpected error beginning transaction: %v", err)
	}

	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, new(mockTx)))

	savepointName := "test_savepoint2"
	gen.savepointName = savepointName

	beginCtx, err := smartDB.BeginContext(ctxWithTx)
	if err == nil {
		t.Error(
			"expected error beginning transaction with existing transaction and new savepoint error, got nil",
		)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrCreateSavepoint) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrCreateSavepoint, err)
	}

	if beginCtx != nil {
		t.Fatal("expected nil transaction context, got non-nil")
	}

	if conn.ctx != ctxWithTx {
		t.Errorf("expected transaction to receive context %v, got %v", ctxWithTx, conn.ctx)
	}

	if conn.query != "SAVEPOINT "+savepointName {
		t.Errorf("expected query to be 'SAVEPOINT %s', got '%s'", savepointName, conn.query)
	}

	if len(conn.args) != 0 {
		t.Fatalf("expected 0 query arguments, got %d", len(conn.args))
	}

	if len(log.debugLog) != 2 {
		t.Fatalf("expected 2 debug log entries, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: beginning nested transaction" {
		t.Errorf(
			"expected log message 'smartdb: beginning nested transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_CommitContext verifies that CommitContext commits the transaction or savepoint in the context.
func TestSmartDB_CommitContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-commit-context",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx := new(sql.Tx)
	mockTx := new(mockTx)
	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, mockTx))

	err = smartDB.CommitContext(ctxWithTx)
	if err != nil {
		t.Errorf("unexpected error committing transaction: %v", err)
	}

	if !mockTx.committed {
		t.Error("expected transaction to be committed, but it was not")
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: committing transaction" {
		t.Errorf(
			"expected log message 'smartdb: committing transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_CommitContext_Error verifies that CommitContext properly handles and logs commit errors.
func TestSmartDB_CommitContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-commit-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx := new(sql.Tx)
	mockTx := new(mockTx)
	mockTx.err = expectedErr
	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, mockTx))

	err = smartDB.CommitContext(ctxWithTx)
	if err == nil {
		t.Error("expected error committing transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrCommitTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrCommitTx, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: committing transaction" {
		t.Errorf(
			"expected log message 'smartdb: committing transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_CommitContext_NoTx verifies that CommitContext handles the case when no transaction is in the context.
func TestSmartDB_CommitContext_NoTx(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-commit-context-no-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	err = smartDB.CommitContext(ctx)
	if err == nil {
		t.Error("expected error committing transaction with no transaction in context, got nil")
	}

	if !errors.Is(err, smartdb.ErrNoTxInContext) {
		t.Errorf("expected error to be %v, got %v", smartdb.ErrNoTxInContext, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: committing transaction" {
		t.Errorf(
			"expected log message 'smartdb: committing transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_RollbackContext verifies that RollbackContext rolls back the transaction or savepoint in the context.
func TestSmartDB_RollbackContext(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-rollback-context",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx := new(sql.Tx)
	mockTx := new(mockTx)
	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, mockTx))

	err = smartDB.RollbackContext(ctxWithTx)
	if err != nil {
		t.Errorf("unexpected error rolling back transaction: %v", err)
	}

	if !mockTx.rolledBack {
		t.Error("expected transaction to be rolled back, but it was not")
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: rolling back transaction" {
		t.Errorf(
			"expected log message 'smartdb: rolling back transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_RollbackContext_Error verifies that RollbackContext properly handles and logs rollback errors.
func TestSmartDB_RollbackContext_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-rollback-context-error",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	sqlTx := new(sql.Tx)
	mockTx := new(mockTx)
	mockTx.err = expectedErr
	ctxWithTx := smartdb.ContextWithTx(ctx, smartdb.NewTxContext(sqlTx, mockTx))

	err = smartDB.RollbackContext(ctxWithTx)
	if err == nil {
		t.Error("expected error rolling back transaction, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !errors.Is(err, smartdb.ErrRollbackTx) {
		t.Errorf("expected error to wrap %v, got %v", smartdb.ErrRollbackTx, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctxWithTx {
		t.Errorf("expected log context %v, got %v", ctxWithTx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: rolling back transaction" {
		t.Errorf(
			"expected log message 'smartdb: rolling back transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// TestSmartDB_RollbackContext_NoTx verifies that RollbackContext handles
// the case when no transaction is in the context.
func TestSmartDB_RollbackContext_NoTx(t *testing.T) {
	t.Parallel()

	mockDB := new(mockContextDatabaser)
	log := new(mockLogger)
	ctx := context.WithValue(
		context.Background(),
		&mockTxContextKey{},
		"test-smartdb-rollback-context-no-tx",
	)

	smartDB, err := smartdb.New(mockDB, smartdb.WithLogger(log))
	if err != nil {
		t.Errorf("unexpected error creating SmartDB: %v", err)
	}

	if smartDB == nil {
		t.Fatal("expected non-nil SmartDB instance, got nil")
	}

	err = smartDB.RollbackContext(ctx)
	if err == nil {
		t.Error("expected error rolling back transaction with no transaction in context, got nil")
	}

	if !errors.Is(err, smartdb.ErrNoTxInContext) {
		t.Errorf("expected error to be %v, got %v", smartdb.ErrNoTxInContext, err)
	}

	if len(log.debugLog) != 1 {
		t.Fatalf("expected 1 debug log entry, got %d", len(log.debugLog))
	}

	if log.debugLog[0].ctx != ctx {
		t.Errorf("expected log context %v, got %v", ctx, log.debugLog[0].ctx)
	}

	if log.debugLog[0].msg != "smartdb: rolling back transaction" {
		t.Errorf(
			"expected log message 'smartdb: rolling back transaction', got '%s'",
			log.debugLog[0].msg,
		)
	}

	if len(log.debugLog[0].args) != 0 {
		t.Fatalf("expected 0 log arguments, got %d", len(log.debugLog[0].args))
	}
}

// mockDriver is a simple implementation of the driver.Driver interface
// that allows us to control the behavior of database connections for testing purposes.
type mockDriver struct {
	pull map[string]driver.Conn
}

// Open retrieves a connection from the pull map based on the provided name.
func (d *mockDriver) Open(name string) (driver.Conn, error) {
	mockDriverMu.Lock()
	defer mockDriverMu.Unlock()

	conn, ok := d.pull[name]
	if !ok {
		return nil, fmt.Errorf("mockDriver: no connection found for name '%s'", name)
	}

	return conn, nil
}

// mockDriverConn is a simple implementation of the driver.Conn interface
// that allows us to control the behavior of database connections for testing purposes.
type mockDriverConn struct {
	ctx    context.Context
	query  string
	args   []any
	result driver.Result
	err    error
}

// Prepare is a no-op for the mock driver connection since we are only testing ExecContext.
func (c *mockDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, nil
}

// Close is a no-op for the mock driver connection since we are not managing any real resources.
func (c *mockDriverConn) Close() error {
	return nil
}

// Begin is a no-op for the mock driver connection since we are not managing real transactions in this test.
func (c *mockDriverConn) Begin() (driver.Tx, error) {
	return nil, nil
}

// ExecContext captures the context, query, and arguments passed to it and returns the predefined result and error.
func (c *mockDriverConn) ExecContext(
	ctx context.Context,
	query string,
	args []driver.NamedValue,
) (driver.Result, error) {
	c.ctx = ctx
	c.query = query
	c.args = make([]any, len(args))

	for i, arg := range args {
		c.args[i] = arg.Value
	}

	return c.result, c.err
}

var (
	// mockDriverOnce ensures that the mock driver is registered with the database/sql package only once.
	mockDriverOnce sync.Once

	// mockDriverConnPull stores mock driver connections for testing purposes.
	mockDriverConnPull map[string]driver.Conn

	// mockDriverMu protects access to the mockDriverConnPull map.
	mockDriverMu sync.Mutex
)

// registerMockDriver registers the mock driver with the database/sql package, ensuring it is only registered once.
func registerMockDriver() {
	mockDriverOnce.Do(func() {
		mockDriverConnPull = make(map[string]driver.Conn)

		mockDriver := &mockDriver{
			pull: mockDriverConnPull,
		}

		sql.Register("mock", mockDriver)
	})
}

// openMockDBConn creates a new sql.DB instance using the mock driver
// and returns it along with the associated mock driver connection for testing purposes.
func openMockDBConn(t *testing.T) (*sql.DB, *mockDriverConn) {
	t.Helper()

	registerMockDriver()

	mockDriverMu.Lock()
	defer mockDriverMu.Unlock()

	connName := fmt.Sprintf("conn-%d", len(mockDriverConnPull))
	driverConn := new(mockDriverConn)

	mockDriverConnPull[connName] = driverConn

	db, err := sql.Open("mock", connName)
	if err != nil {
		t.Fatalf("failed to open mock database: %v", err)
	}

	return db, driverConn
}

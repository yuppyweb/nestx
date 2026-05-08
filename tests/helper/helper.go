//go:build integration

package helper

import (
	"context"
	"database/sql"
	"fmt"
	"io"

	"github.com/testcontainers/testcontainers-go"
)

// ConnectPostgres establishes a connection to a PostgreSQL database using the provided DSN.
// It opens the database connection, pings it to verify connectivity, and returns the *sql.DB instance.
// Returns an error if the connection fails or the database cannot be reached.
func ConnectPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open(PostgresDriver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping PostgreSQL database: %w", err)
	}

	return db, nil
}

// ExecPostgres executes a SQL query in a PostgreSQL container using psql.
// It takes a context, the testcontainers Container, and the SQL query string.
// Returns an error if command execution fails.
func ExecPostgres(ctx context.Context, ctr testcontainers.Container, query string) error {
	cmd := []string{"psql", "-U", PostgresUser, "-d", PostgresDatabase, "-c", query}

	if _, _, err := ctr.Exec(ctx, cmd); err != nil {
		return err
	}

	return nil
}

// QueryPostgres executes a SQL query in a PostgreSQL container and returns the result as a string.
// It uses psql to execute the query and captures the output.
// Returns the query output as a string and any error encountered during execution.
func QueryPostgres(ctx context.Context, ctr testcontainers.Container, query string) (string, error) {
	cmd := []string{"psql", "-U", PostgresUser, "-d", PostgresDatabase, "-c", query}

	_, reader, err := ctr.Exec(ctx, cmd)
	if err != nil {
		return "", err
	}

	bytes, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(bytes), nil
}

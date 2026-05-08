//go:build integration

// Package helper provides testing utilities and configuration for integration tests.
// It includes PostgreSQL connection management and configuration constants used by
// test suites in the smartdb project.
package helper

import (
	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
)

const (
	// Debug controls whether debug logs are printed during test execution.
	Debug = false

	// PostgresDriver specifies the driver name for PostgreSQL connections.
	PostgresDriver = "pgx"

	// PostgresImage specifies the Docker image to use for PostgreSQL containers in integration tests.
	PostgresImage = "postgres:18.3"

	// PostgresDatabase specifies the default database name for test containers.
	PostgresDatabase = "testdb"

	// PostgresUser specifies the default user name for PostgreSQL test containers.
	PostgresUser = "testuser"

	// PostgresPassword specifies the default password for PostgreSQL test containers.
	PostgresPassword = "testpass"
)

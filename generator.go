package smartdb

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"time"
)

const (
	// savepointNameRandLen defines the number of random bytes used in savepoint name generation.
	// 8 bytes (64 bits) of randomness provides a very low probability of collision even in
	// high-concurrency scenarios. This randomness, combined with a timestamp, ensures that
	// savepoint names are unique across concurrent transactions, which is critical for preventing
	// SQL naming conflicts in nested transaction scenarios. The total length of the generated
	// savepoint name is designed to stay within SQL identifier limits while maximizing uniqueness.
	savepointNameRandLen = 8
)

// Generator defines the interface for generating unique savepoint names.
type Generator interface {
	// SavepointName generates a unique savepoint name that conforms to SQL naming conventions
	// and can be used with the SAVEPOINT, RELEASE SAVEPOINT, and ROLLBACK TO SAVEPOINT commands.
	SavepointName() (string, error)
}

// generator generates unique savepoint names for nested transaction management.
// It uses a combination of timestamp and random bytes to create SQL-compliant names
// that prevent conflicts in concurrent savepoint creation scenarios.
type generator struct {
	// reader is the function used to read random bytes. Typically crypto/rand.Read.
	reader func([]byte) (int, error)
}

// NewGenerator creates a new Generator with the specified Reader function for generating random bytes.
// If the Reader is nil, it defaults to crypto/rand.Read.
func NewGenerator(reader func([]byte) (int, error)) Generator {
	if reader == nil {
		reader = rand.Read
	}

	return &generator{
		reader: reader,
	}
}

// SavepointName generates a unique savepoint name that conforms to
// the regex pattern ^[a-zA-Z_][a-zA-Z0-9_]*$ and does not exceed 32 characters.
// The generated name format is: sp<timestamp_hex><random_hex>.
//
// Length guarantee:
// - sp prefix: 2 chars
// - UnixMicro in hex: max 14 chars (at year 4253)
// - uint64 random in hex: 16 chars (max)
// - Total: 2 + 14 + 16 = 32 chars maximum
//
// This ensures SQL compatibility across all major databases without escaping.
// Timestamp + random bytes ensure uniqueness across concurrent savepoint creation,
// which is critical for preventing SQL naming conflicts in nested transactions.
func (g *generator) SavepointName() (string, error) {
	randBytes := make([]byte, savepointNameRandLen)

	if _, err := g.reader(randBytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	randValue := binary.BigEndian.Uint64(randBytes)

	return fmt.Sprintf("sp%x%x", time.Now().UnixMicro(), randValue), nil
}

// Ensure generator implements the Generator interface at compile time.
var _ Generator = (*generator)(nil)

package smartdb

import (
	"database/sql"
	"errors"
)

var (
	ErrNilGenerator = errors.New("generator cannot be nil")
	ErrNilTxOptions = errors.New("transaction options cannot be nil")
	ErrNilLogger    = errors.New("logger cannot be nil")
)

// WithGenerator returns an Option that sets a custom generator for SmartDB.
// If the provided generator is nil, the option does nothing (the default generator is retained).
func WithGenerator(gen Generator) Option {
	return func(s *SmartDB) error {
		if gen == nil {
			return ErrNilGenerator
		}

		s.gen = gen

		return nil
	}
}

// WithTxOptions returns an Option that sets transaction options for top-level transactions
// created by SmartDB. These options are passed to BeginTx when creating new transactions.
func WithTxOptions(opts *sql.TxOptions) Option {
	return func(s *SmartDB) error {
		if opts == nil {
			return ErrNilTxOptions
		}

		s.txOpts = opts

		return nil
	}
}

// WithLogger returns an Option that sets a custom logger for SmartDB.
// If the provided logger is nil, the option does nothing (the default logger is retained).
func WithLogger(log Logger) Option {
	return func(s *SmartDB) error {
		if log == nil {
			return ErrNilLogger
		}

		s.log = log

		return nil
	}
}

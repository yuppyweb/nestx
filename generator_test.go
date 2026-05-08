package smartdb_test

import (
	"errors"
	"testing"

	"github.com/yuppyweb/smartdb"
)

type mockGenerator struct {
	savepointName string
	err           error
}

func (m *mockGenerator) SavepointName() (string, error) {
	return m.savepointName, m.err
}

var _ smartdb.Generator = (*mockGenerator)(nil)

// TestGenerator_SavepointName verifies that the Generator creates unique savepoint names within the 32 character limit.
func TestGenerator_SavepointName(t *testing.T) {
	t.Parallel()

	names := make(map[string]struct{})
	count := 10000

	gen := smartdb.NewGenerator(nil)

	for range count {
		name, err := gen.SavepointName()
		if err != nil {
			t.Fatalf("unexpected error generating savepoint name: %v", err)
		}

		if _, exists := names[name]; exists {
			t.Fatalf("duplicate savepoint name generated: %s", name)
		}

		if len(name) > 32 {
			t.Fatalf("savepoint name exceeds 32 characters: %s", name)
		}

		names[name] = struct{}{}
	}

	if len(names) != count {
		t.Fatalf("expected %d unique names, got %d", count, len(names))
	}
}

// TestGenerator_SavepointName_Error verifies that the Generator properly handles errors from the random source.
func TestGenerator_SavepointName_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("test error")

	gen := smartdb.NewGenerator(func([]byte) (int, error) {
		return 0, expectedErr
	})

	_, err := gen.SavepointName()
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}

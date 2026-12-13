package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2032: stale watcher callbacks must return the established terminal
// ErrNotFound contract without creating or mutating a request.
func TestObservedTerminalMissingClaimIter2032(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	hash := common.HexToHash("0x1234")
	for _, action := range []string{"confirm", "revert"} {
		t.Run(action, func(t *testing.T) {
			var err error
			if action == "confirm" {
				err = s.ConfirmObservedTransaction642(context.Background(), "missing-2032", hash, 1, 21000)
			} else {
				err = s.FailObservedTransaction642(context.Background(), "missing-2032", hash, "reverted")
			}
			if !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected ErrNotFound, got %v", err)
			}
		})
	}
}

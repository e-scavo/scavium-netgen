package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"path/filepath"
	"testing"
)

// Iter2756: a wrong database/claim must not look like a pending ACK.
func TestAck2756MissingClaimIsInconclusiveError(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "missing.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ok, err := s.InspectDurableAck2749(context.Background(), "claim-in-other-db", common.HexToHash("0x1234"))
	if err == nil || ok {
		t.Fatalf("missing claim misclassified as uncommitted: %v %v", ok, err)
	}
}

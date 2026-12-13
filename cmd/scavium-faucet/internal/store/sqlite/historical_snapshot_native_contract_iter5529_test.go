package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A native payout cannot authentically refer to an ERC20 contract. Preserve
// pre-migration native rows that encoded zero either as empty or zero address.
func TestHistorical5529NativeContractContradiction(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "native-contract.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "historical-5529"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at) VALUES(?,'0x1234567890123456789012345678901234567890','123','native','','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		addr  string
		valid bool
	}{
		{"", true},
		{"0x0000000000000000000000000000000000000000", true},
		{"0x1111111111111111111111111111111111111111", false},
		{"not-contract", false},
	} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_address=? WHERE id=?`, tc.addr, id); err != nil {
			t.Fatal(err)
		}
		ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, id)
		if tc.valid {
			if err != nil || ev.TokenAddress != tc.addr {
				t.Fatalf("valid native: %+v, %v", ev, err)
			}
		} else if err == nil {
			t.Fatalf("contradictory native contract %q accepted: %+v", tc.addr, ev)
		}
	}
}

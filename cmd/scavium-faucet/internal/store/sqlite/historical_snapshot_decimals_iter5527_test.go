package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Token decimals are the immutable unit conversion used when the claim was
// created, not an attribute to fetch from today's token configuration.
func TestHistorical5527PersistedDecimalsEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "decimals-evidence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "historical-5527"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_type,token_address,token_decimals,status,created_at,updated_at) VALUES(?, '0x1234567890123456789012345678901234567890','123','asset','erc20','0x1111111111111111111111111111111111111111',18,'queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		decimals int
		valid    bool
	}{
		{0, true}, {18, true}, {255, true}, {-1, false}, {256, false}, {10000, false},
	} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_decimals=? WHERE id=?`, tc.decimals, id); err != nil {
			t.Fatal(err)
		}
		evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, id)
		if tc.valid {
			if err != nil || evidence.AmountWei != "123" {
				t.Fatalf("valid decimals %d: %+v error=%v", tc.decimals, evidence, err)
			}
		} else if err == nil {
			t.Fatalf("corrupt historical decimals %d accepted: %+v", tc.decimals, evidence)
		}
	}
}

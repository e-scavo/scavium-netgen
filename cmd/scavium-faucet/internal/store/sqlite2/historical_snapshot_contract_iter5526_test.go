package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A historical ERC20 payout must identify the contract actually charged at
// request time. Corrupted addresses may never be returned as genuine evidence.
func TestHistorical5526ExplicitContractEvidenceFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "contract-evidence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "historical-5526"
	const contract = "0x1111111111111111111111111111111111111111"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_type,token_address,token_decimals,status,created_at,updated_at) VALUES(?, '0x1234567890123456789012345678901234567890','123','asset','erc20',?,18,'queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, contract); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		kind, addr string
		valid      bool
	}{
		{"erc20", contract, true},
		{"erc20", "", false},
		{"erc20", "0x0000000000000000000000000000000000000000", false},
		{"erc20", "0xnot-a-contract", false},
		{"erc20", "0x111111111111111111111111111111111111111", false},
		{"native", "", true},
		{"", "", true}, // absent premigration token kind is unknown, not ERC20
	} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_type=?,token_address=? WHERE id=?`, tc.kind, tc.addr, id); err != nil {
			t.Fatal(err)
		}
		evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, id)
		if tc.valid {
			if err != nil || evidence.TokenAddress != tc.addr || evidence.TokenType != tc.kind {
				t.Fatalf("valid %q/%q: evidence=%+v error=%v", tc.kind, tc.addr, evidence, err)
			}
		} else if err == nil {
			t.Fatalf("corrupt contract %q/%q accepted: %+v", tc.kind, tc.addr, evidence)
		}
	}
}

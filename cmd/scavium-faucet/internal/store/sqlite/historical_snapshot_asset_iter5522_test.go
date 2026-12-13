package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// PX1.3: request-time asset kind is economic evidence. The report must not
// present a corrupt or unsupported token type as authentic legacy history.
func TestHistorical5522LegacyAssetKindEvidenceFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-asset.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "historical-5522"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, '0x1234567890123456789012345678901234567890','123','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		typ   string
		valid bool
	}{
		{"native", true}, {"erc20", true}, {"", true}, {"erc721", false}, {"Native", false}, {" native ", false},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			// An explicit ERC20 type must be paired with an authentic contract
			// identity; the token-kind test must not seed a contradictory asset.
			contract := ""
			if tc.typ == "erc20" {
				contract = "0x1111111111111111111111111111111111111111"
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_type=?,token_address=? WHERE id=?`, tc.typ, contract, id); err != nil {
				t.Fatalf("fixture mutation: %v", err)
			}
			got, err := s.InspectHistoricalPolicyEvidence3297(ctx, id)
			if tc.valid {
				if err != nil || got.TokenType != tc.typ {
					t.Fatalf("valid historical asset kind %+v err=%v", got, err)
				}
			} else if err == nil {
				t.Fatalf("corrupt historical asset kind %q accepted: %+v", tc.typ, got)
			}
		})
	}
}

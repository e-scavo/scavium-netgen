package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// SQLite's julianday accepts impossible calendar days and date-only strings.
// Recovery must apply the same strict timestamp semantics as Go's durable journal.
func TestSignedTimestamp896RejectsSQLitePermissiveDatesAcrossRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, prepared string
		resolved       any
	}{
		{"impossible resolved calendar day", "2026-02-01T00:00:00Z", "2026-02-30T00:00:00Z"},
		{"date only resolved", "2026-01-01T00:00:00Z", "2026-01-02"},
		{"impossible unresolved calendar day", "2026-02-30T00:00:00Z", nil},
		{"date only unresolved", "2026-01-01", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 896)
			status := "sending"
			if tc.resolved != nil {
				status = "confirmed"
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('timestamp896',?,'1',?,'2026-01-01T00:00:00Z','2026-03-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex(), status); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('timestamp896',?,?,896,?,31337,?,?)`, hash.Hex(), signed, sender.Hex(), tc.prepared, tc.resolved); err != nil {
				t.Fatal(err)
			}
			// Prove this scenario is genuinely accepted by SQLite's permissive parser.
			var accepted int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE julianday(prepared_at) IS NOT NULL AND (resolved_at IS NULL OR julianday(resolved_at) IS NOT NULL)`).Scan(&accepted); err != nil || accepted != 1 {
				t.Fatalf("invalid SQLite fixture: accepted=%d err=%v", accepted, err)
			}
			count := 777
			if _, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count); err == nil || !strings.Contains(err.Error(), "malformed") {
				t.Fatalf("preflight accepted non-RFC3339 timestamp: %v", err)
			}
			if count != 777 {
				t.Fatalf("failure published count: %d", count)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil {
				t.Fatal("count accepted non-RFC3339 timestamp")
			}
			if _, _, err := s.SignedTransactionAttempt(ctx, "timestamp896"); err == nil {
				t.Fatal("lookup accepted non-RFC3339 timestamp")
			}
		})
	}
}

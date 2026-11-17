package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Recovery preflight must never return a clean inventory when historical
// signed evidence has impossible timestamps, including resolved history.
func TestRecoveryPreflight895RejectsMalformedHistoricalTimestamps(t *testing.T) {
	for _, tc := range []struct {
		name, status, prepared string
		resolved               any
		expected               string
	}{
		{"resolved invalid date", "confirmed", "2026-01-01T00:00:00Z", "invalid", "malformed resolution"},
		{"resolved before preparation", "confirmed", "2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z", "malformed resolution"},
		{"unresolved invalid preparation", "sending", "invalid", nil, "malformed unresolved preparation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 95)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('timestamp895',?,'1',?,'2026-01-01T00:00:00Z','2026-01-03T00:00:00Z')`, common.HexToAddress("0x1234").Hex(), tc.status); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('timestamp895',?,?,95,?,31337,?,?)`, hash.Hex(), signed, sender.Hex(), tc.prepared, tc.resolved); err != nil {
				t.Fatal(err)
			}
			count := 417
			if _, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count); err == nil || !strings.Contains(err.Error(), tc.expected) {
				t.Fatalf("preflight inventory accepted corrupt timestamp: %v", err)
			}
			if count != 417 {
				t.Fatalf("failed inspection published count: %d", count)
			}
			if err := s.inspectRecoveryPreflightInventory424(ctx); err == nil {
				t.Fatal("preflight accepted corrupt timestamp")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='timestamp895'`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("inspection mutated journal: count=%d err=%v", n, err)
			}
		})
	}
}

// A valid pending payout must not hide a corrupt, already resolved payout.
func TestRecoveryPreflight895RejectsResolvedCorruptionAlongsidePending(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for i, item := range []struct {
		id, status, prepared string
		resolved             any
	}{
		{"historical895", "confirmed", "2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z"},
		{"pending895", "sending", "2026-01-02T00:00:00Z", nil},
	} {
		hash, signed, sender := signedFixture93(t, uint64(96+i))
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1',?,'2026-01-01T00:00:00Z','2026-01-03T00:00:00Z')`, item.id, common.HexToAddress("0x1234").Hex(), item.status); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,?,?)`, item.id, hash.Hex(), signed, 96+i, sender.Hex(), item.prepared, item.resolved); err != nil {
			t.Fatal(err)
		}
	}
	count := 817
	if _, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
		t.Fatalf("accepted corrupted resolved history alongside valid pending: %v", err)
	}
	if count != 817 {
		t.Fatalf("count changed after failure: %d", count)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-03T00:00:00Z' WHERE claim_id='historical895'`); err != nil {
		t.Fatal(err)
	}
	inventory, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
	if err != nil {
		t.Fatalf("valid corrected history rejected: %v", err)
	}
	if len(inventory) != 1 || inventory[0].ClaimID != "pending895" || count != 1 {
		t.Fatalf("wrong corrected inventory: %+v, count=%d", inventory, count)
	}
}

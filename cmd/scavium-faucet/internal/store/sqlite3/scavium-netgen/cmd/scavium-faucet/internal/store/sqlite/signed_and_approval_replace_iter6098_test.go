package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A DELETE trigger does not by itself protect a signed journal from the
// implicit deletion performed by SQLite REPLACE (recursive_triggers=OFF).
func TestSignedJournal6098ReplaceCannotRewriteCommittedIdentity(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "signed.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('signed6098','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('signed6098','0x6098',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA recursive_triggers=OFF`); err != nil {
		t.Fatal(err)
	}
	// Replacing with changed durable signature must not free a consumed claim.
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('signed6098','0x6098-forged',x'FFFF',2,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err == nil {
		t.Fatal("REPLACE overwrote versioned signed journal without firing its DELETE/UPDATE fences")
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='signed6098'`).Scan(&hash); err != nil || hash != "0x6098" {
		t.Fatalf("signed payload damaged hash=%q err=%v", hash, err)
	}
}

// Approval-time evidence must survive REPLACE as well as direct UPDATE/DELETE.
func TestApproval6099ReplaceCannotRewritePolicySnapshot(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c := testClaim("snapshot-replace-6099")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	if _, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}); err != nil || reason != "" {
		t.Fatalf("create: %v %s", err, reason)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA recursive_triggers=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO claim_approval_policy_snapshots_3300 SELECT * FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID); err == nil {
		t.Fatal("REPLACE bypassed immutable approval policy snapshot")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("approval evidence lost count=%d err=%v", n, err)
	}
}

// Replacement of the parent claim may also evade the signed economic fence:
// the FK sees the same id again at statement end, but reserved economics change.
func TestSignedRequest6100ReplaceCannotRewriteJournaledEconomics(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "claim.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('claim6100','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('claim6100','0x6100',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA recursive_triggers=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('claim6100','0x0000000000000000000000000000000000000001','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`); err == nil {
		t.Fatal("REPLACE overwrote economic reservation of signed claim")
	}
	var amount string
	if err := s.db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id='claim6100'`).Scan(&amount); err != nil || amount != "99" {
		t.Fatalf("economic reservation mutated amount=%q err=%v", amount, err)
	}
}

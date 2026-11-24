package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2269: SIGKILL must not make the uncommitted confirmation visible, nor
// allow an ordinary Ack to bypass the successor's active reconciliation lease.
func TestAck2269SIGKILLSuccessorLeaseBlocksAck(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	writer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	owner, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	ctx := context.Background()
	assertPendingWithoutProof320(t, writer, claim)
	if _, err = owner.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := owner.AcquireReconciliationFence(ctx, "ack2269-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = writer.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err = writer.Ack(ctx, claim, evidence); err == nil {
		t.Fatal("Ack bypassed successor lease after SIGKILL")
	}
	assertPendingWithoutProof320(t, writer, claim)
	var unresolved int
	if err = writer.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("journal mutated count=%d err=%v", unresolved, err)
	}
	if err = owner.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
	if err = writer.Ack(ctx, claim, evidence); err != nil {
		t.Fatalf("Ack after release: %v", err)
	}
	var status string
	var resolved sql.NullString
	if err = writer.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = writer.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid {
		t.Fatalf("partial Ack status=%s resolved=%v", status, resolved)
	}
}

// Iter2270: an old lease generation must not release the successor's fence
// after SIGKILL. The Ack must remain blocked until the true successor releases.
func TestAck2270SIGKILLStaleReleaseCannotUnblockAck(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var stale ReconciliationFence
	var expiry string
	if err = s.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&stale.Generation, &stale.Owner, &expiry); err != nil {
		t.Fatal(err)
	}
	stale.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := s.AcquireReconciliationFence(ctx, "ack2270-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, stale); err == nil {
		t.Fatal("stale lease released successor")
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("Ack bypassed successor after stale release")
	}
	assertPendingWithoutProof320(t, s, claim)
	if err = s.ReleaseReconciliationFence(ctx, *winner); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("valid continuation: %v", err)
	}
}

// Iter2271: after a successful Ack of the crash-surviving signed attempt,
// a second Ack must not add another payment or revive the journal.
func TestAck2271SIGKILLDuplicateAckCannotDuplicatePayout(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := s.AcquireReconciliationFence(ctx, "ack2271-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *winner); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err = s.Ack(ctx, claim, evidence); err != nil {
		t.Fatal(err)
	}
	var before int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if before != 1 {
		t.Fatalf("first Ack transactions=%d", before)
	}
	_ = s.Ack(ctx, claim, evidence) // either idempotent or rejected; neither may duplicate a payment
	var after int
	var unresolved int
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if after != 1 || unresolved != 0 || status != "sent" {
		t.Fatalf("duplicate Ack changed payment count=%d unresolved=%d status=%s", after, unresolved, status)
	}
}

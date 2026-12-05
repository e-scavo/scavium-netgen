package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// The legacy generic retry stopped after ~500ms of immediate BUSY failures.
// Here a real SQLite writer remains active beyond the five-second busy timeout.
func TestAcquireBudget6488_15SurvivesWriterBeyondFiveSeconds(t *testing.T) {
	if testing.Short() {
		t.Skip("focal extended SQLite writer contention")
	}
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	writer, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	writerDone := make(chan error, 1)
	go func() {
		time.Sleep(5400 * time.Millisecond)
		_, e := writer.ExecContext(ctx, "ROLLBACK")
		writerDone <- e
	}()
	started := time.Now()
	token, acquireErr := s.acquireReconciliationFenceBounded6488_15(ctx, "preflight-6488-15", 30*time.Second)
	if err := <-writerDone; err != nil {
		t.Fatal(err)
	}
	if acquireErr != nil {
		t.Fatalf("acquire after transient SQLite lock: %v", acquireErr)
	}
	if time.Since(started) < 5*time.Second {
		t.Fatal("writer contention did not cover SQLite timeout")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

func TestAcquireBudget6488_15HeldLeaseIsTerminal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "existing-6488-15", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	second, err := s.acquireReconciliationFenceBounded6488_15(ctx, "contender-6488-15", 30*time.Second)
	if second != nil || err == nil || !strings.Contains(err.Error(), "already held") {
		t.Fatalf("unexpected authority: token=%v err=%v", second, err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("live owner was retried as BUSY")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *first); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
}

func TestAcquireBudget6488_15CanceledDoesNotAcquire(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	token, err := s.acquireReconciliationFenceBounded6488_15(ctx, "canceled-6488-15", time.Second)
	if token != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("token=%v err=%v", token, err)
	}
}

func TestAcquireBudget6488_15BusyDeadlineDoesNotCommit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	writer, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 180*time.Millisecond)
	defer cancel()
	token, err := s.acquireReconciliationFenceBounded6488_15(short, "short-6488-15", time.Second)
	if token != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("token=%v err=%v", token, err)
	}
	if _, err := writer.ExecContext(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	var generation int64
	var owner string
	if err := s.db.QueryRowContext(ctx, "SELECT generation, owner FROM reconciliation_fence WHERE id=1").Scan(&generation, &owner); err != nil {
		t.Fatal(err)
	}
	if generation != 0 || owner != "" {
		t.Fatalf("deadline acquired authority: generation=%d owner=%q", generation, owner)
	}
}

// The renewing preflight (not just the private acquisition helper) must
// survive ordinary SQLite contention, complete its inventory inspection, and
// release its lease without ever submitting a transaction.
func TestRenewingPreflight6488_15SurvivesAcquisitionContention(t *testing.T) {
	if testing.Short() {
		t.Skip("focal extended SQLite writer contention")
	}
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	writer, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	writerDone := make(chan error, 1)
	go func() {
		time.Sleep(5400 * time.Millisecond)
		_, e := writer.ExecContext(ctx, "ROLLBACK")
		writerDone <- e
	}()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	result, preflightErr := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "preflight-contended-6488-15", 30*time.Second, 1)
	if err := <-writerDone; err != nil {
		t.Fatal(err)
	}
	if preflightErr != nil || result.Inspected != 0 || rpc.sends != 0 {
		t.Fatalf("result=%+v err=%v sends=%d", result, preflightErr, rpc.sends)
	}
	// The lease must be released; no leaked worker authority is acceptable.
	lease, err := s.AcquireReconciliationFence(ctx, "post-preflight-6488-15", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
}

// A real incident left sending without a signed journal. Extending the
// acquisition retry must not turn this into payout authorization.
func TestRenewingPreflight6488_15RejectsStrandedSending(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("unknown-broadcast-6488-15")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", claim.ID); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	_, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "stranded-6488-15", 30*time.Second, 1)
	if err == nil || !strings.Contains(err.Error(), "unknown_broadcast_no_journal") {
		t.Fatalf("missing manual review rejection: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted a payout")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", claim.ID).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("stranded claim changed: status=%q err=%v", status, err)
	}
}

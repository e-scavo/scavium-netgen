package faucet

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1551-1553: reproduce the durable gap between claim COMMIT and queue
// transition using an actual SQLite database, including process-style reopen.
// Recovery must never insert a second claim or charge the budget twice.
func TestIter1551PostCommitQueueFailureRecoveredAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "postcommit.db")
	store := openPersistentTestStore(t, path)
	cfg := persistentTestConfig()
	svc := NewPersistentReadServiceWithClock(cfg, store, failingQueueStore{}, store, persistentTestNow)
	svc.SetCampaignStore(store)
	svc.SetClaimIDGenerator(func() (string, error) { return "postcommit-1551", nil })
	ctx := context.Background()
	req := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "postcommit-key-1551"}
	if _, err := svc.CreateClaim(ctx, req); err == nil {
		t.Fatal("expected queue failure after commit")
	}
	claim, err := store.GetClaim(ctx, "postcommit-1551")
	if err != nil || claim.Status != domain.ClaimStatusReceived {
		t.Fatalf("commit state: %v %v", claim.Status, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openPersistentTestStore(t, path)
	defer reopened.Close()
	n, err := reopened.RecoverReceivedClaims(ctx, 10)
	if err != nil || n != 1 {
		t.Fatalf("recover count=%d err=%v", n, err)
	}
	claim, err = reopened.GetClaim(ctx, "postcommit-1551")
	if err != nil || claim.Status != domain.ClaimStatusQueued {
		t.Fatalf("recovered claim: %v %v", claim.Status, err)
	}
	n, err = reopened.RecoverReceivedClaims(ctx, 10)
	if err != nil || n != 0 {
		t.Fatalf("repeated recovery count=%d err=%v", n, err)
	}
	retry := newPersistentTestService(t, reopened, cfg, persistentTestNow().Add(time.Second))
	result, err := retry.CreateClaim(ctx, req)
	if err != nil || result.ID != "postcommit-1551" {
		t.Fatalf("idempotent retry: %+v %v", result, err)
	}
}

func TestIter1552PostCommitIdempotentRetryBeforeRecovery(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	svc := NewPersistentReadServiceWithClock(cfg, store, failingQueueStore{}, store, persistentTestNow)
	svc.SetCampaignStore(store)
	svc.SetClaimIDGenerator(func() (string, error) { return "postcommit-1552", nil })
	req := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "postcommit-key-1552"}
	if _, err := svc.CreateClaim(context.Background(), req); err == nil {
		t.Fatal("expected enqueue failure")
	}
	result, err := svc.CreateClaim(context.Background(), req)
	if err != nil || result.ID != "postcommit-1552" || result.Status != domain.ClaimStatusReceived {
		t.Fatalf("retry %+v %v", result, err)
	}
	n, err := store.RecoverReceivedClaims(context.Background(), 10)
	if err != nil || n != 1 {
		t.Fatalf("recovery count=%d err=%v", n, err)
	}
}

func TestIter1553PostCommitIdempotencyConflictCannotHijackClaim(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	svc := NewPersistentReadServiceWithClock(cfg, store, failingQueueStore{}, store, persistentTestNow)
	svc.SetCampaignStore(store)
	svc.SetClaimIDGenerator(func() (string, error) { return "postcommit-1553", nil })
	req := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "postcommit-key-1553"}
	if _, err := svc.CreateClaim(context.Background(), req); err == nil {
		t.Fatal("expected enqueue failure")
	}
	req.Address = common.HexToAddress("0x0000000000000000000000000000000000000001")
	_, err := svc.CreateClaim(context.Background(), req)
	if !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("conflicting replay: %v", err)
	}
	claim, err := store.GetClaim(context.Background(), "postcommit-1553")
	if err != nil || claim.Address == req.Address || claim.Status != domain.ClaimStatusReceived {
		t.Fatalf("claim mutated: %+v %v", claim, err)
	}
}

// Iter1554: cancellation during enqueue happens after the durable claim COMMIT.
// It must remain recoverable, rather than being treated as a rolled-back claim.
type cancelAfterCommitQueue1554 struct{ cancel context.CancelFunc }

func (q cancelAfterCommitQueue1554) Enqueue(ctx context.Context, _ string) error {
	q.cancel()
	return ctx.Err()
}
func (q cancelAfterCommitQueue1554) DequeueBatch(context.Context, int) ([]domain.Claim, error) {
	return nil, nil
}
func (q cancelAfterCommitQueue1554) Ack(context.Context, string, domain.Transaction) error {
	return nil
}
func (q cancelAfterCommitQueue1554) Fail(context.Context, string, string, int) error { return nil }
func TestIter1554CanceledEnqueueAfterCommitStillRecoverable(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewPersistentReadServiceWithClock(persistentTestConfig(), store, cancelAfterCommitQueue1554{cancel}, store, persistentTestNow)
	svc.SetCampaignStore(store)
	svc.SetClaimIDGenerator(func() (string, error) { return "postcommit-1554", nil })
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "postcommit-key-1554"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled enqueue, got %v", err)
	}
	claim, err := store.GetClaim(context.Background(), "postcommit-1554")
	if err != nil || claim.Status != domain.ClaimStatusReceived {
		t.Fatalf("committed claim: %+v %v", claim, err)
	}
	n, err := store.RecoverReceivedClaims(context.Background(), 10)
	if err != nil || n != 1 {
		t.Fatalf("recover count=%d err=%v", n, err)
	}
	claim, err = store.GetClaim(context.Background(), "postcommit-1554")
	if err != nil || claim.Status != domain.ClaimStatusQueued {
		t.Fatalf("recovered claim: %+v %v", claim, err)
	}
}

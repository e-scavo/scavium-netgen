package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestFailRequiresSendingAndIncrementsOnceIter62(t *testing.T) {
	ctx := context.Background()
	store := openTempStore(t)
	defer store.Close()
	claim := testClaim("fail_guard_iter62")
	claim.Status = domain.ClaimStatusSending
	if _, err := store.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := store.Fail(ctx, claim.ID, "temporary", 2); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued || got.RetryCount != 1 {
		t.Fatalf("first fail: status=%s retries=%d", got.Status, got.RetryCount)
	}
	if err := store.Fail(ctx, claim.ID, "duplicate", 2); err == nil {
		t.Fatal("duplicate fail accepted while queued")
	}
	got, err = store.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.RetryCount != 1 {
		t.Fatalf("duplicate incremented retries: %d", got.RetryCount)
	}
	if _, err := store.db.ExecContext(ctx, `UPDATE requests SET status = ? WHERE id = ?`, string(domain.ClaimStatusSending), claim.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Fail(ctx, claim.ID, "permanent", 2); err != nil {
		t.Fatal(err)
	}
	got, err = store.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusFailed || got.RetryCount != 2 {
		t.Fatalf("final fail: status=%s retries=%d", got.Status, got.RetryCount)
	}
	if err := store.Fail(ctx, claim.ID, "duplicate", 2); err == nil {
		t.Fatal("terminal claim resurrected")
	}
	if err := store.Fail(ctx, "missing_iter62", "missing", 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing claim: %v", err)
	}
}

func TestFailRejectsInvalidRetriesIter62(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	if err := store.Fail(context.Background(), "any", "reason", 0); err == nil {
		t.Fatal("zero max retries accepted")
	}
}

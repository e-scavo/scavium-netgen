package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A corrupt accounting timestamp must not silently erase budget consumption.
func TestAccounting3687RejectsCorruptModernTimestamp(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	claim := testClaim("accounting-corrupt-3687")
	claim.TokenID = "SCV"
	claim.AmountWei = big.NewInt(4)
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaimWithIdempotency(ctx, claim, "accounting-corrupt-key-3687"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"not-a-date", "2026-99-99T99:99:99Z"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET accounting_at_3675=? WHERE id=?`, bad, claim.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil {
			t.Fatalf("invalid timestamp %q accepted", bad)
		}
	}
}

// Storage class is part of the persisted accounting contract, not just parseability.
func TestAccounting3688RejectsNonTextModernTimestamp(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	claim := testClaim("accounting-blob-3688")
	claim.TokenID = "SCV"
	claim.AmountWei = big.NewInt(4)
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaimWithIdempotency(ctx, claim, "accounting-blob-key-3688"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET accounting_at_3675=CAST(? AS BLOB) WHERE id=?`, formatTime(now), claim.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued}); err == nil {
		t.Fatal("BLOB accounting timestamp accepted")
	}
}

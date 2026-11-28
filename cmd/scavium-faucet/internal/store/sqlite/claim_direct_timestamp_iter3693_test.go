package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A direct claim with an omitted creation date must use one captured instant
// for its creation and accounting, without introducing a second clock read.
func TestClaim3693DirectWriterUsesSingleAccountingInstant(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("direct-3693-single-clock")
	claim.TokenID = "native"
	claim.Status = domain.ClaimStatusQueued
	claim.AmountWei = big.NewInt(2)
	claim.CreatedAt = time.Time{}
	claim.UpdatedAt = time.Time{}
	before := time.Now().UTC()
	got, err := s.CreateClaimWithIdempotency(ctx, claim, "direct-3693-key")
	after := time.Now().UTC()
	if err != nil {
		t.Fatal(err)
	}
	var accountingText, creationText string
	if err := s.db.QueryRowContext(ctx, `SELECT accounting_at_3675,created_at FROM requests WHERE id=?`, got.ID).Scan(&accountingText, &creationText); err != nil {
		t.Fatal(err)
	}
	if accountingText != creationText {
		t.Fatalf("direct writer timestamps diverged: accounting=%q creation=%q", accountingText, creationText)
	}
	stamp, err := parseTime(accountingText)
	if err != nil || stamp.Before(before) || stamp.After(after) {
		t.Fatalf("accounting timestamp %q outside [%s,%s]: %v", accountingText, before, after, err)
	}
}

package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A previously imported request may contain the same EVM address without
// EIP-55 checksum casing. It must not disappear from cooldown, claim history,
// or the atomic admission decision for that address.
func TestIter5694MixedCaseLegacyAddressCannotBypassCooldown(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := common.HexToAddress("0xabcdefabcdefabcdefabcdefabcdefabcdefabcd")
	stored := strings.ToLower(addr.Hex())
	if addr.Hex() == stored {
		t.Fatal("fixture must have different checksum case")
	}
	now := time.Now().UTC()
	approved := now.Add(-5 * time.Minute)
	created := now.Add(-48 * time.Hour)
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		"legacy-case-5694", stored, "native", "SCAV", "1", string(domain.ClaimStatusQueued), formatTime(created), formatTime(created))
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`,
		"legacy-case-5694", "", "global", "native", formatTime(approved))
	if err != nil {
		t.Fatal(err)
	}

	last, err := s.LastCooldownApprovalAt(ctx, addr, "native")
	if err != nil || !last.Equal(approved) {
		t.Fatalf("approval casing bypass: %s %v", last, err)
	}
	claim, err := s.LastClaimByAddressAndToken(ctx, addr, "native")
	if err != nil || claim.ID != "legacy-case-5694" {
		t.Fatalf("claim casing bypass: %v %+v", err, claim)
	}
	claim, err = s.LastClaimByAddress(ctx, addr)
	if err != nil || claim.ID != "legacy-case-5694" {
		t.Fatalf("global claim casing bypass: %v %+v", err, claim)
	}
	history, err := s.ListClaimsByAddressPage(ctx, addr, 10, 0)
	if err != nil || len(history) != 1 || history[0].ID != "legacy-case-5694" {
		t.Fatalf("history casing bypass: %v %+v", err, history)
	}

	next := testClaim("next-case-5694")
	next.Address = addr
	next.TokenID = "native"
	next.CreatedAt = now.Add(-time.Second)
	next.UpdatedAt = next.CreatedAt
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	_, _, _, err = s.CreateClaimWithCatalogBudgetAndCooldown(ctx, next, "case-5694", "native", day, day.Add(24*time.Hour), nil, "", nil,
		[]domain.ClaimStatus{domain.ClaimStatusQueued}, true, 3600)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "cooldown") {
		t.Fatalf("atomic writer admitted claim with legacy-case approval: %v", err)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "case-5694"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("denial reserved idempotency key: %v", err)
	}
}

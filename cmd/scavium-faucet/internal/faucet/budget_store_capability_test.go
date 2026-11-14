package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A legacy claim store must never receive a write when a budget cannot be
// enforced atomically. Embedding keeps the test scoped to the write boundary.
type legacyClaimWriter struct {
	domain.ClaimStore
	writes int
}

func (s *legacyClaimWriter) CreateClaim(_ context.Context, claim domain.Claim) (domain.Claim, error) {
	s.writes++
	return claim, nil
}

func TestCampaignEligibilityFailsClosedWithoutAtomicWriter(t *testing.T) {
	writer := &legacyClaimWriter{}
	cfg := persistentTestConfig()
	service := NewPersistentReadServiceWithClock(cfg, writer, nil, nil, persistentTestNow)
	claim := domain.Claim{TokenID: cfg.DefaultToken().ID, CampaignID: "campaign", AmountWei: big.NewInt(10)}
	_, err := service.createClaim(context.Background(), claim, "", big.NewInt(50), "")
	if err == nil || !strings.Contains(err.Error(), "atomic campaign eligibility") {
		t.Fatalf("expected unsupported atomic campaign eligibility, got %v", err)
	}
	if writer.writes != 0 {
		t.Fatalf("wrote %d claims without atomic budget enforcement", writer.writes)
	}
}

// Budget enforcement is a separate capability from campaign eligibility. A
// claim without a campaign identifier can still carry a campaign budget, and
// must fail closed when the store lacks a transactional budget writer.
func TestCampaignBudgetFailsClosedWithoutAtomicWriter(t *testing.T) {
	writer := &legacyClaimWriter{}
	cfg := persistentTestConfig()
	service := NewPersistentReadServiceWithClock(cfg, writer, nil, nil, persistentTestNow)
	claim := domain.Claim{TokenID: cfg.DefaultToken().ID, AmountWei: big.NewInt(10)}
	_, err := service.createClaim(context.Background(), claim, "", big.NewInt(50), "")
	if err == nil || !strings.Contains(err.Error(), "atomic campaign budget") {
		t.Fatalf("expected unsupported atomic campaign budget, got %v", err)
	}
	if writer.writes != 0 {
		t.Fatalf("wrote %d claims without atomic campaign budget enforcement", writer.writes)
	}
}

func TestTokenDailyBudgetFailsClosedWithoutAtomicWriter(t *testing.T) {
	writer := &legacyClaimWriter{}
	cfg := persistentTestConfig()
	cfg.DailyBudgetWei = big.NewInt(50)
	service := NewPersistentReadServiceWithClock(cfg, writer, nil, nil, persistentTestNow)
	claim := domain.Claim{TokenID: cfg.DefaultToken().ID, AmountWei: big.NewInt(10)}
	_, err := service.createClaim(context.Background(), claim, "", nil, "")
	if err == nil || !strings.Contains(err.Error(), "atomic token daily budget") {
		t.Fatalf("expected unsupported atomic daily budget, got %v", err)
	}
	if writer.writes != 0 {
		t.Fatalf("wrote %d claims without atomic budget enforcement", writer.writes)
	}
}

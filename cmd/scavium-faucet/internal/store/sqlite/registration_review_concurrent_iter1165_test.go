package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Concurrent review decisions may not create duplicate token records or
// conflicting audits. Only one terminal decision may commit.
func TestLifecycle1165ConcurrentReviewExactlyOneDecision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-1165", TokenID: "token-1165", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	results := make(chan error, 2)
	for _, decision := range []domain.TokenRegistrationStatus{domain.TokenRegistrationApproved, domain.TokenRegistrationRejected} {
		go func(d domain.TokenRegistrationStatus) {
			defer wg.Done()
			_, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, d, "reviewed", "operator", time.Now().UTC())
			results <- err
		}(decision)
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one terminal decision, got %d", success)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, "SELECT status FROM token_registrations WHERE id=?", reg.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	var audits, tokens int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?", reg.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM faucet_tokens WHERE id=?", reg.TokenID).Scan(&tokens); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || (status == "approved" && tokens != 1) || (status == "rejected" && tokens != 0) {
		t.Fatalf("non-atomic decision status=%s audits=%d tokens=%d", status, audits, tokens)
	}
}

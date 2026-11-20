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

// Two independent Store handles must never commit conflicting terminal
// decisions, even when both callers begin from the same pending registration.
func TestLifecycle1167IndependentConnectionsSingleTerminalReview(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-1167", TokenID: "token-1167", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	results := make(chan error, 2)
	for _, candidate := range []struct {
		store    *Store
		decision domain.TokenRegistrationStatus
	}{{s, domain.TokenRegistrationApproved}, {second, domain.TokenRegistrationRejected}} {
		go func(store *Store, d domain.TokenRegistrationStatus) {
			defer wg.Done()
			<-start
			_, e := store.ReviewTokenRegistrationAtomic(ctx, reg.ID, d, "reviewed", "operator", time.Now().UTC())
			results <- e
		}(candidate.store, candidate.decision)
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for e := range results {
		if e == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("exactly one review must commit across connections: %d", successes)
	}
	var status string
	var audits, tokens int
	if err := second.db.QueryRowContext(ctx, "SELECT status FROM token_registrations WHERE id=?", reg.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := second.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?", reg.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := second.db.QueryRowContext(ctx, "SELECT count(*) FROM faucet_tokens WHERE id=?", reg.TokenID).Scan(&tokens); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || (status == "approved" && tokens != 1) || (status == "rejected" && tokens != 0) {
		t.Fatalf("inconsistent review status=%s audits=%d tokens=%d", status, audits, tokens)
	}
}

package admin

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// Two independent SQLite handles must never approve a pending registration twice.
func TestAdmin4085ConcurrentRegistrationReviewSingleCommit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registration-concurrent.db")
	first, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := storesqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "reg-4085", TokenID: "token-4085", Symbol: "T85", Name: "Token 4085", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := first.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	services := []*SQLiteReadAdminService{NewSQLiteReadAdminService(first), NewSQLiteReadAdminService(second)}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, svc := range services {
		wg.Add(1)
		go func(s *SQLiteReadAdminService) {
			defer wg.Done()
			<-start
			_, e := s.ReviewTokenRegistration(ctx, reg.ID, RegistrationReviewRequest{Status: "approved"}, "operator")
			results <- e
		}(svc)
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one successful review, got %d", success)
	}
	got, err := first.GetTokenRegistration(ctx, reg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.TokenRegistrationApproved {
		t.Fatalf("status = %s", got.Status)
	}
	if _, err := first.GetFaucetToken(ctx, reg.TokenID); err != nil {
		t.Fatalf("approved token absent: %v", err)
	}
	audit, err := first.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range audit {
		if entry.Action == "token_registration_review" && entry.Target == reg.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected one durable review audit, got %d", count)
	}
	// A client retry after the successful commit cannot create another token or audit.
	_, _ = services[0].ReviewTokenRegistration(ctx, reg.ID, RegistrationReviewRequest{Status: "approved"}, "operator")
	audit, err = first.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count = 0
	for _, entry := range audit {
		if entry.Action == "token_registration_review" && entry.Target == reg.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("retry duplicated durable review audit: %d", count)
	}
}

// Competing opposite decisions must leave a single final decision and audit.
func TestAdmin4086ConcurrentApproveRejectSingleDecision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registration-opposite.db")
	first, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := storesqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "reg-4086", TokenID: "token-4086", Symbol: "T86", Name: "Token 4086", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := first.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i, svc := range []*SQLiteReadAdminService{NewSQLiteReadAdminService(first), NewSQLiteReadAdminService(second)} {
		status := "approved"
		if i == 1 {
			status = "rejected"
		}
		wg.Add(1)
		go func(s *SQLiteReadAdminService, decision string) {
			defer wg.Done()
			<-start
			_, e := s.ReviewTokenRegistration(ctx, reg.ID, RegistrationReviewRequest{Status: decision}, "operator")
			results <- e
		}(svc, status)
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected one successful decision, got %d", success)
	}
	got, err := first.GetTokenRegistration(ctx, reg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.TokenRegistrationApproved && got.Status != domain.TokenRegistrationRejected {
		t.Fatalf("unexpected status %s", got.Status)
	}
	_, tokenErr := first.GetFaucetToken(ctx, reg.TokenID)
	if got.Status == domain.TokenRegistrationApproved && tokenErr != nil {
		t.Fatalf("approved without token: %v", tokenErr)
	}
	if got.Status == domain.TokenRegistrationRejected && tokenErr == nil {
		t.Fatal("rejected registration created token")
	}
	audit, err := first.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range audit {
		if entry.Action == "token_registration_review" && entry.Target == reg.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly one review audit, got %d", count)
	}
}

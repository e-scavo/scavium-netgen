package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestRegistration4556ReviewAndReadRejectAliases(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "reg4556", TokenID: "token4556", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{" reg4556", "reg4556 ", " "} {
		if _, err := s.GetTokenRegistration(ctx, id); err == nil {
			t.Fatalf("read alias %q", id)
		}
		if _, err := s.ReviewTokenRegistrationAtomic(ctx, id, domain.TokenRegistrationRejected, "bad", "operator", now); err == nil {
			t.Fatalf("review alias %q", id)
		}
		if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, id, domain.TokenRegistrationRejected, "bad", "operator", now, "key-4556"); err == nil {
			t.Fatalf("keyed review alias %q", id)
		}
	}
	var status string
	if err := s.db.QueryRowContext(ctx, "SELECT status FROM token_registrations WHERE id=?", reg.ID).Scan(&status); err != nil || status != "pending" {
		t.Fatalf("changed status %q %v", status, err)
	}
	var count int
	for _, q := range []string{"SELECT count(*) FROM admin_registration_review_results WHERE request_key='key-4556'", "SELECT count(*) FROM admin_audit_logs WHERE target='reg4556'"} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&count); err != nil || count != 0 {
			t.Fatalf("side effect %s: %d %v", q, count, err)
		}
	}
	if _, err := s.GetTokenRegistration(ctx, reg.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "bad", "operator", now, "key-4556"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, " "+reg.ID, domain.TokenRegistrationRejected, "bad", "operator", now, "key-4556"); err == nil {
		t.Fatal("replay alias accepted")
	}
}

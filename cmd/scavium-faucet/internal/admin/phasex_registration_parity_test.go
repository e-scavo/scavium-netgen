package admin

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate(t *testing.T) {
	s := NewInMemoryAdminService()
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "reg-one", TokenID: "erc20-one", Symbol: "ONE", Name: "One", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), OwnerAddress: common.HexToAddress("0x2222222222222222222222222222222222222222"), AmountWei: big.NewInt(10), Decimals: 18, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreatePendingTokenRegistration(context.Background(), reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreatePendingTokenRegistration(context.Background(), reg); err == nil {
		t.Fatal("duplicate registration accepted")
	}
	listed, err := s.ListTokenRegistrations(context.Background(), "pending", 10, 0)
	if err != nil || len(listed) != 1 {
		t.Fatalf("pending registrations = %v, %v", listed, err)
	}
	if _, err := s.ReviewTokenRegistration(context.Background(), reg.ID, RegistrationReviewRequest{Status: "approved"}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistration(context.Background(), reg.ID, RegistrationReviewRequest{Status: "approved"}, "operator"); err == nil {
		t.Fatal("repeated approval accepted")
	}
	tokens, err := s.ListTokens(context.Background(), true, 10, 0)
	if err != nil || len(tokens) != 1 || tokens[0].OwnerAddress != reg.OwnerAddress {
		t.Fatalf("token ownership: %v %v", tokens, err)
	}
}

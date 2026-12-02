package httpapi

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestWalletRegistration5559ApprovedTokenConflictDoesNotConsumeProof(t *testing.T) {
	read := faucet.NewInMemoryReadService(configDefaults())
	registry := admin.NewInMemoryAdminService()
	_ = NewHandler(Dependencies{ReadService: read, AdminService: registry})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	signed := func(token string) faucet.TokenRegistrationRequest {
		c, e := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
		if e != nil {
			t.Fatal(e)
		}
		sig, e := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
		if e != nil {
			t.Fatal(e)
		}
		return faucet.TokenRegistrationRequest{TokenID: token, Symbol: "REG", Name: "Registration", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), OwnerAddress: owner, Decimals: 18, AmountWei: big.NewInt(100), WalletChallengeID: c.ID, WalletSignature: "0x" + hex.EncodeToString(sig)}
	}
	initial := signed("approved-5559")
	created, err := read.SubmitTokenRegistration(context.Background(), initial)
	if err != nil {
		t.Fatal(err)
	}
	_, err = registry.ReviewTokenRegistration(context.Background(), created.ID, admin.RegistrationReviewRequest{Status: "approved"}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	second := signed("approved-5559")
	_, err = read.SubmitTokenRegistration(context.Background(), second)
	var ce *faucet.ClaimError
	if !errors.As(err, &ce) || ce.Reason != "token_already_exists" {
		t.Fatalf("approved token must be a client rejection, got %v", err)
	}
	// The rejected request can be corrected without another challenge.
	second.TokenID = "corrected-5559"
	if _, err = read.SubmitTokenRegistration(context.Background(), second); err != nil {
		t.Fatalf("retry after correction: %v", err)
	}
	pending, err := registry.ListTokenRegistrations(context.Background(), "pending", 20, 0)
	if err != nil || len(pending) != 1 || pending[0].TokenID != "corrected-5559" {
		t.Fatalf("pending=%+v err=%v", pending, err)
	}
}

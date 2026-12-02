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

func TestWalletRegistration5555DuplicateDoesNotBurnWalletProof(t *testing.T) {
	read := faucet.NewInMemoryReadService(configDefaults())
	registry := admin.NewInMemoryAdminService()
	_ = NewHandler(Dependencies{ReadService: read, AdminService: registry})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	signed := func() (string, string) {
		challenge, e := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
		if e != nil {
			t.Fatal(e)
		}
		signature, e := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if e != nil {
			t.Fatal(e)
		}
		return challenge.ID, "0x" + hex.EncodeToString(signature)
	}
	request := func(tokenID, id, signature string) faucet.TokenRegistrationRequest {
		return faucet.TokenRegistrationRequest{OwnerAddress: owner, TokenID: tokenID, Symbol: "TEST", Name: "Test Token", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), Decimals: 18, AmountWei: big.NewInt(100), WalletChallengeID: id, WalletSignature: signature}
	}
	c1, s1 := signed()
	if _, err = read.SubmitTokenRegistration(context.Background(), request("pending-5555", c1, s1)); err != nil {
		t.Fatalf("initial: %v", err)
	}
	c2, s2 := signed()
	if _, err = read.SubmitTokenRegistration(context.Background(), request("pending-5555", c2, s2)); !errors.Is(err, domain.ErrTokenRegistrationPending) {
		t.Fatalf("duplicate error=%v", err)
	}
	audits, err := registry.RecentAuditLog(context.Background(), 20)
	if err != nil || len(audits) != 1 {
		t.Fatalf("duplicate must not add audit entries: %d %v", len(audits), err)
	}
	// The rejected duplicate must not consume the second authorization; a corrected
	// submission using that same challenge may legitimately enter review.
	if _, err = read.SubmitTokenRegistration(context.Background(), request("corrected-5555", c2, s2)); err != nil {
		t.Fatalf("corrected retry lost wallet proof: %v", err)
	}
	pending, err := registry.ListTokenRegistrations(context.Background(), "pending", 10, 0)
	if err != nil || len(pending) != 2 {
		t.Fatalf("pending=%d err=%v", len(pending), err)
	}
	audits, err = registry.RecentAuditLog(context.Background(), 20)
	if err != nil || len(audits) != 2 {
		t.Fatalf("successful retry audit entries: %d %v", len(audits), err)
	}
}

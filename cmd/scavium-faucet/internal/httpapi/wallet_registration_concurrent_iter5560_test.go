package httpapi

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestWalletRegistration5560ConcurrentDuplicatesKeepRejectedProof(t *testing.T) {
	read := faucet.NewInMemoryReadService(configDefaults())
	registry := admin.NewInMemoryAdminService()
	_ = NewHandler(Dependencies{ReadService: read, AdminService: registry})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	create := func() faucet.TokenRegistrationRequest {
		c, e := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
		if e != nil {
			t.Fatal(e)
		}
		sig, e := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
		if e != nil {
			t.Fatal(e)
		}
		return faucet.TokenRegistrationRequest{TokenID: "raced-5560", Symbol: "REG", Name: "Registration", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), OwnerAddress: owner, Decimals: 18, AmountWei: big.NewInt(100), WalletChallengeID: c.ID, WalletSignature: "0x" + hex.EncodeToString(sig)}
	}
	requests := []faucet.TokenRegistrationRequest{create(), create()}
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = read.SubmitTokenRegistration(context.Background(), requests[i])
		}(i)
	}
	wg.Wait()
	accepted, rejected := 0, -1
	for i, e := range errs {
		if e == nil {
			accepted++
		} else if errors.Is(e, domain.ErrTokenRegistrationPending) {
			rejected = i
		} else {
			t.Fatalf("unexpected result %d: %v", i, e)
		}
	}
	if accepted != 1 || rejected < 0 {
		t.Fatalf("race accepted=%d rejected=%d errs=%v", accepted, rejected, errs)
	}
	pending, err := registry.ListTokenRegistrations(context.Background(), "pending", 20, 0)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending=%d err=%v", len(pending), err)
	}
	audits, err := registry.RecentAuditLog(context.Background(), 20)
	if err != nil || len(audits) != 1 {
		t.Fatalf("audit=%d err=%v", len(audits), err)
	}
	retry := requests[rejected]
	retry.TokenID = "corrected-5560"
	if _, err := read.SubmitTokenRegistration(context.Background(), retry); err != nil {
		t.Fatalf("rejected proof not recoverable: %v", err)
	}
	if _, err := read.SubmitTokenRegistration(context.Background(), retry); !errors.Is(err, faucet.ErrClaimRejected) {
		t.Fatalf("replay=%v", err)
	}
	pending, err = registry.ListTokenRegistrations(context.Background(), "pending", 20, 0)
	if err != nil || len(pending) != 2 {
		t.Fatalf("pending after retry=%d err=%v", len(pending), err)
	}
}

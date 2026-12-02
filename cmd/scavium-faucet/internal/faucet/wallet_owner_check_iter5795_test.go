package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

func TestIter5795OwnerReadOnlyProofCheckPreservesOneUse(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	persistentStore := &ownerProofStore51{}
	for _, tc := range []struct {
		name string
		svc  interface {
			CreateWalletChallenge(context.Context, WalletChallengeRequest) (WalletChallengeResponse, error)
			CheckWalletProof(context.Context, common.Address, string, string) error
			VerifyWalletProof(context.Context, common.Address, string, string) error
		}
	}{
		{"persistent", NewPersistentReadServiceWithClock(config.Config{}, persistentStore, nil, nil, func() time.Time { return time.Now().UTC() })},
		{"memory", NewInMemoryReadService(config.Config{})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			ch, err := tc.svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
			if err != nil {
				t.Fatal(err)
			}
			signature, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
			if err != nil {
				t.Fatal(err)
			}
			sig := "0x" + common.Bytes2Hex(signature)
			for i := 0; i < 3; i++ {
				if err := tc.svc.CheckWalletProof(ctx, addr, ch.ID, sig); err != nil {
					t.Fatalf("read only check %d: %v", i, err)
				}
			}
			if err := tc.svc.CheckWalletProof(ctx, addr, ch.ID, "0x00"); err == nil {
				t.Fatal("invalid signature passed")
			}
			if err := tc.svc.VerifyWalletProof(ctx, addr, ch.ID, sig); err != nil {
				t.Fatalf("proof consumed before mutation: %v", err)
			}
			if err := tc.svc.CheckWalletProof(ctx, addr, ch.ID, sig); !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("consumed proof remained valid: %v", err)
			}
			if err := tc.svc.CheckWalletProof(nil, addr, ch.ID, sig); err == nil {
				t.Fatal("nil context passed")
			}
		})
	}
}

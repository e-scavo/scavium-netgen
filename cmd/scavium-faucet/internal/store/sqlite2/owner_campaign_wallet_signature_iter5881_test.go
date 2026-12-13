package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A second, mathematically valid (r,N-s,v^1) encoding must not become an
// alternate authorization for the same Ethereum personal_sign challenge.
func TestIter5881OwnerWalletRejectsHighSMalleableSignature(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "wallet5881.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pk, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(pk.PublicKey)
	now := time.Now().UTC()
	msg := "wallet authorization 5881"
	_, err = s.CreateWalletChallenge(ctx, domain.WalletChallenge{ID: "signature5881", Address: owner, Nonce: "nonce5881", Message: msg, CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(msg)), pk)
	if err != nil {
		t.Fatal(err)
	}
	malleable := append([]byte(nil), sig...)
	n := crypto.S256().Params().N
	high := new(big.Int).Sub(n, new(big.Int).SetBytes(sig[32:64]))
	high.FillBytes(malleable[32:64])
	malleable[64] ^= 1
	recovered, err := crypto.SigToPub(accounts.TextHash([]byte(msg)), malleable)
	if err != nil || crypto.PubkeyToAddress(*recovered) != owner {
		t.Skip("crypto backend does not accept malleable signature")
	}
	called := false
	err = s.RunOwnerCampaignWalletMutation(ctx, owner, "signature5881", "0x"+common.Bytes2Hex(malleable), func(context.Context) error { called = true; return errors.New("callback should not run") })
	if !errors.Is(err, domain.ErrWalletChallengeInvalid) || called {
		t.Fatalf("high-S signature accepted: err=%v callback=%v", err, called)
	}
	if _, err := s.GetWalletChallenge(ctx, "signature5881", owner, time.Now()); err != nil {
		t.Fatalf("rejected proof consumed challenge: %v", err)
	}
}

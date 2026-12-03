package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestIter5883WalletProofRejectsHighSMalleableSignature(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	svc := NewInMemoryReadService(testConfig())
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	malleable := append([]byte(nil), raw...)
	high := new(big.Int).Sub(crypto.S256().Params().N, new(big.Int).SetBytes(malleable[32:64]))
	high.FillBytes(malleable[32:64])
	malleable[64] ^= 1
	sig := "0x" + common.Bytes2Hex(malleable)
	if err := svc.CheckWalletProof(context.Background(), addr, challenge.ID, sig); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("read-only proof accepted high-S signature: %v", err)
	}
	if err := svc.VerifyWalletProof(context.Background(), addr, challenge.ID, sig); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("consuming proof accepted high-S signature: %v", err)
	}
	good := "0x" + common.Bytes2Hex(raw)
	if err := svc.CheckWalletProof(context.Background(), addr, challenge.ID, good); err != nil {
		t.Fatalf("high-S rejection consumed challenge: %v", err)
	}
	if err := svc.VerifyWalletProof(context.Background(), addr, challenge.ID, good); err != nil {
		t.Fatalf("canonical proof rejected: %v", err)
	}
}

package faucet

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)
 
type walletStageFaultStore6560 struct {
	domain.ClaimStore
	ch                            domain.WalletChallenge
	createErr, getErr, consumeErr error
	consumeCalls                  int
}

func (s *walletStageFaultStore6560) CreateWalletChallenge(context.Context, domain.WalletChallenge) (domain.WalletChallenge, error) {
	if s.createErr != nil {
		return domain.WalletChallenge{}, s.createErr
	}
	return s.ch, nil
}
func (s *walletStageFaultStore6560) GetWalletChallenge(context.Context, string, common.Address, time.Time) (domain.WalletChallenge, error) {
	if s.getErr != nil {
		return domain.WalletChallenge{}, s.getErr
	}
	return s.ch, nil
}
func (s *walletStageFaultStore6560) ConsumeWalletChallenge(context.Context, string, common.Address, time.Time) (domain.WalletChallenge, error) {
	s.consumeCalls++
	if s.consumeErr != nil {
		return domain.WalletChallenge{}, s.consumeErr
	}
	return s.ch, nil
}

func TestWalletStoreStage6560PreservesCauseAndRejectsBadProof(t *testing.T) {
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	ch, err := newWalletChallenge(owner, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	sigBytes, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	signature := "0x" + common.Bytes2Hex(sigBytes)
	root := errors.New("private sqlite details: SECRET")
	store := &walletStageFaultStore6560{ch: ch}
	svc := NewPersistentReadServiceWithClock(config.Config{}, store, nil, nil, time.Now)
	assertStage := func(err error, stage string) {
		t.Helper()
		var st interface{ WalletStoreStage6560() string }
		if !errors.As(err, &st) || st.WalletStoreStage6560() != stage || !errors.Is(err, root) {
			t.Fatalf("stage=%s err=%v", stage, err)
		}
		if strings.Contains(err.Error(), "SECRET") {
			t.Fatal("wrapped err exposes secret")
		}
	}
	store.createErr = root
	_, err = svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: owner})
	assertStage(err, "challenge.create")
	store.createErr = nil
	store.getErr = root
	err = svc.VerifyWalletProof(ctx, owner, ch.ID, signature)
	assertStage(err, "challenge.read")
	if store.consumeCalls != 0 {
		t.Fatal("attempted consumption after failed lookup")
	}
	store.getErr = nil
	store.consumeErr = root
	err = svc.VerifyWalletProof(ctx, owner, ch.ID, signature)
	assertStage(err, "challenge.consume")
	if store.consumeCalls != 1 {
		t.Fatal("expected exactly one attempted consumption")
	}
	// Domain-level invalid challenges remain 401; they must never be treated
	// as infrastructure outages and must not trigger unsafe replay attempts.
	store.getErr = domain.ErrWalletChallengeInvalid
	store.consumeErr = nil
	err = svc.VerifyWalletProof(ctx, owner, ch.ID, signature)
	if !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("invalid proof mapped incorrectly: %v", err)
	}
	var st interface{ WalletStoreStage6560() string }
	if errors.As(err, &st) {
		t.Fatal("invalid proof misclassified as infrastructure")
	}
}

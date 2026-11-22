package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1906: emulate a durable adapter that commits a challenge and then
// observes cancellation. The write must survive, but success must not escape.
type cancelAfterWalletWrite1906 struct {
	domain.ClaimStore
	cancel  context.CancelFunc
	created WalletChallenge
}

func (s *cancelAfterWalletWrite1906) CreateWalletChallenge(_ context.Context, challenge WalletChallenge) (WalletChallenge, error) {
	s.created = challenge
	s.cancel()
	return challenge, nil
}
func (s *cancelAfterWalletWrite1906) GetWalletChallenge(_ context.Context, _ string, _ common.Address, _ time.Time) (WalletChallenge, error) {
	return s.created, nil
}
func (s *cancelAfterWalletWrite1906) ConsumeWalletChallenge(_ context.Context, _ string, _ common.Address, _ time.Time) (WalletChallenge, error) {
	return s.created, nil
}
func TestParity1906WalletCommitCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &cancelAfterWalletWrite1906{cancel: cancel}
	svc := &PersistentReadService{claims: store, now: time.Now}
	response, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: common.HexToAddress("0x0000000000000000000000000000000000001234")})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after commit, got %+v %v", response, err)
	}
	if store.created.ID == "" {
		t.Fatal("committed wallet challenge was lost")
	}
}

package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type commitCancelRegistrationSink struct {
	cancel context.CancelFunc
	saved  []domain.FaucetTokenRegistration
}

func (s *commitCancelRegistrationSink) CreatePendingTokenRegistration(_ context.Context, reg domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	s.saved = append(s.saved, reg)
	s.cancel()
	return reg, nil
}

// The production in-memory sink validates and consumes the proof at the
// registration commit boundary. This test double models that contract.
func (s *commitCancelRegistrationSink) CreatePendingTokenRegistrationWithProof(_ context.Context, reg domain.FaucetTokenRegistration, consume func() error) (domain.FaucetTokenRegistration, error) {
	if err := consume(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	s.saved = append(s.saved, reg)
	s.cancel()
	return reg, nil
}

func TestIter1922InMemoryRegistrationCanceledAfterSinkCommit(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	svc := NewInMemoryReadService(config.Config{})
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sink := &commitCancelRegistrationSink{cancel: cancel}
	svc.SetTokenRegistrationSink(sink)
	req := registrationCancelRequest()
	req.OwnerAddress = owner
	req.WalletChallengeID = challenge.ID
	req.WalletSignature = "0x" + common.Bytes2Hex(sig)
	_, err = svc.SubmitTokenRegistration(ctx, req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after committed sink, got %v", err)
	}
	if len(sink.saved) != 1 || sink.saved[0].TokenID != req.TokenID {
		t.Fatalf("committed registration lost: %+v", sink.saved)
	}
	if err := svc.VerifyWalletProof(context.Background(), owner, challenge.ID, req.WalletSignature); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("challenge replay must be rejected: %v", err)
	}
}

func TestIter1923InMemoryProofCanceledDuringConsumption(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	now := time.Now().UTC()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	svc := NewInMemoryReadServiceWithClock(config.Config{}, func() time.Time {
		calls++
		if calls == 3 {
			cancel()
		}
		return now
	})
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	signature := "0x" + common.Bytes2Hex(sig)
	err = svc.VerifyWalletProof(ctx, owner, challenge.ID, signature)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after consumed challenge, got %v (clock calls %d)", err, calls)
	}
	if err := svc.VerifyWalletProof(context.Background(), owner, challenge.ID, signature); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("consumed proof replay: %v", err)
	}
}

// cancelAfterRegistrationCommitStore delegates to SQLite and cancels only
// after the atomic registration/challenge/audit transaction has returned.
type cancelAfterRegistrationCommitStore struct {
	*sqlite.Store
	cancel    context.CancelFunc
	committed int
}

func (s *cancelAfterRegistrationCommitStore) CreateTokenRegistrationWithChallenge(ctx context.Context, reg domain.FaucetTokenRegistration, audit domain.AdminAuditEntry, now time.Time) (domain.FaucetTokenRegistration, error) {
	created, err := s.Store.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now)
	if err == nil {
		s.committed++
		s.cancel()
	}
	return created, err
}

func TestIter1924PersistentRegistrationCanceledAfterSQLiteCommit(t *testing.T) {
	base := openPersistentTestStore(t, "")
	defer base.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	now := time.Now().UTC()
	svc := newPersistentTestService(t, base, persistentTestConfig(), now)
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wrapped := &cancelAfterRegistrationCommitStore{Store: base, cancel: cancel}
	svc.claims = wrapped
	req := registrationCancelRequest()
	req.OwnerAddress = owner
	req.WalletChallengeID = challenge.ID
	req.WalletSignature = "0x" + common.Bytes2Hex(sig)
	_, err = svc.SubmitTokenRegistration(ctx, req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after SQLite commit, got %v", err)
	}
	if wrapped.committed != 1 {
		t.Fatalf("commits=%d", wrapped.committed)
	}
	if _, err := base.GetWalletChallenge(context.Background(), challenge.ID, owner, now); err == nil {
		t.Fatal("challenge should have been consumed in committed transaction")
	}
}

type cancelAfterProofCommitStore struct {
	*sqlite.Store
	cancel    context.CancelFunc
	committed int
}

func (s *cancelAfterProofCommitStore) ConsumeWalletChallenge(ctx context.Context, id string, address common.Address, now time.Time) (domain.WalletChallenge, error) {
	challenge, err := s.Store.ConsumeWalletChallenge(ctx, id, address, now)
	if err == nil {
		s.committed++
		s.cancel()
	}
	return challenge, err
}

func TestIter1925PersistentProofCanceledAfterSQLiteCommit(t *testing.T) {
	base := openPersistentTestStore(t, "")
	defer base.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	now := time.Now().UTC()
	svc := newPersistentTestService(t, base, persistentTestConfig(), now)
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wrapped := &cancelAfterProofCommitStore{Store: base, cancel: cancel}
	svc.claims = wrapped
	err = svc.VerifyWalletProof(ctx, owner, challenge.ID, "0x"+common.Bytes2Hex(sig))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after consumed proof, got %v", err)
	}
	if wrapped.committed != 1 {
		t.Fatalf("commits=%d", wrapped.committed)
	}
	if _, err := base.GetWalletChallenge(context.Background(), challenge.ID, owner, now); err == nil {
		t.Fatal("committed challenge consumption was lost")
	}
}

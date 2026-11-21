package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func registrationCancelRequest() TokenRegistrationRequest {
	return TokenRegistrationRequest{TokenID: "canceled-token", Symbol: "CXL", Name: "Canceled", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(1), WalletChallengeID: "challenge", WalletSignature: "signature"}
}

func TestIter1545PersistentRegistrationPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := NewPersistentReadService(config.Config{}, nil, nil, nil)
	_, err := svc.SubmitTokenRegistration(ctx, registrationCancelRequest())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled, got %v", err)
	}
}

func TestIter1546PersistentRegistrationClockCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewPersistentReadService(config.Config{}, nil, nil, nil)
	svc.now = func() time.Time { cancel(); return time.Now() }
	_, err := svc.SubmitTokenRegistration(ctx, registrationCancelRequest())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled after clock, got %v", err)
	}
}

// cancelRegistrationStore exercises cancellation at the actual persistence
// boundary while retaining the production SQLite transaction implementation.
type cancelRegistrationStore struct {
	*sqlite.Store
	cancel          context.CancelFunc
	cancelCatalog   bool
	cancelChallenge bool
	writes          int
}

func (s *cancelRegistrationStore) GetFaucetToken(ctx context.Context, id string) (domain.FaucetTokenCatalogEntry, error) {
	v, e := s.Store.GetFaucetToken(ctx, id)
	if s.cancelCatalog {
		s.cancel()
	}
	return v, e
}
func (s *cancelRegistrationStore) GetWalletChallenge(ctx context.Context, id string, owner common.Address, now time.Time) (domain.WalletChallenge, error) {
	v, e := s.Store.GetWalletChallenge(ctx, id, owner, now)
	if s.cancelChallenge {
		s.cancel()
	}
	return v, e
}
func (s *cancelRegistrationStore) CreateTokenRegistrationWithChallenge(ctx context.Context, r domain.FaucetTokenRegistration, a domain.AdminAuditEntry, now time.Time) (domain.FaucetTokenRegistration, error) {
	s.writes++
	return s.Store.CreateTokenRegistrationWithChallenge(ctx, r, a, now)
}
func TestIter1547RegistrationCanceledAfterCatalogNotFound(t *testing.T) {
	base := openPersistentTestStore(t, "")
	defer base.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &cancelRegistrationStore{Store: base, cancel: cancel, cancelCatalog: true}
	svc := newPersistentTestService(t, base, persistentTestConfig(), persistentTestNow())
	svc.claims = store
	_, err := svc.SubmitTokenRegistration(ctx, registrationCancelRequest())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation after not-found, got %v", err)
	}
	if store.writes != 0 {
		t.Fatalf("writes=%d", store.writes)
	}
}
func TestIter1548RegistrationCanceledAfterChallengeLookup(t *testing.T) {
	base := openPersistentTestStore(t, "")
	defer base.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &cancelRegistrationStore{Store: base, cancel: cancel, cancelChallenge: true}
	svc := newPersistentTestService(t, base, persistentTestConfig(), persistentTestNow())
	svc.claims = store
	_, err := svc.SubmitTokenRegistration(ctx, registrationCancelRequest())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation after challenge lookup, got %v", err)
	}
	if store.writes != 0 {
		t.Fatalf("writes=%d", store.writes)
	}
}

func TestIter1549RegistrationCanceledAtFinalClockNoWrite(t *testing.T) {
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
	store := &cancelRegistrationStore{Store: base, cancel: cancel}
	svc.claims = store
	calls := 0
	svc.now = func() time.Time {
		calls++
		if calls == 2 {
			cancel()
		}
		return now
	}
	req := registrationCancelRequest()
	req.OwnerAddress = owner
	req.WalletChallengeID = challenge.ID
	req.WalletSignature = "0x" + common.Bytes2Hex(sig)
	_, err = svc.SubmitTokenRegistration(ctx, req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation at final clock, got %v (clock calls=%d)", err, calls)
	}
	if calls != 2 || store.writes != 0 {
		t.Fatalf("clock calls=%d writes=%d", calls, store.writes)
	}
	// A failed registration must leave the challenge available for a retry.
	if _, err := base.GetWalletChallenge(context.Background(), challenge.ID, owner, now); err != nil {
		t.Fatalf("challenge consumed: %v", err)
	}
}

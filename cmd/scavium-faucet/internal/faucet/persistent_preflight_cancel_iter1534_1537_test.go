package faucet

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

type cancelingCooldownStore struct {
	domain.ClaimStore
	cancel context.CancelFunc
}

func (s cancelingCooldownStore) LastClaimByAddress(ctx context.Context, address common.Address) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{}, domain.ErrNotFound
}

// Iter1534: disabled cooldown must not mask cancellation.
func TestIter1534CooldownCanceledBeforeDisabledCheck(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err := svc.cooldown(ctx, persistentTestAddress())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

type cancelingCaptcha struct{ cancel context.CancelFunc }

func (v cancelingCaptcha) Verify(context.Context, string, string) (domain.CaptchaDecision, error) {
	v.cancel()
	return domain.CaptchaDecision{Passed: true}, nil
}
func TestIter1536CaptchaLateSuccessCanceled(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.SetCaptchaVerifier(cancelingCaptcha{cancel})
	if err := svc.verifyCaptcha(ctx, ClaimRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

type cancelingRisk struct{ cancel context.CancelFunc }

func (v cancelingRisk) Evaluate(context.Context, domain.RiskInput) (domain.RiskDecision, error) {
	v.cancel()
	return domain.RiskDecision{Allowed: true}, nil
}
func TestIter1537RiskLateSuccessCanceled(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.SetRiskEngine(cancelingRisk{cancel})
	if err := svc.evaluateRisk(ctx, ClaimRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

// Iter1535: a missing cooldown row cannot override a cancellation triggered by storage.
func TestIter1535CooldownMissingRowCanceled(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	svc := newPersistentTestService(t, store, cfg, persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.claims = cancelingCooldownStore{ClaimStore: store, cancel: cancel}
	_, _, err := svc.cooldown(ctx, persistentTestAddress())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

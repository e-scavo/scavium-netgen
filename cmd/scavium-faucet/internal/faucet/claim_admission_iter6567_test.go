package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Deliberately narrows away atomic claim and challenge methods from the real
// store, as a wrapper/adapter can do unintentionally in application wiring.
type claimOnlyAdapter6567 struct{ domain.ClaimStore }

func TestIter6567AdmissionRequiresAtomicCapabilityAndKnownPolicy(t *testing.T) {
	store := openPersistentTestStore(t, "")
	t.Cleanup(func() { _ = store.Close() })
	cfg := persistentTestConfig()
	cfg.ClaimAdmissionPolicy = config.ClaimAdmissionWalletProof6567
	svc := NewPersistentReadService(cfg, claimOnlyAdapter6567{store}, store, store)
	if svc.signedClaimCapability6567() {
		t.Fatal("narrow adapter advertised atomic proof")
	}
	public, err := svc.Config(context.Background())
	if err != nil || public.ClaimAdmission.SignedAPIEnabled {
		t.Fatalf("capability config: %+v %v", public.ClaimAdmission, err)
	}
	req := ClaimRequest{Address: persistentTestAddress(), AdmissionMode: "wallet_proof", WalletChallengeID: "synthetic", WalletSignature: "0x00"}
	if _, err := svc.CreateClaim(context.Background(), req); !errors.Is(err, ErrFaucetUnavailable) {
		t.Fatalf("unavailable adapter admitted: %v", err)
	}
	svc = newPersistentTestService(t, store, cfg, persistentTestNow())
	public, err = svc.Config(context.Background())
	if err != nil || !public.ClaimAdmission.SignedAPIEnabled {
		t.Fatalf("SQLite not advertised: %+v %v", public.ClaimAdmission, err)
	}
	cfg.ClaimAdmissionPolicy = "unsafe-future-policy"
	svc = newPersistentTestService(t, store, cfg, persistentTestNow())
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()}); !errors.Is(err, ErrFaucetUnavailable) {
		t.Fatalf("unvalidated policy did not fail closed: %v", err)
	}
	mem := NewInMemoryReadService(cfg)
	if _, err := mem.CreateClaim(context.Background(), req); !errors.Is(err, ErrFaucetUnavailable) {
		t.Fatalf("memory policy unexpectedly admitted: %v", err)
	}
	cfg.ClaimAdmissionPolicy = config.ClaimAdmissionWalletProof6567
	mem = NewInMemoryReadService(cfg)
	public, err = mem.Config(context.Background())
	if err != nil || public.ClaimAdmission.SignedAPIEnabled {
		t.Fatalf("memory advertised unsupported mode: %+v %v", public.ClaimAdmission, err)
	}
	if _, err := mem.CreateClaim(context.Background(), req); !errors.Is(err, ErrFaucetUnavailable) {
		t.Fatalf("memory unsupported mode: %v", err)
	}
}

func TestIter6567AdmissionCancellationAndTransportAreNeverGrants(t *testing.T) {
	cfg := config.Config{ClaimAdmissionPolicy: config.ClaimAdmissionWalletProof6567}
	req := ClaimRequest{Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), AdmissionMode: "wallet_proof"}
	if err := validateClaimAdmission6567(cfg, req, false); !errors.Is(err, ErrFaucetUnavailable) {
		t.Fatal(err)
	}
	req.BrowserRequest = true
	if err := validateClaimAdmission6567(cfg, req, true); !errors.Is(err, ErrClaimRejected) {
		t.Fatal(err)
	}
	store := openPersistentTestStore(t, "")
	t.Cleanup(func() { _ = store.Close() })
	svc := NewPersistentReadServiceWithClock(cfg, store, store, store, time.Now)
	req.BrowserRequest = false
	req.WalletChallengeID, req.WalletSignature = "synthetic", "0x00"
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.verifyClaimAdmission6567(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

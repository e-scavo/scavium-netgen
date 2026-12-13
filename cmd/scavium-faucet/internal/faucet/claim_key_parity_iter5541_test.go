package faucet

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Both public claim backends must reject malformed payout-recovery keys before
// any claim is written. A corrected key remains available for a legitimate claim.
func TestClaim5541ServiceIdempotencyKeyParity(t *testing.T) {
	invalid := []string{"bad,key", "clé", "bad\tkey", strings.Repeat("q", 129)}
	for _, backend := range []string{"memory", "sqlite"} {
		t.Run(backend, func(t *testing.T) {
			for i, key := range invalid {
				t.Run(strings.ReplaceAll(key, "\t", "-tab"), func(t *testing.T) {
					var service ReadService
					var store *sqlite.Store
					if backend == "memory" {
						service = NewInMemoryReadService(testConfig())
					} else {
						var err error
						store, err = testfixture.Open(t, filepath.Join(t.TempDir(), "claim-key.db"))
						if err != nil {
							t.Fatal(err)
						}
						defer store.Close()
						service = NewPersistentReadServiceWithClock(testConfig(), store, store, store, persistentTestNow)
					}
					ctx := context.Background()
					address := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
					request := ClaimRequest{Address: address, TokenID: "native", IdempotencyKey: key}
					_, err := service.CreateClaim(ctx, request)
					if !errors.Is(err, ErrClaimRejected) {
						t.Fatalf("invalid key #%d=%q: err=%v", i, key, err)
					}
					var ce *ClaimError
					if !errors.As(err, &ce) || ce.Reason != "invalid_idempotency_key" {
						t.Fatalf("wrong reason: %v", err)
					}
					if store != nil {
						claims, e := store.ListClaimsByAddress(ctx, address, 10)
						if e != nil || len(claims) != 0 {
							t.Fatalf("invalid key inserted claims=%d err=%v", len(claims), e)
						}
					}
					request.IdempotencyKey = "fixed-key"
					accepted, err := service.CreateClaim(ctx, request)
					if err != nil || accepted.ID == "" {
						t.Fatalf("corrected key rejected: %+v, %v", accepted, err)
					}
					repeat, err := service.CreateClaim(ctx, request)
					if err != nil || repeat.ID != accepted.ID {
						t.Fatalf("replay changed: first=%s replay=%s err=%v", accepted.ID, repeat.ID, err)
					}
				})
			}
		})
	}
}

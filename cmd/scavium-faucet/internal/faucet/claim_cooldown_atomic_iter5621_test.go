package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

// A competing process may commit between the cooldown preflight read and our
// transaction. The writer, not the preflight, must have the last word.
type competingCooldownStore5621 struct {
	*sqlite.Store
	injected         bool
	at               time.Time
	t                *testing.T
	competitor       *sqlite.Store
	switchCooldownTo int
}

func (s *competingCooldownStore5621) LastClaimByAddressAndToken(ctx context.Context, address common.Address, tokenID string) (domain.Claim, error) {
	last, err := s.Store.LastClaimByAddressAndToken(ctx, address, tokenID)
	if errors.Is(err, domain.ErrNotFound) && !s.injected {
		s.injected = true
		if s.switchCooldownTo > 0 {
			if policyErr := s.Store.SetRuntimePolicy(ctx, domain.RuntimePolicy{CooldownSeconds: s.switchCooldownTo}); policyErr != nil {
				s.t.Fatalf("switch policy before competing insert: %v", policyErr)
			}
		}
		writer := s.Store
		if s.competitor != nil {
			writer = s.competitor
		}
		_, injectErr := writer.CreateClaim(ctx, domain.Claim{
			ID: "competing-5621", Address: address, TokenID: tokenID,
			TokenSymbol: "SCAV", TokenType: domain.TokenTypeNative, TokenDecimals: 18,
			AmountWei: big.NewInt(42), Status: domain.ClaimStatusQueued,
			CreatedAt: s.at.Add(-time.Second), UpdatedAt: s.at.Add(-time.Second),
		})
		if injectErr != nil {
			s.t.Fatalf("inject competing claim: %v", injectErr)
		}
	}
	return last, err
}

func TestIter5621SQLiteCooldownRevalidatedAfterCompetingCommit(t *testing.T) {
	ctx := context.Background()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	cfg.DailyBudgetWei = nil // test cooldown without a daily cap
	now := time.Now().UTC()
	svc := newPersistentTestService(t, store, cfg, now)
	svc.rateLimiter = nil
	svc.claims = &competingCooldownStore5621{Store: store, at: now, t: t}
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "race-5621"})
	if !errors.Is(err, ErrCooldownActive) {
		t.Fatalf("writer allowed concurrent cooldown bypass: %v", err)
	}
	if _, err := store.GetClaimByIdempotencyKey(ctx, "race-5621"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rejected claim left idempotency reservation: %v", err)
	}
}

func TestIter5623RuntimeCooldownOverrideRevalidatedAfterCompetingCommit(t *testing.T) {
	ctx := context.Background()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	if err := store.SetRuntimePolicy(ctx, domain.RuntimePolicy{CooldownSeconds: 900}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	svc := newPersistentTestService(t, store, cfg, now)
	svc.rateLimiter = nil
	svc.claims = &competingCooldownStore5621{Store: store, at: now, t: t}
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "policy-5623"})
	if !errors.Is(err, ErrCooldownActive) {
		t.Fatalf("runtime override lost between preflight and writer: %v", err)
	}
	if err := store.ClearRuntimePolicy(ctx); err != nil {
		t.Fatal(err)
	}
	// With the override cleared, the exact denied request must now succeed.
	accepted, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "policy-5623"})
	if err != nil || accepted.ID == "" {
		t.Fatalf("rejected request reserved idempotency key or could not recover: %+v %v", accepted, err)
	}
}

func TestIter5624WalletChallengeSurvivesWriterCooldownRejection(t *testing.T) {
	ctx := context.Background()
	db := openPersistentTestStore(t, "")
	defer db.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	cfg.DailyBudgetWei = nil
	now := time.Now().UTC()
	svc := newPersistentTestService(t, db, cfg, now)
	svc.rateLimiter = nil
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	request := ClaimRequest{Address: addr, IdempotencyKey: "wallet-5624", WalletChallengeID: challenge.ID, WalletSignature: "0x" + hex.EncodeToString(signature)}
	svc.claims = &competingCooldownStore5621{Store: db, at: now, t: t}
	_, err = svc.CreateClaim(ctx, request)
	if !errors.Is(err, ErrCooldownActive) {
		t.Fatalf("wallet path bypassed atomic cooldown: %v", err)
	}
	// The proof and idempotency reservation must remain available, even after
	// a different process inserted the competing claim before our write lock.
	if _, err := db.GetClaimByIdempotencyKey(ctx, request.IdempotencyKey); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("writer reserved rejected wallet request: %v", err)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge.ID, addr, time.Now().UTC()); err != nil {
		t.Fatalf("writer consumed rejected wallet challenge: %v", err)
	}
	retryCfg := cfg
	retryCfg.CooldownSeconds = 0
	retry := newPersistentTestService(t, db, retryCfg, time.Now().UTC())
	retry.rateLimiter = nil
	accepted, err := retry.CreateClaim(ctx, request)
	if err != nil || accepted.ID == "" {
		t.Fatalf("valid replay of rejected wallet proof: %+v %v", accepted, err)
	}
	if _, err := db.GetWalletChallenge(ctx, challenge.ID, addr, time.Now().UTC()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("accepted proof should be one-use: %v", err)
	}
}

func TestIter5627TwoSQLiteConnectionsRespectLockedCooldownAndRuntimeChange(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shared5627.db")
	reader := openPersistentTestStore(t, path)
	defer reader.Close()
	competitor := openPersistentTestStore(t, path)
	defer competitor.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600 // force the preflight read before policy changes
	cfg.DailyBudgetWei = nil
	now := time.Now().UTC()
	svc := newPersistentTestService(t, reader, cfg, now)
	svc.rateLimiter = nil
	svc.claims = &competingCooldownStore5621{Store: reader, competitor: competitor, at: now, t: t, switchCooldownTo: 12}
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "competing-5627"})
	if !errors.Is(err, ErrCooldownActive) {
		t.Fatalf("cross-connection write bypassed latest policy: %v", err)
	}
	var ce *ClaimError
	if !errors.As(err, &ce) || ce.RetryAfterSeconds < 9 || ce.RetryAfterSeconds > 12 {
		t.Fatalf("writer did not enforce in-transaction 12s policy: %+v", ce)
	}
	if _, err := competitor.GetClaimByIdempotencyKey(ctx, "competing-5627"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("denial persisted idempotency reservation on second connection: %v", err)
	}
	if err := reader.ClearRuntimePolicy(ctx); err != nil {
		t.Fatal(err)
	}
	cfg.CooldownSeconds = 0
	retrySvc := newPersistentTestService(t, reader, cfg, time.Now().UTC())
	retrySvc.rateLimiter = nil
	retried, err := retrySvc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "competing-5627"})
	if err != nil || retried.ID == "" {
		t.Fatalf("replay after policy cleared: %+v %v", retried, err)
	}
}

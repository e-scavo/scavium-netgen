package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWalletChallenge1023EntryGuardsAcrossAllOperations(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var nilStore *Store
	now := time.Now().UTC()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	challenge := domain.WalletChallenge{ID: "entry-1023", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	type operation struct {
		name string
		run  func(*Store, context.Context) error
	}
	operations := []operation{
		{"create", func(store *Store, ctx context.Context) error {
			_, err := store.CreateWalletChallenge(ctx, challenge)
			return err
		}},
		{"read", func(store *Store, ctx context.Context) error {
			_, err := store.GetWalletChallenge(ctx, challenge.ID, owner, now)
			return err
		}},
		{"consume", func(store *Store, ctx context.Context) error {
			_, err := store.ConsumeWalletChallenge(ctx, challenge.ID, owner, now)
			return err
		}},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			if err := op.run(nilStore, context.Background()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("nil store: %v", err)
			}
			if err := op.run(s, nil); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("nil context: %v", err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := op.run(s, ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled: %v", err)
			}
		})
	}
	var count int
	if err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM wallet_challenges WHERE id=?", challenge.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid operations wrote %d challenges", count)
	}
	if _, err := s.CreateWalletChallenge(context.Background(), challenge); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetWalletChallenge(context.Background(), challenge.ID, owner, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeWalletChallenge(context.Background(), challenge.ID, owner, now); err != nil {
		t.Fatal(err)
	}
}

func TestConsumeWalletChallenge1023PersistsActualConsumptionTime(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	before := time.Now().UTC()
	ch := domain.WalletChallenge{ID: "actual-clock-1023", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: before, ExpiresAt: before.Add(10 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	// A caller may present a future timestamp inside the expiry window, but
	// must not be able to falsify the durable consumption time.
	got, err := s.ConsumeWalletChallenge(ctx, ch.ID, owner, before.Add(5*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	after := time.Now().UTC()
	if got.ConsumedAt == nil || got.ConsumedAt.Before(before) || got.ConsumedAt.After(after) {
		t.Fatalf("consumption time must be server clock, got %v within [%v,%v]", got.ConsumedAt, before, after)
	}
	var persisted string
	if err := s.db.QueryRowContext(ctx, "SELECT consumed_at FROM wallet_challenges WHERE id=?", ch.ID).Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	recorded, err := parseTime(persisted)
	if err != nil {
		t.Fatal(err)
	}
	if recorded.Before(before) || recorded.After(after) {
		t.Fatalf("persisted consumption timestamp outside server clock: %v", recorded)
	}
}

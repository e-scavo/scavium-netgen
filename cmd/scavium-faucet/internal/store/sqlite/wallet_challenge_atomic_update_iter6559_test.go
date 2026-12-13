package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A reader-then-writer WAL transaction can fail with SQLITE_BUSY_SNAPSHOT even
// when busy_timeout is configured.  The 6559 consumer must wait for an
// independent writer before claiming the challenge, without replay or retry.
func TestIter6559ConsumeWaitsForCompetingSQLiteWriter(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "wallet6559.sqlite")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	challenge := domain.WalletChallenge{ID: "challenge6559-writer", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	if _, err := first.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	conn, err := first.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	locked := true
	defer func() {
		if locked {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	// Write to a separate table to hold the WAL writer reservation.
	if _, err = conn.ExecContext(ctx, "UPDATE wallet_challenges SET nonce=nonce WHERE id=?", challenge.ID); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, e := second.ConsumeWalletChallenge(ctx, challenge.ID, owner, now); done <- e }()
	select {
	case err := <-done:
		t.Fatalf("consumer returned during writer hold: %v", err)
	case <-time.After(65 * time.Millisecond):
	}
	if _, err = conn.ExecContext(ctx, "COMMIT"); err != nil {
		t.Fatal(err)
	}
	locked = false
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("consumer failed after writer released: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("consumer did not finish after lock release")
	}
	if _, err := first.ConsumeWalletChallenge(ctx, challenge.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("replay accepted: %v", err)
	}
}

// Competing requests and independent SQLite handles must never be able to
// consume the same one-use wallet challenge twice.
func TestIter6559OneChallengeOneWinnerAcrossSQLiteHandles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "once6559.sqlite")
	stores := make([]*Store, 3)
	for i := range stores {
		var err error
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	ctx := context.Background()
	owner := common.HexToAddress("0x2222222222222222222222222222222222222222")
	now := time.Now().UTC()
	proof := domain.WalletChallenge{ID: "challenge6559-once", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	if _, err := stores[0].CreateWalletChallenge(ctx, proof); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, len(stores))
	var wg sync.WaitGroup
	for _, s := range stores {
		wg.Add(1)
		go func(store *Store) {
			defer wg.Done()
			_, err := store.ConsumeWalletChallenge(ctx, proof.ID, owner, now)
			results <- err
		}(s)
	}
	wg.Wait()
	close(results)
	success, rejected := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrWalletChallengeInvalid) {
			rejected++
		} else {
			t.Errorf("unexpected failure: %v", err)
		}
	}
	if success != 1 || rejected != 2 {
		t.Fatalf("success=%d rejected=%d", success, rejected)
	}
}

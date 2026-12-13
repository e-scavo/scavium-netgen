package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// A real independent SQLite connection holds WAL's single writer. The 5-second
// production busy timeout is temporarily shortened on this test connection only.
// This produces an actual driver SQLITE_BUSY error without sleeping 5 seconds
// per negative case or modifying production timeout/locking behavior.
func TestIter6560RealBusyOnChallengeCreateAndConsumeThenRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "challenge6560.sqlite")
	writer, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	competitor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer competitor.Close()
	competitor.db.SetMaxOpenConns(1)
	if _, err := competitor.db.Exec("PRAGMA busy_timeout = 180"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	challenge := domain.WalletChallenge{ID: "challenge6560-existing", Address: owner, Nonce: "n", Message: "signed", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(2 * time.Minute)}
	if _, err = writer.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	conn, err := writer.db.Conn(ctx)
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
	if _, err = conn.ExecContext(ctx, "UPDATE wallet_challenges SET nonce=nonce WHERE id=?", challenge.ID); err != nil {
		t.Fatal(err)
	}
	newChallenge := challenge
	newChallenge.ID = "challenge6560-new"
	_, createErr := competitor.CreateWalletChallenge(ctx, newChallenge)
	_, consumeErr := competitor.ConsumeWalletChallenge(ctx, challenge.ID, owner, now)
	for _, testErr := range []error{createErr, consumeErr} {
		if testErr == nil {
			t.Fatal("expected SQLITE_BUSY under writer lock")
		}
		var coded interface{ Code() int }
		if !errors.As(testErr, &coded) || coded.Code()&255 != 5 {
			t.Fatalf("unexpected driver classification %T: %v", testErr, testErr)
		}
	}
	if _, err = conn.ExecContext(ctx, "COMMIT"); err != nil {
		t.Fatal(err)
	}
	locked = false
	if _, err = competitor.CreateWalletChallenge(ctx, newChallenge); err != nil {
		t.Fatalf("create did not recover: %v", err)
	}
	if _, err = competitor.ConsumeWalletChallenge(ctx, challenge.ID, owner, now); err != nil {
		t.Fatalf("consume did not recover: %v", err)
	}
	if _, err = competitor.ConsumeWalletChallenge(ctx, challenge.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("double consumption accepted: %v", err)
	}
}

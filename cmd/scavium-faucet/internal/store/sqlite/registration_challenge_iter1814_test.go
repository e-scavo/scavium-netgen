package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRegistrationChallenge1814OffsetAndReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	west := time.FixedZone("west", -5*3600)
	for _, tc := range []struct {
		id     string
		expiry time.Time
		ok     bool
	}{
		{"registration-valid-1814", now.Add(3 * time.Minute), true},
		{"registration-expired-1814", now.Add(-3 * time.Minute), false},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO wallet_challenges (id,address,nonce,message,expires_at,consumed_at,created_at) VALUES (?,?,?,?,?,NULL,?)`, tc.id, owner.Hex(), "nonce", "signed", tc.expiry.In(west).Format(time.RFC3339Nano), formatTime(now.Add(-time.Hour)))
		if err != nil {
			t.Fatal(err)
		}
		reg := domain.FaucetTokenRegistration{WalletChallengeID: tc.id, OwnerAddress: owner}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		err = consumeRegistrationChallengeTx(ctx, tx, reg, now)
		if tc.ok && err != nil {
			t.Fatalf("valid offset challenge rejected: %v", err)
		}
		if !tc.ok && !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Fatalf("expired challenge accepted: %v", err)
		}
		if tc.ok {
			if err = tx.Commit(); err != nil {
				t.Fatal(err)
			}
			tx, err = s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err = consumeRegistrationChallengeTx(ctx, tx, reg, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("replay accepted: %v", err)
			}
		}
		_ = tx.Rollback()
	}
}

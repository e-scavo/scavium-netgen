package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The registration writer must reject corrupt or not-yet-valid persisted
// challenges, even when the caller supplies a plausible verification time.
func TestChallenge1026RegistrationRejectsFutureCreationAndCorruptNonce(t *testing.T) {
	for _, scenario := range []string{"future-created", "empty-nonce", "empty-message", "caller-after-expiry"} {
		t.Run(scenario, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
			now := time.Now().UTC().Truncate(time.Second)
			created := now.Add(-time.Minute)
			expires := now.Add(time.Minute)
			nonce, message := "nonce", "message"
			caller := now
			switch scenario {
			case "future-created":
				created = now.Add(time.Minute)
				expires = created.Add(time.Minute)
				caller = created.Add(time.Second)
			case "empty-nonce":
				nonce = " "
			case "empty-message":
				message = " "
			case "caller-after-expiry":
				caller = expires.Add(time.Second)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO wallet_challenges (id,address,nonce,message,expires_at,consumed_at,created_at) VALUES (?,?,?,?,?,NULL,?)`, "challenge-1026", owner.Hex(), nonce, message, formatTime(expires), formatTime(created))
			if err != nil {
				t.Fatal(err)
			}
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			reg := domain.FaucetTokenRegistration{WalletChallengeID: "challenge-1026", OwnerAddress: owner}
			err = consumeRegistrationChallengeTx(ctx, tx, reg, caller)
			if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("expected fail-closed rejection, got %v", err)
			}
			_ = tx.Rollback()
			var consumed any
			if err := s.db.QueryRowContext(ctx, `SELECT consumed_at FROM wallet_challenges WHERE id='challenge-1026'`).Scan(&consumed); err != nil || consumed != nil {
				t.Fatalf("challenge changed after rejection: %v %v", consumed, err)
			}
		})
	}
}

func TestChallenge1026CommitGuardsRejectMalformedConsumedRecord(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO wallet_challenges (id,address,nonce,message,expires_at,consumed_at,created_at) VALUES (?,?,?,?,?,?,?)`, "bad-1026", owner.Hex(), " ", "message", formatTime(now.Add(time.Minute)), formatTime(now), formatTime(now.Add(-time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := validateClaimChallengeAtCommit1020(ctx, conn, "bad-1026", owner); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("claim commit accepted malformed challenge: %v", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	reg := domain.FaucetTokenRegistration{WalletChallengeID: "bad-1026", OwnerAddress: owner}
	if err := validateConsumedChallengeAtCommit1019(ctx, tx, reg); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("registration commit accepted malformed challenge: %v", err)
	}
}

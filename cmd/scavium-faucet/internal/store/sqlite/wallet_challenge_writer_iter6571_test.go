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

func TestIter6571ChallengeConstraintNeverRetried(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "challenge6571.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	ch := domain.WalletChallenge{ID: "challenge6571", Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), Nonce: "n", Message: "message", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	ctx, trace := domain.WithWalletChallengeIssueTrace6571(context.Background())
	if _, err = s.CreateWalletChallenge(ctx, ch); err != nil || trace.Attempts != 1 || trace.PrewriteBusy != 0 {
		t.Fatalf("initial %v %+v", err, trace)
	}
	ctx, trace = domain.WithWalletChallengeIssueTrace6571(context.Background())
	if _, err = s.CreateWalletChallenge(ctx, ch); err == nil {
		t.Fatal("duplicate accepted")
	}
	var coded interface{ Code() int }
	if !errors.As(err, &coded) || coded.Code()&255 != 19 || trace.Attempts != 1 || trace.PrewriteBusy != 0 {
		t.Fatalf("unexpected duplicate retry %v %+v", err, trace)
	}
	var n int
	if err = s.db.QueryRow("SELECT count(*) FROM wallet_challenges WHERE id=?", ch.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("duplicate rows %d %v", n, err)
	}
}

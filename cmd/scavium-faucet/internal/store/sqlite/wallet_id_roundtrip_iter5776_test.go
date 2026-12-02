package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Creation must not persist a challenge ID the same store refuses to read or
// consume. The wallet-proof path uses exact IDs as replay boundaries.
func TestIter5776WalletChallengeCreateRejectsUnretrievableWhitespaceID(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	ch := domain.WalletChallenge{ID: "  id5776  ", Address: common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7"), Nonce: "n5776", Message: "signed5776", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Errorf("unreadable challenge created: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM wallet_challenges WHERE id=?", ch.ID).Scan(&count); err != nil || count != 0 {
		t.Errorf("invalid ID persisted: count=%d err=%v", count, err)
	}
	ch.ID = "id5776"
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatalf("valid ID rejected: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, ch.Address, now); err != nil {
		t.Fatalf("valid ID unreadable: %v", err)
	}
}

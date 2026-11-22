package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1813: an offset RFC3339 timestamp is an instant, not a sortable UTC string.
// The writer must preserve the one-shot condition and reject expired records.
func TestWalletChallenge1813OffsetExpiryAtomicSingleUse(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	zone := time.FixedZone("west", -5*3600)
	for _, tc := range []struct {
		id     string
		expiry time.Time
		valid  bool
	}{
		{"valid-offset-1813", now.Add(3 * time.Minute), true},
		{"expired-offset-1813", now.Add(-3 * time.Minute), false},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO wallet_challenges (id,address,nonce,message,expires_at,consumed_at,created_at) VALUES (?,?,?,?,?,NULL,?)`, tc.id, owner.Hex(), "nonce", "signed", tc.expiry.In(zone).Format(time.RFC3339Nano), formatTime(now.Add(-time.Hour)))
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.ConsumeWalletChallenge(ctx, tc.id, owner, now)
		if tc.valid && err != nil {
			t.Fatalf("valid offset expiry rejected: %v", err)
		}
		if !tc.valid && !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Fatalf("expired offset accepted: %v", err)
		}
		if tc.valid {
			if _, err = s.ConsumeWalletChallenge(ctx, tc.id, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("replay accepted: %v", err)
			}
		}
	}
}

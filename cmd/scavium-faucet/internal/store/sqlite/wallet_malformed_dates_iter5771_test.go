package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Invalid persisted wallet evidence must produce the public invalid-challenge
// domain error, never a raw parser error that HTTP may turn into a 500.
func TestIter5771MalformedWalletChallengeDatesReturnDomainRejection(t *testing.T) {
	for _, field := range []string{"created_at", "expires_at", "consumed_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC().Truncate(time.Second)
			address := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
			ch := domain.WalletChallenge{ID: "w5771-" + field, Address: address, Nonce: "n5771", Message: "signed5771", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute)}
			if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE wallet_challenges SET "+field+"=? WHERE id=?", "not-a-date", ch.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetWalletChallenge(ctx, ch.ID, address, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Errorf("Get returned %v instead of invalid challenge", err)
			}
			if _, err := s.ConsumeWalletChallenge(ctx, ch.ID, address, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Errorf("Consume returned %v instead of invalid challenge", err)
			}
			var consumed sql.NullString
			if err := s.db.QueryRowContext(ctx, "SELECT consumed_at FROM wallet_challenges WHERE id=?", ch.ID).Scan(&consumed); err != nil {
				t.Fatal(err)
			}
			if field != "consumed_at" && consumed.Valid {
				t.Errorf("rejected proof was consumed: %+v", consumed)
			}
		})
	}
}

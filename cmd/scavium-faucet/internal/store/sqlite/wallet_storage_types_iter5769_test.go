package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Stored challenge evidence must really be TEXT, not a BLOB with the same bytes.
// SQLite scans BLOB into Go string, which can otherwise make every wallet path
// accept storage types that do not meet its durable evidence contract.
func TestIter5769WalletChallengeRejectsBlobEvidenceAcrossReadersAndWriters(t *testing.T) {
	for _, field := range []string{"address", "nonce", "message", "created_at", "expires_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC().Truncate(time.Second)
			address := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
			ch := domain.WalletChallenge{ID: "w5769-" + field, Address: address, Nonce: "n5769", Message: "signed5769", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute)}
			if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
				t.Fatal(err)
			}
			// field is a fixed test-controlled identifier, never user input.
			if _, err := s.db.ExecContext(ctx, "UPDATE wallet_challenges SET "+field+"=CAST("+field+" AS BLOB) WHERE id=?", ch.ID); err != nil {
				t.Fatal(err)
			}
			var typ string
			if err := s.db.QueryRowContext(ctx, "SELECT typeof("+field+") FROM wallet_challenges WHERE id=?", ch.ID).Scan(&typ); err != nil || typ != "blob" {
				t.Fatalf("fixture type=%q err=%v", typ, err)
			}
			if _, err := s.GetWalletChallenge(ctx, ch.ID, address, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Errorf("Get accepted %s BLOB: %v", field, err)
			}
			claim := testClaim("claim5769-" + field)
			claim.Address = address
			claim.TokenID = "native"
			claim.TokenSymbol = "SCAV"
			claim.TokenType = domain.TokenTypeNative
			claim.AmountWei = big.NewInt(2)
			claim.CreatedAt = now
			claim.UpdatedAt = now
			day := now.Truncate(24 * time.Hour)
			_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "idem5769-"+field, "native", day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, ch.ID, now)
			if !errors.Is(err, domain.ErrWalletChallengeInvalid) && reason != "invalid_wallet_challenge" {
				t.Errorf("Claim accepted %s BLOB: reason=%q err=%v", field, reason, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE wallet_challenges SET consumed_at=NULL WHERE id=?`, ch.ID); err != nil {
				t.Fatal(err)
			}
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			reg := domain.FaucetTokenRegistration{OwnerAddress: address, WalletChallengeID: ch.ID}
			regErr := consumeRegistrationChallengeTx(ctx, tx, reg, now)
			_ = tx.Rollback()
			if !errors.Is(regErr, domain.ErrWalletChallengeInvalid) {
				t.Errorf("Registration accepted %s BLOB: %v", field, regErr)
			}
			if _, err := s.ConsumeWalletChallenge(ctx, ch.ID, address, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Errorf("Consume accepted %s BLOB: %v", field, err)
			}
		})
	}
}

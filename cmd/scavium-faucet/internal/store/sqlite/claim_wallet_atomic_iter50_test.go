package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestClaimWalletChallengeAtomicRollbackAndReplayIter50(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	challenge := faucet.WalletChallenge{ID: "wch-claim-iter50", Address: owner, Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := store.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	claim := domain.Claim{ID: "claim-iter50", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(2), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
	write := func() (domain.Claim, *big.Int, string, error) {
		return store.CreateClaimWithWalletChallenge(ctx, claim, "idem-iter50", claim.TokenID, now.Truncate(24*time.Hour), now.Truncate(24*time.Hour).Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, challenge.ID, now.Add(time.Minute))
	}
	if _, err := store.db.ExecContext(ctx, `CREATE TRIGGER reject_iter50_claim BEFORE INSERT ON requests BEGIN SELECT RAISE(ABORT,'claim insert failed'); END`); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := write(); err == nil {
		t.Fatal("expected claim insert failure")
	}
	if _, err := store.GetWalletChallenge(ctx, challenge.ID, owner, now.Add(time.Minute)); err != nil {
		t.Fatalf("challenge consumed after rollback: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, `DROP TRIGGER reject_iter50_claim`); err != nil {
		t.Fatal(err)
	}
	if created, _, reason, err := write(); err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("create: %v %q %+v", err, reason, created)
	}
	if _, err := store.GetWalletChallenge(ctx, challenge.ID, owner, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("challenge not consumed: %v", err)
	}
	claim.ID = "claim-iter50-replay"
	if _, _, _, err := store.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, now.Truncate(24*time.Hour), now.Truncate(24*time.Hour).Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, challenge.ID, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("replay accepted: %v", err)
	}
	if _, err := store.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("replay inserted claim: %v", err)
	}
}

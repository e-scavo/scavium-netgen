package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The original writer and the claim writer may live on different SQLite
// handles. Address casing must not break atomic consumption or the durable
// idempotency lookup across handles.
func TestIter5751CrossHandleLowercaseWalletProofSingleUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-wallet-5751.db")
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
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	address := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	challenge := domain.WalletChallenge{ID: "w5751", Address: address, Nonce: "n5751", Message: "signed", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := first.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE wallet_challenges SET address=? WHERE id=?`, strings.ToLower(address.Hex()), challenge.ID); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("claim5751")
	claim.Address = address
	claim.TokenID = "native"
	claim.TokenSymbol = "SCAV"
	claim.TokenType = domain.TokenTypeNative
	claim.AmountWei = big.NewInt(3)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	day := now.Truncate(24 * time.Hour)
	write := func(key string, claim domain.Claim) (domain.Claim, string, error) {
		got, _, reason, err := second.CreateClaimWithWalletChallenge(ctx, claim, key, claim.TokenID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, challenge.ID, now)
		return got, reason, err
	}
	got, reason, err := write("idem5751", claim)
	if err != nil || reason != "" || got.ID != claim.ID {
		t.Fatalf("cross-handle wallet commit: %+v %q %v", got, reason, err)
	}
	if _, err := first.GetWalletChallenge(ctx, challenge.ID, address, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("cross-handle proof not consumed: %v", err)
	}
	replay, reason, err := write("idem5751", claim)
	if err != nil || reason != "" || replay.ID != got.ID {
		t.Fatalf("durable replay: %+v %q %v", replay, reason, err)
	}
	other := claim
	other.ID = "new5751"
	if _, reason, err := write("new-key5751", other); err == nil && reason == "" {
		t.Fatal("a consumed proof authorized a second payout")
	}
	if _, err := first.GetClaimByIdempotencyKey(ctx, "new-key5751"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rejected payout reserved idempotency: %v", err)
	}
}

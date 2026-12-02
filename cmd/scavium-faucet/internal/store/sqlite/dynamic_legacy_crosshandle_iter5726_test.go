package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5726LegacyCatalogCrossHandleRollbackRecoveryAndReplay(t *testing.T) {
	a := openTempStore(t)
	defer a.Close()
	var path string
	if err := a.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	ctx := context.Background()
	tok := domain.FaucetTokenCatalogEntry{ID: "d5726", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(9), Enabled: true, Source: "admin"}
	if _, err := a.CreateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	c := testClaim("d5726-claim")
	c.TokenID = tok.ID
	c.TokenSymbol = tok.Symbol
	c.TokenType = tok.Type
	c.AmountWei = big.NewInt(9)
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	write := func() (domain.Claim, error) {
		got, _, reason, err := b.CreateClaimWithDailyCatalogBudget(ctx, c, "key5726", tok.ID, start, end, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
		if reason {
			return got, errors.New("unexpected budget rejection")
		}
		return got, err
	}
	tok.AmountWei = big.NewInt(11)
	if _, err := a.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if got, err := write(); err == nil && got.ID != "" {
		t.Fatalf("cross-handle stale approval: %+v", got)
	}
	if _, err := b.GetClaimByIdempotencyKey(ctx, "key5726"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rejected payout reserved key: %v", err)
	}
	tok.AmountWei = big.NewInt(9)
	if _, err := a.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	first, err := write()
	if err != nil || first.ID != c.ID {
		t.Fatalf("restored claim %+v %v", first, err)
	}
	tok.Enabled = false
	if _, err := a.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	replay, err := write()
	if err != nil || replay.ID != first.ID || replay.AmountWei.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("replay after token disablement: %+v %v", replay, err)
	}
}

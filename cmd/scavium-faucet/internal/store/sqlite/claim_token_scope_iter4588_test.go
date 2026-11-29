package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"
)

func TestClaim4588TokenScopedBudgetRejectsAlias(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	c := testClaim("claim-4588")
	c.TokenID = "token-4588"
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	_, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), c, "key-4588", " "+c.TokenID+" ", start, start.Add(24*time.Hour), big.NewInt(1000000000), nil)
	if err == nil {
		t.Fatal("accepted noncanonical token scope")
	}
	if _, err := s.GetClaim(context.Background(), c.ID); err == nil {
		t.Fatal("invalid scoped request inserted claim")
	}
}

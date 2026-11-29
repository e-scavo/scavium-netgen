package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestClaim4593InternalAccountingRejectsScopeAliases(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	for _, id := range []string{" token-a", "token-a ", " ", "\ttoken-a"} {
		got, err := claimAmountWeiForToken(context.Background(), s.db, id, start, end, nil)
		if err == nil || got != nil {
			t.Fatalf("scope %q: result %v err %v", id, got, err)
		}
		if !strings.Contains(err.Error(), "canonical") {
			t.Fatalf("scope %q unexpected error %v", id, err)
		}
	}
	if _, err := claimAmountWeiForToken(nil, s.db, "", start, end, nil); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, err := claimAmountWeiForToken(context.Background(), nil, "", start, end, nil); err == nil {
		t.Fatal("nil query source accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := claimAmountWeiForToken(ctx, s.db, "", start, end, nil); err == nil {
		t.Fatal("canceled context accepted")
	}
	got, err := claimAmountWeiForToken(context.Background(), s.db, "", start, end, nil)
	if err != nil || got.Cmp(big.NewInt(0)) != 0 {
		t.Fatalf("unscoped empty accounting: %v %v", got, err)
	}
}

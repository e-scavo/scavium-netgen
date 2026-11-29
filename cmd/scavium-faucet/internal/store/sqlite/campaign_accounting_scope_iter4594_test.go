package sqlite

import (
	"context"
	"math/big"
	"testing"
)

func TestCampaign4594InternalUsageRejectsScopeAliases(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, id := range []string{" campaign-a", "campaign-a ", " ", "\tcampaign-a"} {
		used, count, err := campaignUsageRows3541(context.Background(), s.db, id, nil)
		if err == nil || used != nil || count != 0 {
			t.Fatalf("scope %q: used %v count %d err %v", id, used, count, err)
		}
	}
	if _, _, err := campaignUsageRows3541(nil, s.db, "", nil); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, _, err := campaignUsageRows3541(context.Background(), nil, "", nil); err == nil {
		t.Fatal("nil query source accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := campaignUsageRows3541(ctx, s.db, "", nil); err == nil {
		t.Fatal("canceled context accepted")
	}
	used, count, err := campaignUsageRows3541(context.Background(), s.db, "", nil)
	if err != nil || count != 0 || used.Cmp(big.NewInt(0)) != 0 {
		t.Fatalf("empty campaign scope: %v %d %v", used, count, err)
	}
}

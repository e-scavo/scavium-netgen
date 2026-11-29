package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdmin3995CatalogCancellationAtReturn(t *testing.T) {
	s := NewInMemoryAdminService()
	for _, populated := range []bool{false, true} {
		if populated {
			s.dynamicTokens["one"] = domain.FaucetTokenCatalogEntry{ID: "one", Enabled: true}
			s.tokenRegistrations["one"] = domain.FaucetTokenRegistration{ID: "one"}
		}
		for _, threshold := range []int32{1, 2} {
			ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: threshold}
			tokens, err := s.ListTokens(ctx, true, 10, 0)
			if !errors.Is(err, context.Canceled) || tokens != nil {
				t.Fatalf("tokens populated=%v threshold=%d tokens=%v err=%v", populated, threshold, tokens, err)
			}
			ctx = &cancelOnNthErr3987{Context: context.Background(), threshold: threshold}
			regs, err := s.ListTokenRegistrations(ctx, "", 10, 0)
			if !errors.Is(err, context.Canceled) || regs != nil {
				t.Fatalf("regs populated=%v threshold=%d regs=%v err=%v", populated, threshold, regs, err)
			}
		}
	}
}

package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

func TestPayout4584TerminalMutationsRejectNonCanonicalClaimID(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("terminal-4584")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	bad := " " + claim.ID + " "
	operations := []struct {
		name string
		run  func() error
	}{
		{"confirm", func() error { return s.ConfirmTransaction(ctx, bad, 1, 1) }},
		{"fail", func() error { return s.FailTransaction(ctx, bad, "failed") }},
		{"confirm-observed", func() error { return s.ConfirmObservedTransaction642(ctx, bad, common.HexToHash("0x01"), 1, 1) }},
		{"fail-observed", func() error { return s.FailObservedTransaction642(ctx, bad, common.HexToHash("0x01"), "failed") }},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			if err := op.run(); err == nil {
				t.Fatal("accepted noncanonical claim ID")
			}
		})
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != claim.Status {
		t.Fatalf("claim changed: %+v %v", got, err)
	}
}

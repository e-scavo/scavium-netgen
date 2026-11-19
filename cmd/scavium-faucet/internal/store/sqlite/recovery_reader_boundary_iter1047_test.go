package sqlite

import (
	"context"
	"testing"
)

func TestRecoveryReaderBoundaries1047(t *testing.T) {
	var absent *Store
	closed := &Store{}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, store := range []*Store{absent, closed} {
		for _, ctx := range []context.Context{nil, context.Background(), cancelled} {
			if _, err := store.ListReconciliationObservations(ctx, "claim", 0, 10); err == nil {
				t.Fatal("observation page accepted invalid store/context")
			}
			if _, err := store.LoadFencedConfirmationProof(ctx, "claim"); err == nil {
				t.Fatal("confirmation proof accepted invalid store/context")
			}
			if _, err := store.AuditReconciliationObservations(ctx, "claim", 10); err == nil {
				t.Fatal("observation audit accepted invalid store/context")
			}
			if _, err := store.LoadUnresolvedSendingPayout(ctx, "claim"); err == nil {
				t.Fatal("unresolved payout accepted invalid store/context")
			}
			if err := store.validateExclusiveRecoverySnapshot336(ctx, nil); err == nil {
				t.Fatal("exclusive snapshot accepted invalid store/context")
			}
		}
	}
}

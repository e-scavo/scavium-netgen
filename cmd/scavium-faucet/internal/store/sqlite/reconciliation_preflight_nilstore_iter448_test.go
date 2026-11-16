package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter448-449: public read-only recovery diagnostics must not panic when an
// operator supplies an absent store or an uninitialized DB handle.
func TestRecoveryDiagnostics448AbsentStoreFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		store *Store
	}{
		{"nil-store", nil}, {"nil-database", &Store{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evidence, err := tc.store.InspectSendingRecoveryEvidence(context.Background())
			if err == nil || !strings.Contains(err.Error(), "requires sqlite store") || evidence != nil {
				t.Fatalf("inspection accepted absent database: evidence=%v err=%v", evidence, err)
			}
			count, err := tc.store.UnresolvedSignedTransactionCount(context.Background())
			if err == nil || !strings.Contains(err.Error(), "requires sqlite store") || count != 0 {
				t.Fatalf("count accepted absent database: count=%d err=%v", count, err)
			}
		})
	}
}

// Iter450: closing a store must not turn recovery diagnostics into a clean
// empty inventory, which could otherwise be mistaken for authorization.
func TestRecoveryDiagnostics450ClosedDatabaseFailsClosed(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if evidence, err := s.InspectSendingRecoveryEvidence(context.Background()); err == nil || evidence != nil {
		t.Fatalf("closed inspection returned healthy evidence=%v err=%v", evidence, err)
	}
	if count, err := s.UnresolvedSignedTransactionCount(context.Background()); err == nil || count != 0 {
		t.Fatalf("closed count returned healthy count=%d err=%v", count, err)
	}
}

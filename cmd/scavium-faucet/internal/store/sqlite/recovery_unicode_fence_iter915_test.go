package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestRecovery915ForgedUnicodeFenceCannotConfirmCanonicalPayout(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	live, err := s.AcquireReconciliationFence(ctx, "recovery-915", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"recovery\u200b-915", "recovery\u202e-915", "recovery\u00a0-915"} {
		forged := *live
		forged.Owner = bad
		rpc := recovery913Canonical(hash)
		if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, forged, 1); err == nil {
			t.Fatalf("forged owner %q reconciled", bad)
		}
		recovery913Counts(t, s, claim, 0, 1)
		if rpc.sends != 0 {
			t.Fatalf("forged owner %q rebroadcast", bad)
		}
	}
	if err := s.ReleaseReconciliationFence(ctx, *live); err != nil {
		t.Fatal(err)
	}
	rpc := recovery913Canonical(hash)
	if err := recovery913Run(t, s, rpc, "canonical-915"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if rpc.sends != 0 {
		t.Fatal("canonical recovery rebroadcast")
	}
}

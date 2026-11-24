package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2341-2343: recovery bounds are safety controls, not pagination hints.
// An accidental negative limit must never silently become an unbounded scan.
func TestRecovery2341NegativeBoundFailsClosed(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	for _, limit := range []int{-1, -7, -2147483648} {
		got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), limit)
		if err == nil || !strings.Contains(err.Error(), "negative") || len(got) != 0 {
			t.Fatalf("limit=%d returned attempts=%d err=%v", limit, len(got), err)
		}
	}
	// The public, intentionally unbounded API must remain compatible.
	got, err := s.ListUnresolvedSignedAttempts(context.Background())
	if err != nil || len(got) != 1 {
		t.Fatalf("unbounded listing: attempts=%d err=%v", len(got), err)
	}
}

func TestRecovery2342PositiveBoundAndUnboundedRemainConsistent(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	all, err := s.ListUnresolvedSignedAttempts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{0, 1, 2, 1024} {
		got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), limit)
		if err != nil {
			t.Fatalf("limit %d: %v", limit, err)
		}
		if len(got) != len(all) || got[0].Hash != all[0].Hash || got[0].ClaimID != all[0].ClaimID {
			t.Fatalf("limit=%d inconsistent recovery evidence", limit)
		}
	}
}

func TestRecovery2343NegativeBoundDoesNotModifyJournal(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	var before, after int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), -1); err == nil {
		t.Fatal("accepted negative bound")
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if before != 1 || after != before {
		t.Fatalf("journal mutated: before=%d after=%d", before, after)
	}
}

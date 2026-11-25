package sqlite

import (
	"testing"
	"time"
)

// A rejected heartbeat result cannot become the token used by release. This
// models the exact publication point while the operator's tokenMu is held.
func TestCleanupToken2551RejectsUnprovedRenewalWithoutMutation(t *testing.T) {
	now := time.Unix(1800000000, 0)
	original := ReconciliationFence{Owner: "cleanup-2551", Generation: 41, ExpiresAt: now.Add(time.Second)}
	extended := original
	extended.ExpiresAt = now.Add(10 * time.Second)
	foreign := extended
	foreign.Generation++
	cases := []struct {
		name      string
		current   ReconciliationFence
		renewed   *ReconciliationFence
		completed time.Time
	}{
		{"nil-renewal", original, nil, now},
		{"late-renewal", original, &extended, original.ExpiresAt},
		{"foreign-generation", original, &foreign, now},
		{"expired-start", ReconciliationFence{Owner: original.Owner, Generation: original.Generation, ExpiresAt: now}, &extended, now},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			current := tc.current
			if publishRenewedCleanupToken2551(&current, tc.renewed, tc.completed) {
				t.Fatal("unproved renewal published")
			}
			if current != tc.current {
				t.Fatalf("cleanup token mutated: got %+v, want %+v", current, tc.current)
			}
		})
	}
	current := original
	if !publishRenewedCleanupToken2551(&current, &extended, now) || current != extended {
		t.Fatal("valid continuous renewal was not published")
	}
	if publishRenewedCleanupToken2551(nil, &extended, now) {
		t.Fatal("nil cleanup authority accepted")
	}
}

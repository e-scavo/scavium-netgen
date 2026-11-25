package sqlite

import (
	"testing"
	"time"
)

// A database renewal that returns success after the previous expiry cannot
// retrospectively restore a reconciliation pass's authority.
func TestRenewalContinuity2547LateSuccessCannotRevive(t *testing.T) {
	now := time.Unix(1800000000, 0)
	old := ReconciliationFence{Owner: "renew-2547", Generation: 7, ExpiresAt: now.Add(time.Second)}
	next := old
	next.ExpiresAt = now.Add(10 * time.Second)
	for _, tc := range []struct {
		name      string
		completed time.Time
		want      bool
	}{
		{"before-expiry", now.Add(999 * time.Millisecond), true},
		{"at-expiry", now.Add(time.Second), false},
		{"after-expiry", now.Add(time.Second + time.Nanosecond), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := renewalContinuity2547(old, next, tc.completed); got != tc.want {
				t.Fatalf("continuity=%t, want %t", got, tc.want)
			}
		})
	}
}

func TestRenewalContinuity2548RejectsIdentityAndRollback(t *testing.T) {
	now := time.Unix(1800000000, 0)
	old := ReconciliationFence{Owner: "renew-2548", Generation: 8, ExpiresAt: now.Add(time.Second)}
	valid := old
	valid.ExpiresAt = now.Add(2 * time.Second)
	if !renewalContinuity2547(old, valid, now) {
		t.Fatal("valid renewal rejected")
	}
	cases := map[string]ReconciliationFence{
		"owner":           {Owner: "other", Generation: 8, ExpiresAt: valid.ExpiresAt},
		"generation":      {Owner: old.Owner, Generation: 9, ExpiresAt: valid.ExpiresAt},
		"rollback":        {Owner: old.Owner, Generation: 8, ExpiresAt: now.Add(500 * time.Millisecond)},
		"expired-renewal": {Owner: old.Owner, Generation: 8, ExpiresAt: now},
	}
	for name, candidate := range cases {
		t.Run(name, func(t *testing.T) {
			if renewalContinuity2547(old, candidate, now) {
				t.Fatal("invalid renewal accepted")
			}
		})
	}
}

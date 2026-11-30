package admin

import (
	"context"
	"errors"
	"testing"
)

// TestAdmin4982PolicyAndAllowlistContextParity guards the preflight contract
// across fallback mutations and SQLite capability selection. Canceled requests
// must not be interpreted as malformed input or missing persistence features.
func TestAdmin4982PolicyAndAllowlistContextParity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fallback := NewInMemoryAdminService()
	for _, tc := range []struct {
		name string
		call func(context.Context) error
	}{
		{"fallback-set-policy", func(c context.Context) error {
			_, e := fallback.SetRuntimePolicy(c, SetRuntimePolicyRequest{DailyBudgetWei: "invalid"}, "actor")
			return e
		}},
		{"fallback-clear-policy", func(c context.Context) error { return fallback.ClearRuntimePolicy(c, "actor") }},
		{"fallback-allowlist", func(c context.Context) error {
			return fallback.AddAllowlistEntry(c, AllowlistAddRequest{Address: "invalid"}, "actor")
		}},
		{"sqlite-policy-read", func(c context.Context) error {
			_, e := (&SQLiteReadAdminService{fallback: fallback}).RuntimePolicy(c)
			return e
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if e := tc.call(ctx); !errors.Is(e, context.Canceled) {
				t.Fatalf("canceled: %v", e)
			}
			if e := tc.call(nil); e == nil {
				t.Fatal("nil context accepted")
			}
		})
	}
}

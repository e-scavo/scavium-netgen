package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Historical sending evidence is inspected before either unsigned exit;
// rejected attempts must leave the durable reservation untouched.
func TestSendingReasonControl2875(t *testing.T) {
	for _, reason := range []string{"rpc\nfailed", "rpc\x00failed", "rpc\x7ffailed"} {
		for _, exit := range []string{"release", "fail"} {
			t.Run(exit+"/"+strings.ReplaceAll(reason, "\n", "newline"), func(t *testing.T) {
				store := openTempStore(t)
				defer store.Close()
				ctx := context.Background()
				if _, err := store.CreateClaim(ctx, testClaim("reason2875")); err != nil {
					t.Fatal(err)
				}
				if _, err := store.DequeueBatch(ctx, 1); err != nil {
					t.Fatal(err)
				}
				if _, err := store.db.ExecContext(ctx, "UPDATE requests SET reason = ? WHERE id = ?", reason, "reason2875"); err != nil {
					t.Fatal(err)
				}
				var err error
				if exit == "release" {
					err = store.ReleaseUnsentClaim(ctx, "reason2875")
				} else {
					err = store.Fail(ctx, "reason2875", "retry", 3)
				}
				if err == nil {
					t.Fatal("corrupt sending reason authorized unsigned exit")
				}
				got, getErr := store.GetClaim(ctx, "reason2875")
				if getErr != nil {
					t.Fatal(getErr)
				}
				if got.Status != domain.ClaimStatusSending || got.RetryCount != 0 {
					t.Fatalf("rejected exit mutated reservation: %+v", got)
				}
			})
		}
	}
}

// Iter2876: preserve legitimate Unicode reason evidence on the unsigned
// exit; hardening must not strand a reservation whose metadata is valid.
func TestSendingReasonUnicode2876(t *testing.T) {
	for _, exit := range []string{"release", "fail"} {
		t.Run(exit, func(t *testing.T) {
			store := openTempStore(t)
			defer store.Close()
			ctx := context.Background()
			if _, err := store.CreateClaim(ctx, testClaim("reason2876")); err != nil {
				t.Fatal(err)
			}
			if _, err := store.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			if _, err := store.db.ExecContext(ctx, "UPDATE requests SET reason = ? WHERE id = ?", "conexión interrumpida 🚧", "reason2876"); err != nil {
				t.Fatal(err)
			}
			var err error
			if exit == "release" {
				err = store.ReleaseUnsentClaim(ctx, "reason2876")
			} else {
				err = store.Fail(ctx, "reason2876", "reintento legítimo", 3)
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := store.GetClaim(ctx, "reason2876")
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != domain.ClaimStatusQueued {
				t.Fatalf("valid unsigned exit did not queue: %+v", got)
			}
		})
	}
}

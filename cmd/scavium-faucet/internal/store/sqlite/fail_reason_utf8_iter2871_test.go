package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestFailReasonUTF82871(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		valid        bool
	}{
		{"invalid", string([]byte{0xff, 0xfe}), false},
		{"nul", "rpc\x00failure", false},
		{"newline", "rpc\nfailed", false},
		{"carriage-return", "rpc\rfailed", false},
		{"tab", "rpc\tfailed", false},
		{"delete", "rpc\x7ffailed", false},
		{"unicode", "error de red: conexión interrumpida", true},
		{"emoji", "fallo temporal \U0001f6a7", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := openTempStore(t)
			defer store.Close()
			ctx := context.Background()
			if _, err := store.CreateClaim(ctx, testClaim("reason2871")); err != nil {
				t.Fatal(err)
			}
			if _, err := store.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			err := store.Fail(ctx, "reason2871", tc.reason, 3)
			if tc.valid && err != nil {
				t.Fatalf("valid reason rejected: %v", err)
			}
			if !tc.valid && (err == nil || !strings.Contains(err.Error(), "UTF-8")) {
				t.Fatalf("invalid reason accepted: %v", err)
			}
			got, err := store.GetClaim(ctx, "reason2871")
			if err != nil {
				t.Fatal(err)
			}
			if !tc.valid {
				if got.Status != domain.ClaimStatusSending || got.RetryCount != 0 || got.NextAttemptAt != nil {
					t.Fatalf("invalid reason mutated reservation: %+v", got)
				}
			} else if got.Status != domain.ClaimStatusQueued || got.RetryCount != 1 {
				t.Fatalf("valid reason did not requeue: %+v", got)
			}
		})
	}
}

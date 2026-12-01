package sqlite

import (
	"strings"
	"testing"
)

// The precommit batch barrier must reject contradictory RPC envelopes before
// committing another claim, including when a receipt is otherwise pending.
func TestFencedReceiptEnvelope5223(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*SendingRPCInspection)
		want   string
	}{
		{"successful but reverted", func(r *SendingRPCInspection) {
			r.Chain.ReceiptFound = true
			r.Chain.Reverted = true
			r.Chain.ReceiptStatus = 1
		}, "classified as reverted"},
		{"ordinary missing receipt", func(r *SendingRPCInspection) {}, ""},
		{"ordinary failed reverted receipt", func(r *SendingRPCInspection) {
			r.Chain.ReceiptFound = true
			r.Chain.Reverted = true
			r.Chain.ReceiptStatus = 0
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &SendingRPCInspection{}
			tc.mutate(r)
			err := validateFencedBatchTerminalPreflight5208(r, 1)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("unexpected rejection: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}

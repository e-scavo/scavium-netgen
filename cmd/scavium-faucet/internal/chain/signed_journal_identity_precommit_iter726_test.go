package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestValidateJournalIdentities726(t *testing.T) {
	sender := common.HexToAddress("0x1234")
	first := DurableAttemptRecord{ClaimID: "a", Hash: common.HexToHash("0x01"), ChainID: 31337, Sender: sender, Nonce: 7}
	second := DurableAttemptRecord{ClaimID: "b", Hash: common.HexToHash("0x02"), ChainID: 31337, Sender: sender, Nonce: 8}
	cases := []struct {
		name    string
		entries []DurableAttemptRecord
		bad     string
	}{
		{"valid", []DurableAttemptRecord{first, second}, ""},
		{"claim-conflict", []DurableAttemptRecord{first, func() DurableAttemptRecord { x := second; x.ClaimID = "a"; return x }()}, "duplicate claim"},
		{"hash-conflict", []DurableAttemptRecord{first, func() DurableAttemptRecord { x := second; x.Hash = first.Hash; return x }()}, "duplicate signed hash"},
		{"nonce-conflict", []DurableAttemptRecord{first, func() DurableAttemptRecord { x := second; x.Nonce = first.Nonce; return x }()}, "duplicate signer nonce"},
		{"empty-claim", []DurableAttemptRecord{{Hash: first.Hash}}, "invalid journal snapshot identity"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateJournalIdentities726(context.Background(), tc.entries)
			if tc.bad == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.bad) {
				t.Fatalf("want %q, got %v", tc.bad, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ValidateJournalIdentities726(ctx, []DurableAttemptRecord{first}); err != context.Canceled {
		t.Fatalf("cancel: %v", err)
	}
	if err := ValidateJournalIdentities726(nil, nil); err == nil {
		t.Fatal("nil context accepted")
	}
}

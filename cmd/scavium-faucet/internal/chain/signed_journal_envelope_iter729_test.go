package chain

import (
	"context"
	"strings"
	"testing"
)

func TestValidateJournalEnvelopes729(t *testing.T) {
	first := signedJournalRecord705(t, "first", 1)
	second := signedJournalRecord705(t, "second", 2)
	if err := ValidateJournalEnvelopes729(context.Background(), []DurableAttemptRecord{first, second}); err != nil {
		t.Fatalf("valid journal rejected: %v", err)
	}
	second.Signed = []byte{0}
	if err := ValidateJournalEnvelopes729(context.Background(), []DurableAttemptRecord{first, second}); err == nil || !strings.Contains(err.Error(), "signed envelope") {
		t.Fatalf("corrupt envelope accepted: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ValidateJournalEnvelopes729(ctx, []DurableAttemptRecord{first}); err != context.Canceled {
		t.Fatalf("cancel ignored: %v", err)
	}
	if err := ValidateJournalEnvelopes729(nil, nil); err == nil {
		t.Fatal("nil context accepted")
	}
}

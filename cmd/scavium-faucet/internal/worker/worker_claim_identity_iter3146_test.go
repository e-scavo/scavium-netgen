package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3146: an adapter must not authorize sending or recycling a durable
// claim whose identifier can be rendered as multiple audit/log records.
func TestWorker3146ControlCharactersInDurableClaimID(t *testing.T) {
	for _, suffix := range []string{"\n", "\r", "\t", "\x00", "\x7f", "\u0085"} {
		t.Run(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(suffix, "\n", "LF"), "\r", "CR"), "\t", "TAB"), "\x00", "NUL"), func(t *testing.T) {
			bad := fakeClaim("invalid" + suffix + "id")
			if validUnsentReservation2652(bad) {
				t.Fatal("unsafe durable ID accepted")
			}
			q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad}}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 0 {
				t.Fatalf("unsafe durable ID sent/released: err=%v calls=%d ack=%v released=%v", err, sender.calls, q.acked, q.released)
			}
		})
	}
}

// Impl26/3148: malformed batch cleanup must preserve the unsafe ID while
// releasing only the independent, valid unsent lease, regardless of whether
// the adapter also reports an error.
func TestWorker3148ControlCharacterIdentityPartialCleanup(t *testing.T) {
	for _, withError := range []bool{false, true} {
		bad := fakeClaim("unsafe\u0085id")
		good := fakeClaim("independent-safe-3148")
		var adapterErr error
		if withError {
			adapterErr = errors.New("partial dequeue failure")
		}
		q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, good}, err: adapterErr}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != good.ID {
			t.Fatalf("unsafe identity cleanup: err=%v calls=%d ack=%v released=%v", err, sender.calls, q.acked, q.released)
		}
	}
	// Unicode letters are legitimate identity text; only controls are banned.
	valid := fakeClaim("claim-caf\u00e9-3148")
	if !validUnsentReservation2652(valid) {
		t.Fatal("legitimate Unicode identity rejected")
	}
}

package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

func TestReconciliation806RejectsTypedNilRPC(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var rpc *reconciliationRPC86
	summary, err := s.ReconcileConfirmedSignedTransactions(context.Background(), rpc, 2)
	if err == nil || summary.Inspected != 0 || summary.Resolved != 0 {
		t.Fatalf("typed nil RPC accepted: summary=%+v err=%v", summary, err)
	}
}

func TestReconciliation806RejectsTypedNilCanonicalInterface(t *testing.T) {
	var rpc *reconciliationRPC86
	var client chain.ChainClient = rpc
	if !nilReconciliationClient806(client) {
		t.Fatal("typed nil chain client accepted")
	}
	var canonical chain.CanonicalHeaderClient = rpc
	if !nilReconciliationClient806(canonical) {
		t.Fatal("typed nil canonical client accepted")
	}
}

func TestReconciliation806PrecommitRejectsOversizedJournal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	// A nonexistent claim still forces a complete integrity check of the
	// fresh journal before the commit path can select an attempt.
	// The helper boundary is exercised separately to avoid forging DB rows.
	oversized := chain.DurableAttemptRecord{ClaimID: "oversized806", Signed: make([]byte, 128*1024+1)}
	err := chain.ValidateJournalEnvelopes729(context.Background(), []chain.DurableAttemptRecord{oversized})
	if err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("oversized envelope unexpectedly valid: %v", err)
	}
}

package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The subprocess exits without releasing its durable fence, simulating an
// abrupt worker death before the signed journal can be resolved.
func TestRecovery939AbandonedFenceChild(t *testing.T) {
	if os.Getenv("SCAVIUM_939_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_939_DB"))
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "crashed-worker-939", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("RECOVERY939_TOKEN:%d:%s\n", token.Generation, token.Owner)
	// Do not release the lease. Exit as if the worker was killed.
	os.Exit(0)
}

func TestRecovery939ProcessCrashLeaseTakeoverAndExactlyOnce(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery939AbandonedFenceChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_939_CHILD=1", "SCAVIUM_939_DB="+path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("crash child: %v: %s", err, out)
	}
	var generation int64
	marker := "RECOVERY939_TOKEN:"
	pos := strings.Index(string(out), marker)
	if pos < 0 {
		t.Fatalf("missing durable token: %s", out)
	}
	fields := strings.SplitN(strings.TrimSpace(strings.SplitN(string(out)[pos+len(marker):], "\n", 2)[0]), ":", 2)
	if len(fields) != 2 {
		t.Fatalf("bad token marker: %s", out)
	}
	generation, err = strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	old := ReconciliationFence{Generation: generation, Owner: fields[1], ExpiresAt: time.Now().Add(time.Minute)}
	// A crash must not silently free the fence while its lease is valid.
	if _, err := s.AcquireReconciliationFence(ctx, "successor-939", time.Minute); err == nil {
		t.Fatal("stole live crashed worker lease")
	}
	// Advance the persisted expiry instead of sleeping for a full minute.
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "successor-939", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= old.Generation {
		t.Fatalf("generation did not advance: old=%d new=%d", old.Generation, successor.Generation)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, old); err == nil {
		t.Fatal("dead process token confirmed payout")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("stale owner mutated payout: %q %v", status, err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *successor); err != nil {
		t.Fatalf("successor recovery: %v", err)
	}
	var proofs, unresolved int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("confirmation count=%d err=%v", proofs, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil || unresolved != 0 {
		t.Fatalf("unresolved journal=%d err=%v", unresolved, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("recovery rebroadcast %d times", rpc.sends)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, old); err == nil {
		t.Fatal("stale owner accepted after confirmation")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("duplicate confirmation count=%d err=%v", proofs, err)
	}
}

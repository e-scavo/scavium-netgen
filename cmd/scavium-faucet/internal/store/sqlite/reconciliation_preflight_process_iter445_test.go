package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter445: unlike two SQLite handles in one process, this exercises the
// persistence boundary through a separate Go test process and SQLite WAL.
func TestConfirmedPreflight445SeparateProcessPreservesUnknownBroadcast(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY_CHILD_445") != "" {
		recoveryChild445(t)
		return
	}
	s, claimID := setupSendingRPC235(t)
	defer s.Close()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	if path == "" {
		t.Fatal("SQLite path unavailable")
	}
	// First child observes a durable unresolved signed transaction; a missing
	// receipt must never authorize a second payout.
	runRecoveryChild445(t, path, "unresolved")
	// Record existing observations: the first child may legitimately persist
	// a receipt-not-found observation; journal loss must not add any more.
	var before int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	// Second child must reject a sending reservation even after journal loss.
	if _, err := s.db.ExecContext(context.Background(), `DELETE FROM signed_transaction_attempts WHERE claim_id=?`, claimID); err != nil {
		t.Fatal(err)
	}
	runRecoveryChild445(t, path, "no-journal")
	var after int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("journal loss caused observations: before=%d after=%d", before, after)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(context.Background())
	if err != nil || len(evidence) != 1 || evidence[0].ClaimID != claimID || evidence[0].Classification != SendingNoJournal {
		t.Fatalf("subprocess modified uncertain payout: %+v, %v", evidence, err)
	}
}

func runRecoveryChild445(t *testing.T, path, mode string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestConfirmedPreflight445SeparateProcessPreservesUnknownBroadcast$", "-test.count=1")
	cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_CHILD_445="+mode, "SCAVIUM_RECOVERY_DB_445="+path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child %s failed: %v\n%s", mode, err, output)
	}
}

func recoveryChild445(t *testing.T) {
	path := os.Getenv("SCAVIUM_RECOVERY_DB_445")
	mode := os.Getenv("SCAVIUM_RECOVERY_CHILD_445")
	if path == "" || (mode != "unresolved" && mode != "no-journal") {
		t.Fatal("invalid subprocess arguments")
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: fmt.Sprintf("process-445-%s", mode), LeaseTTL: time.Second, MaxClaims: 1})
	err = cb(context.Background())
	if err == nil {
		t.Fatal("subprocess accepted ambiguous payout")
	}
	if mode == "no-journal" && !strings.Contains(err.Error(), "initial sending reservation") {
		t.Fatalf("unexpected journal-loss result: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("subprocess broadcast a transaction")
	}

}

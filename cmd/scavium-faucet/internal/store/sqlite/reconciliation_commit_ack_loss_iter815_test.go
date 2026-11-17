package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A successful durable commit followed by process death must not be interpreted
// as permission to confirm again. The child deliberately exits with an error
// after the production recovery method has returned success.
func TestRecovery815CommitAckLostChild(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY_815_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_RECOVERY_815_DB"))
	if err != nil {
		t.Fatal(err)
	}
	claim := os.Getenv("SCAVIUM_RECOVERY_815_CLAIM")
	generation, err := strconv.ParseInt(os.Getenv("SCAVIUM_RECOVERY_815_GEN"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	expires, err := time.Parse(time.RFC3339Nano, os.Getenv("SCAVIUM_RECOVERY_815_EXP"))
	if err != nil {
		t.Fatal(err)
	}
	token := ReconciliationFence{Generation: generation, Owner: os.Getenv("SCAVIUM_RECOVERY_815_OWNER"), ExpiresAt: expires}
	// Reuse the RPC fixture from the subprocess recovery suite; this exercises
	// the same production method as the operator, including its SQLite commit.
	rpc, err := recovery815RPC(s, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(context.Background(), rpc, claim, 3, token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast payout")
	}
	fmt.Println("RECOVERY815_COMMITTED_ACK_LOST")
	os.Stdout.Sync()
	os.Exit(75)
}

func TestRecovery815DurableCommitWithLostAcknowledgement(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack-loss-815", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery815CommitAckLostChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_815_CHILD=1", "SCAVIUM_RECOVERY_815_DB="+path, "SCAVIUM_RECOVERY_815_CLAIM="+claim, "SCAVIUM_RECOVERY_815_GEN="+strconv.FormatInt(token.Generation, 10), "SCAVIUM_RECOVERY_815_OWNER="+token.Owner, "SCAVIUM_RECOVERY_815_EXP="+token.ExpiresAt.Format(time.RFC3339Nano))
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "RECOVERY815_COMMITTED_ACK_LOST") {
		t.Fatalf("expected crash after committed recovery: err=%v output=%s", err, output)
	}
	// Reopen a fresh connection, as a restarted operator would do.
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var status string
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("lost durable confirmation after crash: %q %v", status, err)
	}
	var proofs int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("expected one durable proof, got %d: %v", proofs, err)
	}
	rpc, err := recovery815RPC(reopened, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err == nil {
		t.Fatal("repeated recovery confirmed already committed payout")
	}
	if rpc.sends != 0 {
		t.Fatal("retry rebroadcast payout")
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("retry changed durable proof count: %d %v", proofs, err)
	}
}

func recovery815RPC(s *Store, claim string) (*reconciliationRPC86, error) {
	var hash string
	if err := s.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		return nil, err
	}
	header := &types.Header{Number: big.NewInt(100)}
	return &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, nil
}

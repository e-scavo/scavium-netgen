package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// This subprocess uses a new SQLite connection and a separate OS address space.
// The parent never supplies the expected journal result: the child must inspect
// the durable file itself, without a cached inventory or inherited store.
func TestRecovery899TimestampProcessChild(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY_899_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_RECOVERY_899_DB")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	count := 899
	_, err = s.inspectSendingRecoveryEvidenceWithCount886(context.Background(), &count)
	if os.Getenv("SCAVIUM_RECOVERY_899_EXPECT_CORRUPT") == "1" {
		if err == nil || !strings.Contains(err.Error(), "chronology") {
			t.Fatalf("corrupt historical chronology accepted: %v", err)
		}
		if count != 899 {
			t.Fatalf("failed inspection published count %d", count)
		}
		if err := s.inspectRecoveryPreflightInventory424(context.Background()); err == nil {
			t.Fatal("startup preflight accepted corrupt history")
		}
		fmt.Println("RECOVERY899_CORRUPTION_BLOCKED")
		return
	}
	if err != nil {
		t.Fatalf("repaired history rejected: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one pending payout, got %d", count)
	}
	if err := s.inspectRecoveryPreflightInventory424(context.Background()); err != nil {
		t.Fatalf("repaired startup preflight: %v", err)
	}
	fmt.Println("RECOVERY899_REPAIRED_ACCEPTED")
}

func TestRecovery899CorruptHistoryBlocksAcrossOSProcessesUntilRepair(t *testing.T) {
	ctx := context.Background()
	s, active := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 899)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('history899',?,'1','confirmed','2026-01-01T00:00:00Z','2026-03-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('history899',?,?,899,?,31337,'2026-01-02T00:00:00.123456790Z','2026-01-02T00:00:00.123456789Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	run := func(corrupt bool) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery899TimestampProcessChild$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_899_CHILD=1", "SCAVIUM_RECOVERY_899_DB="+path)
		marker := "RECOVERY899_REPAIRED_ACCEPTED"
		if corrupt {
			cmd.Env = append(cmd.Env, "SCAVIUM_RECOVERY_899_EXPECT_CORRUPT=1")
			marker = "RECOVERY899_CORRUPTION_BLOCKED"
		}
		output, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(output), marker) {
			t.Fatalf("subprocess expected %q, err=%v, output=%s", marker, err, output)
		}
	}
	run(true)
	run(true)
	repaired, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repaired.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00.123456791Z' WHERE claim_id='history899'`); err != nil {
		t.Fatal(err)
	}
	if err := repaired.Close(); err != nil {
		t.Fatal(err)
	}
	run(false)
	verified, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer verified.Close()
	var status string
	if err := verified.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, active).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("subprocess changed pending claim: %q %v", status, err)
	}
	var proofs int
	if err := verified.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, active).Scan(&proofs); err != nil || proofs != 0 {
		t.Fatalf("subprocess created proof: %d %v", proofs, err)
	}
}

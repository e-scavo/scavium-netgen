package sqlite

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Iter1153: the unresolved-attempt singleton is a database-wide invariant,
// not merely an in-process guard. A second OS process must observe it.
func TestFence1153ChildAttemptsSecondUnresolved(t *testing.T) {
	if os.Getenv("SCAVIUM_1153_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1153_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(context.Background(), `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) SELECT ?,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at FROM signed_transaction_attempts WHERE claim_id=?`, "multi-1153-b", os.Getenv("SCAVIUM_1153_FIRST"))
	if err == nil {
		t.Fatal("second OS process inserted a concurrent unresolved signed attempt")
	}
	message := strings.ToLower(err.Error())
	if !strings.Contains(message, "unique") && !strings.Contains(message, "versioned signed journal key cannot be replaced") {
		t.Fatalf("unexpected rejection: %v", err)
	}
	var count int
	if e := s.db.QueryRowContext(context.Background(), `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='multi-1153-b'`).Scan(&count); e != nil || count != 0 {
		t.Fatalf("rejected second journal was nevertheless persisted: count=%d err=%v", count, e)
	}
}
func TestFence1153GlobalSingletonEnforcedAcrossProcesses(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.CreateClaim(context.Background(), testClaim("multi-1153-b")); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1153ChildAttemptsSecondUnresolved$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1153_CHILD=yes", "SCAVIUM_1153_DB="+path, "SCAVIUM_1153_FIRST="+id)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child singleton check: %v: %s", err, out)
	}
	assertPendingWithoutProof320(t, s, id)
	token, err := s.AcquireReconciliationFence(context.Background(), "singleton-1153", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	resolveAfterKill1085(t, s, id, *token)
}

package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2764: a resolved journal timestamp must be meaningful, not merely TEXT.
func TestAck2764EmptyResolutionCannotProveLostReply(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 91)
	id := "ack-2764"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 91, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "   ", "not-a-timestamp", "2026-99-99T00:00:00Z"} {
		if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, bad, id); err != nil {
			t.Fatal(err)
		}
		if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
			t.Fatalf("invalid timestamp %q accepted: %v %v", bad, ok, e)
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("restored durable ACK: %v %v", ok, e)
	}
}

// Iter2765-2766: a real child process commits production Ack and is killed
// before returning a response to its supervisor. A fresh process must be able
// to prove the commit without replaying the payout or accepting a second Ack.
func TestAck2765SIGKILLAfterCommitInspectDurableNoReplay(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux process SIGKILL required")
	}
	path, claim := setupKilledWriter1085(t)
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "ack2765-preparation", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	child := exec.Command(os.Args[0], "-test.run=^TestAck2301CommittedChild$")
	child.Env = append(os.Environ(), "SCAVIUM_ACK2301_CHILD=1", "SCAVIUM_ACK2301_DB="+path, "SCAVIUM_ACK2301_CLAIM="+claim, "SCAVIUM_ACK2301_HASH="+hash, "SCAVIUM_ACK2301_READY="+ready)
	output := filepath.Join(t.TempDir(), "child.log")
	f, err := os.Create(output)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	child.Stdout = f
	child.Stderr = f
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(12 * time.Second)
	for {
		if _, e := os.Stat(ready); e == nil {
			break
		}
		if time.Now().After(deadline) {
			b, _ := os.ReadFile(output)
			t.Fatalf("child never committed: %s", b)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err = child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = child.Wait(); err == nil {
		t.Fatal("child did not die by SIGKILL")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	h := common.HexToHash(hash)
	if ok, e := reopened.InspectDurableAck2749(ctx, claim, h); e != nil || !ok {
		t.Fatalf("lost ACK response not durably verified: %v %v", ok, e)
	}
	if err = reopened.Ack(ctx, claim, domain.Transaction{Hash: h}); err == nil {
		t.Fatal("duplicate ACK after SIGKILL")
	}
	if ok, e := reopened.InspectDurableAck2749(ctx, claim, h); e != nil || !ok {
		t.Fatalf("duplicate attempt altered evidence: %v %v", ok, e)
	}
	assertAck2301Durable(t, reopened, claim)
}

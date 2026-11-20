package sqlite

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Iter1146: a second real process must fail to enter the renewing batch
// while the first process owns the fence, not merely fail a direct acquire.
func TestFence1146ContendingRenewingProcessCannotSteal(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	first := startBlockedProcess1144(t, path)
	defer func() {
		if first.ProcessState == nil {
			_ = first.Process.Kill()
			_ = first.Wait()
		}
	}()
	second := exec.Command(os.Args[0], "-test.run=^TestFence1144OperatorChild$", "-test.v")
	second.Env = append(os.Environ(), "SCAVIUM_1144_CHILD=yes", "SCAVIUM_1144_DB="+path)
	output, err := second.CombinedOutput()
	if err == nil {
		t.Fatalf("second renewing process acquired active lease: %s", output)
	}
	if !strings.Contains(string(output), "acquire reconciliation fence") {
		t.Fatalf("second process failed for unexpected reason: %s: %v", output, err)
	}
	assertPendingWithoutProof320(t, s, id)
	if err := first.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := first.Wait(); err == nil {
		t.Fatal("expected killed first operator")
	}
	time.Sleep(1400 * time.Millisecond)
	token, err := s.AcquireReconciliationFence(context.Background(), "successor-1146", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	resolveAfterKill1085(t, s, id, *token)
}

// Iter1147: even after the original TTL, a second real renewing operator
// must not enter while the first process is actively renewing its lease.
func TestFence1147ContendingRenewingProcessRespectsHeartbeat(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	first := startBlockedProcess1144(t, path)
	defer func() {
		if first.ProcessState == nil {
			_ = first.Process.Kill()
			_ = first.Wait()
		}
	}()
	time.Sleep(1750 * time.Millisecond)
	second := exec.Command(os.Args[0], "-test.run=^TestFence1144OperatorChild$", "-test.v")
	second.Env = append(os.Environ(), "SCAVIUM_1144_CHILD=yes", "SCAVIUM_1144_DB="+path)
	output, err := second.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "acquire reconciliation fence") {
		t.Fatalf("second operator must fail while heartbeat is active: %s: %v", output, err)
	}
	assertPendingWithoutProof320(t, s, id)
	if err := first.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := first.Wait(); err == nil {
		t.Fatal("expected killed first operator")
	}
	time.Sleep(1400 * time.Millisecond)
	token, err := s.AcquireReconciliationFence(context.Background(), "successor-1147", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	resolveAfterKill1085(t, s, id, *token)
}

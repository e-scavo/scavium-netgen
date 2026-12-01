package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum"
)

// Iter5153: recovery diagnostics must be safe in a fresh OS process, including
// when multiple independent readers inspect the same durable journal. A
// diagnostic is never permission to resolve, release, or rebroadcast a claim.
func TestRecovery5153IndependentDiagnosticChild(t *testing.T) {
	if os.Getenv("SCAVIUM_5153_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5153_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := os.Getenv("SCAVIUM_5153_CLAIM")
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	mode := os.Getenv("SCAVIUM_5153_MODE")
	if mode == "rpc-error" {
		rpc.receiptErr = errors.New("RPC unavailable")
	}
	var client = &diagnosticModeRPC5155{recoveryRPC235: rpc, wrongChain: mode == "wrong-chain"}
	out, err := s.InspectUnresolvedSendingOnChain(context.Background(), client, id, 2)
	if mode != "" && mode != "stable" {
		if err == nil || out != nil {
			t.Fatalf("unsafe provider accepted: %+v %v", out, err)
		}
	} else if err != nil || out == nil || out.ClaimID != id || out.Chain.ReceiptFound || out.Chain.Confirmed || out.Chain.Reverted {
		t.Fatalf("independent diagnostic must remain unresolved: %+v %v", out, err)
	}
	var status string
	if err := s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("claim changed: %q %v", status, err)
	}
	var unresolved, observations int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("journal changed: %d %v", unresolved, err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil || observations != 0 {
		t.Fatalf("diagnostic persisted an observation: %d %v", observations, err)
	}
}

type diagnosticModeRPC5155 struct {
	*recoveryRPC235
	wrongChain bool
}

func (r *diagnosticModeRPC5155) ChainID(ctx context.Context) (*big.Int, error) {
	if r.wrongChain {
		return big.NewInt(1), nil
	}
	return r.recoveryRPC235.ChainID(ctx)
}

func TestRecovery5154ConcurrentIndependentDiagnosticsAfterRestart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("OS-process restart coverage on Linux")
	}
	s, id := setupSendingRPC235(t)
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	modes := []string{"stable", "stable", "rpc-error", "wrong-chain"}
	const readers = 4
	var wg sync.WaitGroup
	errs := make(chan error, readers)
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery5153IndependentDiagnosticChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_5153_CHILD=1", "SCAVIUM_5153_DB="+path, "SCAVIUM_5153_CLAIM="+id, "SCAVIUM_5153_MODE="+modes[n])
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("reader %d: %w: %s", n, err, out)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if t.Failed() {
		return
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	out, err := reopened.InspectUnresolvedSendingOnChain(context.Background(), &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2)
	if err != nil || out == nil || out.Chain.ReceiptFound {
		t.Fatalf("post-process inspection: %+v %v", out, err)
	}
}

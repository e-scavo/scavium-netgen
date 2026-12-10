package sqlite

import (
	"context"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The child terminates inside a real recovery RPC call, without running
// defer handlers or releasing its persisted reconciliation lease.
type crashingRecoveryRPC941 struct {
	*reconciliationRPC86
	stage string
}

func (r *crashingRecoveryRPC941) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if r.stage == "receipt" {
		os.Exit(73)
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}
func (r *crashingRecoveryRPC941) HeaderByNumber(ctx context.Context, height *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if r.stage == "header" {
		os.Exit(73)
	}
	return r.reconciliationRPC86.HeaderByNumber(ctx, height)
}
func TestRecovery941CrashDuringRPCChild(t *testing.T) {
	stage := os.Getenv("SCAVIUM_941_CRASH_STAGE")
	if stage == "" {
		return
	}
	path := os.Getenv("SCAVIUM_941_DB")
	hash := os.Getenv("SCAVIUM_941_HASH")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &crashingRecoveryRPC941{reconciliationRPC86: recovery913Canonical(hash), stage: stage}
	err = s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "crashed-rpc-worker-941", LeaseTTL: 15 * time.Second, MaxClaims: 1,
	})(context.Background())
	t.Fatalf("child did not crash inside %s RPC: %v", stage, err)
}
func TestRecovery941ProcessCrashInsideRPCPreservesExactlyOnce(t *testing.T) {
	for _, stage := range []string{"receipt", "header"} {
		t.Run(stage, func(t *testing.T) {
			path, claim, hash := recovery913Fixture(t)
			cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery941CrashDuringRPCChild$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_941_CRASH_STAGE="+stage, "SCAVIUM_941_DB="+path, "SCAVIUM_941_HASH="+hash)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(err.Error(), "exit status 73") {
				t.Fatalf("expected abrupt RPC process death: %v output=%s", err, out)
			}
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			recovery913Counts(t, s, claim, 0, 1)
			// The crash must not release a live lease or permit an immediate takeover.
			if _, err := s.AcquireReconciliationFence(context.Background(), "early-successor-941", 15*time.Second); err == nil {
				t.Fatal("crashed process lease was silently released")
			}
			// Advance the stored expiry to test takeover without waiting 15 seconds.
			if _, err := s.db.ExecContext(context.Background(), `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
			canonical := recovery913Canonical(hash)
			if err := recovery914RunWithStableLease(s, canonical, "successor-941"); err != nil {
				t.Fatalf("recovery after process crash: %v", err)
			}
			recovery913Counts(t, s, claim, 1, 0)
			if err := recovery914RunWithStableLease(s, canonical, "repeat-941"); err != nil {
				t.Fatalf("idempotent recovery: %v", err)
			}
			recovery913Counts(t, s, claim, 1, 0)
			if canonical.sends != 0 {
				t.Fatalf("unexpected rebroadcasts: %d", canonical.sends)
			}
		})
	}
}

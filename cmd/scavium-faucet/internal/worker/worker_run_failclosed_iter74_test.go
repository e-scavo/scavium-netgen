package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A broadcast outcome is uncertain even if the RPC returned an error. The
// next timer tick must not reserve or fail a second claim.
func TestRunStopsAfterAmbiguousBroadcast(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}
	s := &fakeSender{err: &chain.BroadcastUncertainError{Hash: common.HexToHash("0x1234"), Cause: errors.New("rpc timeout")}}
	cfg := DefaultConfig()
	cfg.PollInterval = time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := New(q, s, cfg, nil).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "reconciliation") {
		t.Fatalf("Run must propagate uncertain broadcast: %v", err)
	}
	if s.calls != 1 {
		t.Fatalf("send calls = %d, want 1", s.calls)
	}
	if len(q.failed) != 0 {
		t.Fatalf("uncertain transfer must not be failed: %v", q.failed)
	}
	if len(q.claims) != 1 || q.claims[0].ID != "second" {
		t.Fatalf("second claim was reserved: %+v", q.claims)
	}
}

// An acknowledgement write failure is fatal for the worker loop: continuing
// could broadcast additional payments while storage is unavailable.
func TestRunStopsAfterAckPersistenceFailure(t *testing.T) {
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, ackErr: errors.New("database unavailable")}
	cfg := DefaultConfig()
	cfg.PollInterval = time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	sender := &fakeSender{}
	err := New(q, sender, cfg, nil).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "database unavailable") {
		t.Fatalf("Run must return persistence failure: %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("send calls = %d, want 1", sender.calls)
	}
}

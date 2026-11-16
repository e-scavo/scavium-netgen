package worker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type repairedQueue486 struct {
	fakeQueue
	recovered    int
	recoverCalls int
}

func (q *repairedQueue486) RecoverReceivedClaims(_ context.Context, _ int) (int, error) {
	q.recoverCalls++
	return q.recovered, nil
}

func TestWorker484RechecksAfterReceivedRepair(t *testing.T) {
	q := &repairedQueue486{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("repair-486")}}, recovered: 1}
	sender := &hashSender495{}
	calls := 0
	changed := errors.New("journal changed after repair")
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			return changed
		}
		return nil
	})
	err := w.processBatch(context.Background())
	if !errors.Is(err, changed) {
		t.Fatalf("expected revalidation failure, got %v", err)
	}
	if calls != 2 || q.recoverCalls != 1 || sender.calls != 0 || len(q.claims) != 1 || len(q.acked) != 0 {
		t.Fatalf("payout after failed repair revalidation: calls=%d recovery=%d sends=%d queued=%d acked=%d", calls, q.recoverCalls, sender.calls, len(q.claims), len(q.acked))
	}
}

func TestWorker485RechecksThenProcessesRecoveredClaim(t *testing.T) {
	q := &repairedQueue486{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("ok-486")}}, recovered: 1}
	sender := &hashSender495{}
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { calls++; return nil })
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	// initial, post-repair, then the conservative check before the empty slot.
	if calls != 3 || sender.calls != 1 || len(q.acked) != 1 {
		t.Fatalf("calls=%d sends=%d acked=%d", calls, sender.calls, len(q.acked))
	}
}

func TestWorker486RejectsInvalidRepairCount(t *testing.T) {
	for _, n := range []int{-1, DefaultConfig().BatchSize + 1} {
		t.Run(fmt.Sprintf("count_%d", n), func(t *testing.T) {
			q := &repairedQueue486{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("invalid-486")}}, recovered: n}
			sender := &hashSender495{}
			w := New(q, sender, DefaultConfig(), nil)
			if err := w.processBatch(context.Background()); err == nil || !strings.Contains(err.Error(), "invalid count") {
				t.Fatalf("expected invalid count: %v", err)
			}
			if sender.calls != 0 || len(q.claims) != 1 {
				t.Fatalf("invalid repair triggered payout")
			}
		})
	}
}

func TestWorker486CancellationAfterRepairBlocksReservation(t *testing.T) {
	q := &repairedQueue486{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("cancel-486")}}, recovered: 1}
	sender := &hashSender495{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			cancel()
		}
		return nil
	})
	if err := w.processBatch(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if sender.calls != 0 || len(q.claims) != 1 {
		t.Fatalf("cancellation triggered payout")
	}
}

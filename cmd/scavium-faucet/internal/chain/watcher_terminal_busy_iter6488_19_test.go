package chain

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type busyCode6488_19 int

func (b busyCode6488_19) Error() string { return "sqlite writer busy" }
func (b busyCode6488_19) Code() int     { return int(b) }

type terminalBusyStore6488_19 struct {
	*fakeWatcherStore
	calls         int
	remainingBusy int
	hardError     error
}

func (s *terminalBusyStore6488_19) ConfirmObservedTransaction642(ctx context.Context, id string, hash common.Hash, block, gas uint64) error {
	s.calls++
	if s.hardError != nil {
		return s.hardError
	}
	if s.remainingBusy > 0 {
		s.remainingBusy--
		return fmt.Errorf("persist receipt: %w", busyCode6488_19(517))
	}
	if err := s.fakeWatcherStore.ConfirmTransaction(ctx, id, block, gas); err != nil {
		return err
	}
	s.pending = nil // terminal committed; next inventory must be empty
	return nil
}
func (*terminalBusyStore6488_19) FailObservedTransaction642(context.Context, string, common.Hash, string) error {
	return nil
}

type busyReceiptRPC6488_19 struct {
	*fakeChainForWatcher
	receiptCalls int
}

func (c *busyReceiptRPC6488_19) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.receiptCalls++
	return c.fakeChainForWatcher.TransactionReceipt(ctx, hash)
}

func newBusyWatcher6488_19(busy int) (*Watcher, *terminalBusyStore6488_19, *busyReceiptRPC6488_19) {
	hash := common.HexToHash("0x648819")
	s := &terminalBusyStore6488_19{fakeWatcherStore: &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "confirmed-6488.19", TxHash: hash}}}, remainingBusy: busy}
	rpc := &busyReceiptRPC6488_19{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 120, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(100, 21000)}}}
	return NewWatcher(s, rpc, WatcherConfig{PollInterval: time.Second, BatchSize: 1, MinConfirmations: 1}, nil).RequireReceiptFence642(), s, rpc
}

func TestWatcher6488_19BusyDefersAndRechecksCanonicalBeforeConfirm(t *testing.T) {
	w, s, rpc := newBusyWatcher6488_19(2)
	for i := 1; i <= 2; i++ {
		if err := w.watchReceipts(context.Background()); err != nil {
			t.Fatalf("transient busy poll %d terminated watcher: %v", i, err)
		}
		if len(s.confirmed) != 0 {
			t.Fatal("transient busy must not confirm transaction")
		}
		if s.calls != i || rpc.receiptCalls != 2*i {
			t.Fatalf("expected fresh receipt and store call on every poll: attempts=%d receipts=%d", s.calls, rpc.receiptCalls)
		}
	}
	if err := w.watchReceipts(context.Background()); err != nil {
		t.Fatalf("fresh canonical poll should confirm: %v", err)
	}
	if len(s.confirmed) != 1 || s.calls != 3 || rpc.receiptCalls != 6 {
		t.Fatalf("confirmation missing or duplicate: %+v calls=%d receipts=%d", s.confirmed, s.calls, rpc.receiptCalls)
	}
	if w.terminalBusyCount6488_19.Load() != 0 {
		t.Fatal("success must reset bounded busy deferrals")
	}
	if err := w.watchReceipts(context.Background()); err != nil || len(s.confirmed) != 1 {
		t.Fatalf("terminal entry was repeated: %v %+v", err, s.confirmed)
	}
}

func TestWatcher6488_19SustainedBusyFailStops(t *testing.T) {
	w, s, _ := newBusyWatcher6488_19(4)
	for i := 0; i < 2; i++ {
		if err := w.watchReceipts(context.Background()); err != nil {
			t.Fatalf("premature fail stop %d: %v", i, err)
		}
	}
	err := w.watchReceipts(context.Background())
	if !isWatcherSQLiteBusy6488_19(err) {
		t.Fatalf("third busy must fail closed with SQLite code: %v", err)
	}
	if len(s.confirmed) != 0 || s.calls != 3 {
		t.Fatalf("unexpected confirmation %+v attempts %d", s.confirmed, s.calls)
	}
}

func TestWatcher6488_19NeverDefersAuthorityOrSemanticErrors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err       error
		deferPoll bool
	}{
		{"primary-busy", busyCode6488_19(5), true},
		{"extended-busy", fmt.Errorf("wrapped: %w", busyCode6488_19(517)), true},
		{"locked-not-busy", busyCode6488_19(6), false},
		{"malformed", errors.New("record identity changed"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _, _ := newBusyWatcher6488_19(0)
			if got, _ := w.deferBusyTerminal6488_19(context.Background(), "claim", tc.err); got != tc.deferPoll {
				t.Fatalf("defer=%t want=%t", got, tc.deferPoll)
			}
		})
	}
	w, _, _ := newBusyWatcher6488_19(1)
	sentinel := errors.New("ownership revoked")
	w.WithSafetyGuard612(func(context.Context) error { return sentinel })
	deferred, err := w.deferBusyTerminal6488_19(context.Background(), "claim", busyCode6488_19(5))
	if deferred || !errors.Is(err, sentinel) {
		t.Fatalf("lease error must be fatal: %v defer=%t", err, deferred)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	deferred, err = w.deferBusyTerminal6488_19(ctx, "claim", busyCode6488_19(5))
	if deferred || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation must be fatal: %v defer=%t", err, deferred)
	}
}

func TestWatcher6488_19ReorgBetweenBusyAndNextPollNeverConfirms(t *testing.T) {
	w, s, rpc := newBusyWatcher6488_19(1)
	if err := w.watchReceipts(context.Background()); err != nil {
		t.Fatalf("busy should defer: %v", err)
	}
	hash := s.pending[0].TxHash
	// A replacement block has appeared after SQLite rejected the earlier
	// terminal attempt. Reusing the previous receipt would be unsafe.
	replacement := successReceipt(100, 21000)
	replacement.BlockHash = common.HexToHash("0xdeadcafe")
	rpc.receipts[hash] = replacement
	if err := w.watchReceipts(context.Background()); err != nil {
		t.Fatalf("reorg should remain pending: %v", err)
	}
	if s.calls != 1 || len(s.confirmed) != 0 {
		t.Fatalf("noncanonical replacement reached terminal store: calls=%d confirmed=%v", s.calls, s.confirmed)
	}
}

func TestWatcher6488_19SemanticTerminalErrorRemainsFatal(t *testing.T) {
	w, s, _ := newBusyWatcher6488_19(0)
	sentinel := errors.New("observed receipt hash changed")
	s.hardError = sentinel
	if err := w.watchReceipts(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("semantic error was suppressed: %v", err)
	}
	if len(s.confirmed) != 0 {
		t.Fatal("semantic mismatch must never confirm")
	}
}

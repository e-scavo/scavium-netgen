package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Independent handles exercise SQLite's real shared WAL state rather than a
// synthetic Code() error. A losing contender must never obtain the same lease.
func TestReconciliationFence794ConcurrentHandlesSingleWinner(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	stores := []*Store{first, second}
	tokens := make([]*ReconciliationFence, 2)
	errs := make([]error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range stores {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			tokens[i], errs[i] = stores[i].AcquireReconciliationFence(ctx, []string{"first-794", "second-794"}[i], 5*time.Second)
		}(i)
	}
	close(start)
	wg.Wait()
	winner := -1
	for i, token := range tokens {
		if token != nil {
			if errs[i] != nil {
				t.Fatalf("handle %d returned token and error: %v", i, errs[i])
			}
			if winner >= 0 {
				t.Fatalf("two handles acquired the same live fence")
			}
			winner = i
		} else if errs[i] == nil {
			t.Fatalf("handle %d returned neither token nor error", i)
		}
	}
	if winner < 0 {
		t.Fatalf("no contender acquired fence: %v / %v", errs[0], errs[1])
	}
	loser := 1 - winner
	if err := stores[loser].ReleaseReconciliationFence(context.Background(), *tokens[winner]); err != nil {
		// The lease token, not the connection identity, authorizes cleanup.
		t.Fatalf("cross-handle release with exact token: %v", err)
	}
	next, err := stores[loser].AcquireReconciliationFence(context.Background(), "next-794", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation <= tokens[winner].Generation {
		t.Fatalf("generation regressed: %d -> %d", tokens[winner].Generation, next.Generation)
	}
	if err := stores[winner].ReleaseReconciliationFence(context.Background(), *tokens[winner]); err == nil {
		t.Fatal("stale generation released successor lease")
	}
	if err := stores[winner].ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
}

// Holding an actual writer lock across handles must never produce a successful
// renewal after its caller deadline. The old owner remains unable to mutate
// once its lease has expired and another generation has been acquired.
func TestReconciliationFence794WriterContentionDeadlineFailsClosed(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	token, err := first.AcquireReconciliationFence(context.Background(), "lock-794", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}

	conn, err := second.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(context.Background(), `ROLLBACK`)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Millisecond)
	defer cancel()
	err = retryBusyFenceRenewal790(ctx, func() error {
		_, renewErr := first.RenewReconciliationFence(ctx, *token, 3*time.Second)
		return renewErr
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("locked writer renewal returned %v; expected deadline", err)
	}
	if _, err := conn.ExecContext(context.Background(), `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	if err := first.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

// A real competing writer that commits before the heartbeat budget expires
// must not invalidate ownership or skip the generation check on renewal.
func TestReconciliationFence794TransientWriterContentionPreservesOwner(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	token, err := first.AcquireReconciliationFence(context.Background(), "transient-794", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := second.db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	released := make(chan struct{})
	go func() {
		time.Sleep(100 * time.Millisecond)
		_, _ = conn.ExecContext(context.Background(), `ROLLBACK`)
		close(released)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err = retryBusyFenceRenewal790(ctx, func() error {
		_, renewErr := first.RenewReconciliationFence(ctx, *token, 5*time.Second)
		return renewErr
	})
	<-released
	if err != nil {
		t.Fatalf("transient writer lock prevented renewal: %v", err)
	}
	if err := second.validateReconciliationFenceRead321(context.Background(), *token); err != nil {
		t.Fatalf("owner/generation lost across handles: %v", err)
	}
	if err := second.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

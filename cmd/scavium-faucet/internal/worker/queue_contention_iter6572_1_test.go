package worker

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type scriptedContention6572_1 struct {
	*fakeQueue
	outcomes []error
	calls    int
	stop     context.CancelFunc
}

func (q *scriptedContention6572_1) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.calls++
	if q.calls <= len(q.outcomes) {
		err := q.outcomes[q.calls-1]
		if q.calls == len(q.outcomes) && q.stop != nil {
			q.stop()
		}
		return nil, err
	}
	return q.fakeQueue.DequeueBatch(ctx, 1)
}
func busy6572_1(stage string) error {
	return domain.NewQueueContention6572_1(stage, 5, errors.New("driver busy fixture"))
}

type unprovenBusy6572_1 int

func (e unprovenBusy6572_1) Error() string { return fmt.Sprintf("SQLite code %d", e) }
func (e unprovenBusy6572_1) Code() int     { return int(e) }

func TestWorker6572_1BoundedDeferralAndReset(t *testing.T) {
	b := busy6572_1(domain.QueueReserve6572_1)
	for _, tc := range []struct {
		name     string
		outcomes []error
		wantErr  bool
	}{
		{"persistent", []error{b, b, b}, true},
		{"reset_after_success", []error{b, b, nil, b, b, nil}, false},
		{"cancellation_during_proven_busy", []error{b}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			q := &scriptedContention6572_1{fakeQueue: &fakeQueue{}, outcomes: tc.outcomes}
			if !tc.wantErr {
				q.stop = stop
			}
			s := &fakeSender{}
			cfg := DefaultConfig()
			cfg.PollInterval = 2 * time.Millisecond
			preflights, audits := 0, 0
			w := New(q, s, cfg, nil).WithConfirmedRecovery422(func(context.Context) error { preflights++; return nil }).WithCanonicalAudit2944(func(context.Context) error { audits++; return nil })
			err := w.Run(ctx)
			if (err != nil) != tc.wantErr || q.calls != len(tc.outcomes) || s.calls != 0 || preflights != q.calls || audits != q.calls {
				t.Fatalf("err=%v calls=%d sends=%d preflight=%d audit=%d", err, q.calls, s.calls, preflights, audits)
			}
		})
	}
}

type mixedRecovery6572_1 struct {
	*fakeQueue
	count int
	err   error
}

func (q *mixedRecovery6572_1) RecoverReceivedClaims(context.Context, int) (int, error) {
	return q.count, q.err
}

type badAck6572_1 struct {
	*fakeQueue
	err error
}

func (q *badAck6572_1) Ack(context.Context, string, domain.Transaction) error { return q.err }
func TestWorker6572_1UnsafeErrorsRemainFatal(t *testing.T) {
	reserve := busy6572_1(domain.QueueReserve6572_1)
	recover := busy6572_1(domain.QueueRecover6572_1)
	fatal := errors.New("cleanup failed")
	for _, tc := range []struct {
		name      string
		queue     domain.QueueStore
		sender    *fakeSender
		guard     func(*Worker)
		wantSends int
	}{
		{"raw_busy", &scriptedContention6572_1{fakeQueue: &fakeQueue{}, outcomes: []error{unprovenBusy6572_1(5)}}, &fakeSender{}, nil, 0},
		{"locked", &scriptedContention6572_1{fakeQueue: &fakeQueue{}, outcomes: []error{unprovenBusy6572_1(262)}}, &fakeSender{}, nil, 0},
		{"wrong_stage", &scriptedContention6572_1{fakeQueue: &fakeQueue{}, outcomes: []error{recover}}, &fakeSender{}, nil, 0},
		{"joined_busy", &scriptedContention6572_1{fakeQueue: &fakeQueue{}, outcomes: []error{errors.Join(reserve, fatal)}}, &fakeSender{}, nil, 0},
		{"joined_fence", &scriptedContention6572_1{fakeQueue: &fakeQueue{}, outcomes: []error{errors.Join(domain.ErrReconciliationFenceActive, fatal)}}, &fakeSender{}, nil, 0},
		{"partial_repair", &mixedRecovery6572_1{&fakeQueue{}, 1, recover}, &fakeSender{}, nil, 0},
		{"partial_fence", &mixedRecovery6572_1{&fakeQueue{}, 1, domain.ErrReconciliationFenceActive}, &fakeSender{}, nil, 0},
		{"preflight", &fakeQueue{}, &fakeSender{}, func(w *Worker) { w.WithConfirmedRecovery422(func(context.Context) error { return reserve }) }, 0},
		{"postreservation", &fakeQueue{claims: []domain.Claim{fakeClaim("c")}}, &fakeSender{}, func(w *Worker) {
			w.WithConfirmedRecovery422(func(context.Context) error { return nil }).WithPostReservationGuard6488_17(func(context.Context, domain.Claim) error { return reserve })
		}, 0},
		{"send", &fakeQueue{claims: []domain.Claim{fakeClaim("c")}}, &fakeSender{err: reserve}, func(w *Worker) { w.WithConfirmedRecovery422(func(context.Context) error { return nil }) }, 1},
		{"ack", &badAck6572_1{&fakeQueue{claims: []domain.Claim{fakeClaim("c")}}, reserve}, &fakeSender{}, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			cfg := DefaultConfig()
			cfg.PollInterval = time.Millisecond
			w := New(tc.queue, tc.sender, cfg, nil)
			if tc.guard != nil {
				tc.guard(w)
			}
			err := w.Run(ctx)
			if err == nil || tc.sender.calls != tc.wantSends {
				t.Fatalf("err=%v sends=%d", err, tc.sender.calls)
			}
		})
	}
}

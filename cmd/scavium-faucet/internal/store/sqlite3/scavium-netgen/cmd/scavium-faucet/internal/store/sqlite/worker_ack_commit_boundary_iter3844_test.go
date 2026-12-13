package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"
)

// A lost response after a real SQLite commit must not permit the worker to
// broadcast a second claim. The readback is performed against the actual store.
type ackCommitBoundary3844 struct {
	*Store
	lostResponse bool
}

func (q *ackCommitBoundary3844) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	if err := q.Store.Ack(ctx, id, tx); err != nil {
		return err
	}
	if q.lostResponse {
		return errors.New("simulated lost response after SQLite commit")
	}
	return nil
}

type sender3844 struct{ calls atomic.Int32 }

func (s *sender3844) Send(_ context.Context, _ domain.Claim) (domain.Transaction, error) {
	n := s.calls.Add(1)
	return domain.Transaction{Hash: common.BigToHash(big.NewInt(int64(384400 + n)))}, nil
}
func TestWorker3844RealSQLiteCommitLostResponseStopsSecondPayout(t *testing.T) {
	for _, lost := range []bool{false, true} {
		t.Run(map[bool]string{true: "lost-response", false: "committed-response"}[lost], func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "ack.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			for _, id := range []string{"first3844", "second3844"} {
				if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, "0x0000000000000000000000000000000000000001"); err != nil {
					t.Fatal(err)
				}
			}
			q := &ackCommitBoundary3844{Store: s, lostResponse: lost}
			sender := &sender3844{}
			cfg := worker.DefaultConfig()
			cfg.BatchSize = 2
			cfg.PollInterval = time.Millisecond
			runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			err = worker.New(q, sender, cfg, nil).Run(runCtx)
			if lost {
				if err == nil || !strings.Contains(err.Error(), "lost response") || sender.calls.Load() != 1 {
					t.Fatalf("unsafe continuation: err=%v sends=%d", err, sender.calls.Load())
				}
			} else if sender.calls.Load() != 2 {
				t.Fatalf("expected two durable ACKs, got %d err=%v", sender.calls.Load(), err)
			}
			reopened, e := Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer reopened.Close()
			for i, id := range []string{"first3844", "second3844"} {
				h := common.BigToHash(big.NewInt(int64(384401 + i)))
				ok, e := reopened.InspectDurableAck2749(ctx, id, h)
				if i == 0 || !lost {
					if e != nil || !ok {
						t.Fatalf("missing durable ACK %s: %v %v", id, ok, e)
					}
				} else if ok {
					t.Fatalf("second claim acknowledged despite stop: %s", id)
				}
			}
		})
	}
}

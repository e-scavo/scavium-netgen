package app

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/httpapi"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"
)

type supervisedQueue6572_1 struct {
	*sqlite.Store
	busy chan error
	ack  chan struct{}
}

func (q *supervisedQueue6572_1) RecoverReceivedClaims(ctx context.Context, n int) (int, error) {
	count, err := q.Store.RecoverReceivedClaims(ctx, n)
	if err != nil {
		select {
		case q.busy <- err:
		default:
		}
	}
	return count, err
}
func (q *supervisedQueue6572_1) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	claims, err := q.Store.DequeueOneForPayout(ctx)
	if err != nil {
		select {
		case q.busy <- err:
		default:
		}
	}
	return claims, err
}
func (q *supervisedQueue6572_1) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	err := q.Store.Ack(ctx, id, tx)
	if err == nil {
		select {
		case q.ack <- struct{}{}:
		default:
		}
	}
	return err
}

type supervisedSender6572_1 struct{ calls atomic.Int32 }

func (s *supervisedSender6572_1) Send(_ context.Context, c domain.Claim) (domain.Transaction, error) {
	if s.calls.Add(1) != 1 {
		return domain.Transaction{}, errors.New("duplicate synthetic send")
	}
	now := time.Now().UTC()
	return domain.Transaction{Hash: common.HexToHash("0x65721"), From: common.HexToAddress("0x1111111111111111111111111111111111111111"), To: c.Address, ValueWei: c.AmountWei, TokenID: c.TokenID, TokenType: c.TokenType, TokenDecimals: c.TokenDecimals, Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}, nil
}

// Genuine SQLite writer conflict, real worker and app supervisor, local HTTP
// handler, no signer or external network. The original implementation stops
// the whole app at the first returned raw BUSY.
func TestWorker6572_1SupervisorSurvivesQueueContention(t *testing.T) {
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusReceived, domain.ClaimStatusQueued} {
		t.Run(string(status), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			path := filepath.Join(t.TempDir(), "contention.sqlite")
			store, err := testfixture.Open(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			now := time.Now().UTC().Add(-time.Second)
			const id = "supervisor-contention-6572-1"
			_, err = store.CreateClaim(ctx, domain.Claim{ID: id, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), TokenID: "native", TokenType: domain.TokenTypeNative, TokenDecimals: 18, AmountWei: big.NewInt(42), Status: status, CreatedAt: now, UpdatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			conn, err := raw.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
				t.Fatal(err)
			}
			defer conn.ExecContext(context.Background(), "ROLLBACK")
			q := &supervisedQueue6572_1{Store: store, busy: make(chan error, 4), ack: make(chan struct{}, 1)}
			sender := &supervisedSender6572_1{}
			a := &App{ctx: ctx, cancel: cancel, backgroundErrors: make(chan error, 1)}
			cfg := worker.DefaultConfig()
			cfg.BatchSize, cfg.PollInterval = 1, 250*time.Millisecond
			a.start("worker", worker.New(q, sender, cfg, nil).Run)
			defer func() { cancel(); a.wg.Wait() }()
			select {
			case err := <-q.busy:
				var coded interface{ Code() int }
				if !errors.As(err, &coded) || coded.Code()&255 != 5 {
					t.Fatalf("expected genuine BUSY: %v", err)
				}
				t.Logf("observed driver contention: %v", err)
			case err := <-a.BackgroundErrors():
				t.Fatal(err)
			case <-ctx.Done():
				t.Fatal("no contention observed")
			}
			// Give the supervisor a chance to process the failed poll while
			// keeping the writer owned. No send and HTTP remains available.
			select {
			case err := <-a.BackgroundErrors():
				t.Fatalf("transient contention terminated application: %v", err)
			case <-time.After(60 * time.Millisecond):
			}
			if ctx.Err() != nil || sender.calls.Load() != 0 {
				t.Fatal("canceled app or payout while writer held")
			}
			rec := httptest.NewRecorder()
			httpapi.NewHandler(httpapi.Dependencies{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
			if rec.Code != 200 {
				t.Fatalf("health=%d", rec.Code)
			}
			c, err := store.GetClaim(ctx, id)
			if err != nil || c.Status != status {
				t.Fatalf("failed poll changed claim: %v %v", c, err)
			}
			if _, err = conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				t.Fatal(err)
			}
			select {
			case <-q.ack:
			case err := <-a.BackgroundErrors():
				t.Fatalf("worker stopped: %v", err)
			case <-ctx.Done():
				t.Fatal("worker never recovered")
			}
			cancel()
			a.wg.Wait()
			select {
			case err := <-a.BackgroundErrors():
				t.Fatal(err)
			default:
			}
			c, err = store.GetClaim(context.Background(), id)
			if err != nil || c.Status != domain.ClaimStatusSent || sender.calls.Load() != 1 {
				t.Fatalf("recovered claim=%v calls=%d err=%v", c, sender.calls.Load(), err)
			}
		})
	}
}

package sqlite

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/rpc"
)

// Iter2986: run the real polling worker, SQLite reservation and ACK, signed
// journal and the production Ethereum sender through an actual HTTP JSON-RPC
// transport. This is a controlled RPC fixture, not a live EVM certification.
func TestWorker2986SQLiteSenderHTTPRPCDurableAck(t *testing.T) {
	for _, scenario := range []string{"accepted", "uncertain", "wrong_hash", "native_defaults"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "worker.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			id := "worker-2986-" + scenario
			signer := signer2983{}
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'',0,'1000000000000000000','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, signer.Address().Hex())
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "native_defaults" {
				if _, err := s.db.ExecContext(ctx, `UPDATE requests SET token_id='native', token_type='native', token_decimals=18 WHERE id=?`, id); err != nil {
					t.Fatal(err)
				}
			}
			service := &rpc2983{store: s, claim: id, fail: scenario == "uncertain", mismatch: scenario == "wrong_hash"}
			rpcServer := rpc.NewServer()
			if err := rpcServer.RegisterName("eth", service); err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(rpcServer)
			defer httpServer.Close()
			client, err := chain.NewClient(ctx, httpServer.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			sender := chain.NewEthSender(client, signer, 31337, chain.GasPolicy{})
			sender.SetJournal(s)
			sender.RequireDurableLiveSafety()
			cfg := worker.DefaultConfig()
			cfg.PollInterval = 50 * time.Millisecond
			cfg.BatchSize = 2
			w := worker.New(s, sender, cfg, nil)
			runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- w.Run(runCtx) }()
			if scenario == "accepted" || scenario == "native_defaults" {
				deadline := time.After(25 * time.Second)
				for {
					var status string
					if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
						t.Fatal(err)
					}
					if status == "sent" {
						break
					}
					select {
					case err := <-done:
						t.Fatalf("worker stopped before ACK: %v", err)
					case <-deadline:
						t.Fatalf("ACK timeout, status=%s", status)
					case <-time.After(10 * time.Millisecond):
					}
				}
				cancel()
				if err := <-done; err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "context canceled") {
					t.Fatalf("worker shutdown: %v", err)
				}
			} else {
				select {
				case err := <-done:
					if err == nil || (!strings.Contains(err.Error(), "uncertain") && !strings.Contains(err.Error(), "broadcast") && !chain.IsSenderBlocked(err)) {
						t.Fatalf("worker did not fail closed: %v", err)
					}
				case <-time.After(25 * time.Second):
					t.Fatal("worker did not stop after ambiguous RPC")
				}
			}
			service.mu.Lock()
			calls, hash := service.calls, service.hash
			service.mu.Unlock()
			if calls != 1 {
				t.Fatalf("RPC calls=%d, want 1", calls)
			}
			ack, err := s.InspectDurableAck2749(ctx, id, hash)
			if err != nil {
				t.Fatal(err)
			}
			if ack != (scenario == "accepted" || scenario == "native_defaults") {
				t.Fatalf("durable ACK=%v scenario=%s", ack, scenario)
			}
			var persisted string
			if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&persisted); err != nil {
				t.Fatal(err)
			}
			if !strings.EqualFold(persisted, hash.Hex()) {
				t.Fatalf("journal hash=%s rpc=%s", persisted, hash)
			}
			// Iter2987: a fresh SQLite connection must observe the terminal ACK or
			// the unresolved signed witness. A process restart cannot turn ambiguity
			// into permission for another payout.
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			reopenedAck, err := reopened.InspectDurableAck2749(ctx, id, hash)
			if err != nil {
				t.Fatal(err)
			}
			if reopenedAck != ack {
				t.Fatalf("ACK changed across process reopen: %v vs %v", reopenedAck, ack)
			}
			if scenario != "accepted" && scenario != "native_defaults" {
				_, err = reopened.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_decimals,amount_wei,status,created_at,updated_at) VALUES(?,?,'',0,'1000000000000000000','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id+"-next", signer.Address().Hex())
				if err != nil {
					t.Fatal(err)
				}
				if _, err = reopened.DequeueBatch(ctx, 1); err == nil {
					t.Fatal("fresh process reserved another payout despite ambiguous signed witness")
				}
			}
			if scenario != "accepted" && scenario != "native_defaults" {
				var status string
				if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status == "sent" {
					t.Fatal(errors.New("ambiguous RPC marked sent"))
				}
			}
		})
	}
}

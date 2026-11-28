package sqlite

import (
	"context"
	"errors"
	"math/big"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

type watcherRPC2999 struct {
	mu      sync.RWMutex
	receipt *types.Receipt
	header  *types.Header
	missing bool
	reorg   bool
	outage  bool
}

func (*watcherRPC2999) BlockNumber(context.Context) (string, error) { return "0x66", nil }
func (r *watcherRPC2999) GetTransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.outage {
		return nil, errors.New("controlled receipt outage")
	}
	if r.missing {
		return nil, nil
	}
	return r.receipt, nil
}
func (r *watcherRPC2999) GetBlockByNumber(context.Context, string, bool) (*types.Header, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.reorg {
		return &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(3), GasLimit: 30000000}, nil
	}
	return r.header, nil
}

func TestWatcher2999SQLiteAckHTTPRPCFinalityAndReorg(t *testing.T) {
	for _, scenario := range []string{"canonical", "reorg", "missing"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			const id = "watcher-http-2999"
			if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			hash := common.HexToHash("0x2999")
			tx := domain.Transaction{Hash: hash, From: common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"), To: common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7"), ValueWei: big.NewInt(42), Status: domain.ClaimStatusSent, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
			if err := s.Ack(ctx, id, tx); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
			svc := &watcherRPC2999{header: header, receipt: &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}, missing: scenario == "missing", reorg: scenario == "reorg"}
			server := rpc.NewServer()
			if err := server.RegisterName("eth", svc); err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(server)
			defer httpServer.Close()
			client, err := chain.NewClient(ctx, httpServer.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			cfg := chain.DefaultWatcherConfig()
			cfg.PollInterval = 10 * time.Millisecond
			cfg.StuckTimeout = time.Hour
			watcher := chain.NewWatcher(s, client, cfg, nil)
			runCtx, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
			defer cancel()
			if err := watcher.Run(runCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(err)
			}
			claim, err := s.GetClaim(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			want := domain.ClaimStatusSent
			if scenario == "canonical" {
				want = domain.ClaimStatusConfirmed
			}
			if claim.Status != want {
				t.Fatalf("status=%s want=%s", claim.Status, want)
			}
		})
	}
}

// Iter3000: an orphaned receipt must remain sent until a later independent
// polling cycle observes a stable canonical block. No resend is involved.
func TestWatcher3000HTTPReorgThenCanonicalRecovery(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	const id = "watcher-reorg-3000"
	if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash("0x3000")
	tx := domain.Transaction{Hash: hash, From: common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"), To: common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7"), ValueWei: big.NewInt(42), Status: domain.ClaimStatusSent, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := s.Ack(ctx, id, tx); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), GasLimit: 30000000}
	svc := &watcherRPC2999{header: header, reorg: true, receipt: &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", svc); err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	client, err := chain.NewClient(ctx, httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	cfg := chain.DefaultWatcherConfig()
	cfg.PollInterval = 10 * time.Millisecond
	cfg.StuckTimeout = time.Hour
	watcher := chain.NewWatcher(s, client, cfg, nil)
	poll := func() {
		t.Helper()
		runCtx, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
		defer cancel()
		if err := watcher.Run(runCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	}
	poll()
	claim, err := s.GetClaim(ctx, id)
	if err != nil || claim.Status != domain.ClaimStatusSent {
		t.Fatalf("orphan status=%s err=%v", claim.Status, err)
	}
	// Iter3001: transport failure must not mutate the durable sent claim;
	// a later healthy poll can confirm the original signed payment.
	svc.reorg = false
	svc.outage = true
	outageCtx, outageCancel := context.WithTimeout(ctx, 50*time.Millisecond)
	outageErr := watcher.Run(outageCtx)
	outageCancel()
	// Both a bounded polling timeout and an explicit receipt RPC transport
	// failure are valid fail-closed outcomes. Neither may confirm the claim.
	if outageErr != nil && !errors.Is(outageErr, context.DeadlineExceeded) &&
		!strings.Contains(outageErr.Error(), "controlled receipt outage") {
		t.Fatalf("unexpected watcher shutdown during outage: %v", outageErr)
	}
	claim, err = s.GetClaim(ctx, id)
	if err != nil || claim.Status != domain.ClaimStatusSent {
		t.Fatalf("outage status=%s err=%v", claim.Status, err)
	}
	svc.outage = false
	poll()
	claim, err = s.GetClaim(ctx, id)
	if err != nil || claim.Status != domain.ClaimStatusConfirmed {
		t.Fatalf("recovered status=%s err=%v", claim.Status, err)
	}
}

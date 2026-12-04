package app

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

func TestWorkerAuditHTTP6401StandbyReadOnly(t *testing.T) {
	headers := map[uint64]*types.Header{
		0:  {Number: big.NewInt(0), Difficulty: big.NewInt(1), Extra: []byte("genesis")},
		88: {Number: big.NewInt(88), Difficulty: big.NewInt(1), Extra: []byte("pinned")},
	}
	var primaryDown atomic.Bool
	var broadcasts atomic.Int64
	var standbyFork atomic.Bool
	newServer := func(standby bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !standby && primaryDown.Load() {
				http.Error(w, "offline", http.StatusServiceUnavailable)
				return
			}
			var req struct {
				Method string          `json:"method"`
				ID     json.RawMessage `json:"id"`
				Params json.RawMessage `json:"params"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid", 400)
				return
			}
			var result any
			switch req.Method {
			case "eth_chainId":
				result = "0x7b"
			case "eth_blockNumber":
				result = "0x64"
			case "eth_getBlockByNumber":
				var p []any
				if err := json.Unmarshal(req.Params, &p); err != nil || len(p) == 0 {
					http.Error(w, "params", 400)
					return
				}
				var n uint64
				_, _ = fmt.Sscanf(fmt.Sprint(p[0]), "0x%x", &n)
				result = headers[n]
				if standby && n == 88 && standbyFork.Load() {
					result = &types.Header{Number: big.NewInt(88), Difficulty: big.NewInt(1), Extra: []byte("fork")}
				}
			case "eth_getTransactionReceipt":
				result = nil
			case "eth_sendRawTransaction":
				broadcasts.Add(1)
				result = "0x0"
			default:
				http.Error(w, "unknown method", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": result})
		}))
	}
	primaryServer := newServer(false)
	defer primaryServer.Close()
	standbyServer := newServer(true)
	defer standbyServer.Close()
	ctx := context.Background()
	primary, err := chain.NewClient(ctx, primaryServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	cfg, err := config.FromEnv(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	cfg.ChainID = 123
	cfg.RPCURL = primaryServer.URL
	cfg.RPCSecondaryURLs = []string{standbyServer.URL}
	cfg.WorkerAuditReadFailoverEnabled = true
	observer, err := workerAuditReadClient6400(ctx, cfg, primaryServer.URL, primary)
	if err != nil {
		t.Fatal(err)
	}
	primaryDown.Store(true)
	h, err := observer.BlockNumber(ctx)
	if err != nil || h != 100 {
		t.Fatalf("fallback height: %d / %v", h, err)
	}
	reader := observer.(interface {
		HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
	})
	head, err := reader.HeaderByNumber(ctx, big.NewInt(88))
	if err != nil || head == nil || head.Hash() != headers[88].Hash() {
		t.Fatalf("fallback header: %v / %v", head, err)
	}
	standbyFork.Store(true)
	if _, err := observer.BlockNumber(ctx); err == nil || !strings.Contains(err.Error(), "anchor") {
		t.Fatalf("forked standby accepted: %v", err)
	}
	standbyFork.Store(false)
	if err = observer.SendTransaction(ctx, nil); err == nil || !strings.Contains(err.Error(), "never broadcasts") || broadcasts.Load() != 0 {
		t.Fatalf("broadcast allowed: %v / %d", err, broadcasts.Load())
	}
	// The canonical audit inspector requires receipts; a pending transaction is
	// a semantic absence, never an authorization to rebroadcast it.
	_, err = observer.TransactionReceipt(ctx, common.HexToHash("0x6401"))
	if err == nil || broadcasts.Load() != 0 {
		t.Fatalf("pending receipt unexpectedly approved: %v", err)
	}
}

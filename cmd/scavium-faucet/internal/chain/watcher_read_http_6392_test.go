package chain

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
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestWatcherReadHTTP6392RecoverOn503OnlyWhenAnchored(t *testing.T) {
	headers := map[uint64]*types.Header{0: readHead6388(0, "genesis"), 88: readHead6388(88, "pinned")}
	for _, h := range headers {
		h.Difficulty = big.NewInt(1)
	}
	var down atomic.Bool
	var standbyCalls atomic.Int64
	newServer := func(standby bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !standby && down.Load() {
				http.Error(w, "temporarily offline", http.StatusServiceUnavailable)
				return
			}
			if standby {
				standbyCalls.Add(1)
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
				var params []any
				if err := json.Unmarshal(req.Params, &params); err != nil || len(params) == 0 {
					http.Error(w, "invalid", 400)
					return
				}
				var height uint64
				_, _ = fmt.Sscanf(fmt.Sprint(params[0]), "0x%x", &height)
				result = headers[height]
			case "eth_getTransactionReceipt":
				result = nil
			default:
				http.Error(w, "unknown method", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": result})
		}))
	}
	primary := newServer(false)
	defer primary.Close()
	secondary := newServer(true)
	defer secondary.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	selected, err := NewClient(ctx, primary.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer selected.Close()
	fallback, err := NewWatcherReadFallback6388(ctx, selected, []string{secondary.URL}, 123, 12)
	if err != nil {
		t.Fatalf("initial primary anchor: %v", err)
	}
	down.Store(true)
	height, err := fallback.BlockNumber(ctx)
	if err != nil || height != 100 {
		t.Fatalf("standby height=%d err=%v", height, err)
	}
	header, err := fallback.HeaderByNumber(ctx, big.NewInt(88))
	if err != nil || header == nil || header.Hash() != headers[88].Hash() {
		t.Fatalf("anchored header=%v err=%v", header, err)
	}
	if standbyCalls.Load() == 0 {
		t.Fatal("standby never queried")
	}
	// The read-only facade must not forward signed broadcasts to either node.
	if err = fallback.SendTransaction(ctx, nil); err == nil || !strings.Contains(err.Error(), "never broadcasts") {
		t.Fatal("broadcast attempted", err)
	}
	// A pending receipt is semantic NotFound; the primary must not be bypassed.
	down.Store(false)
	before := standbyCalls.Load()
	_, err = fallback.TransactionReceipt(ctx, common.Hash{})
	if err == nil || standbyCalls.Load() != before {
		t.Fatalf("missing receipt fell back: %v calls=%d->%d", err, before, standbyCalls.Load())
	}
}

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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A full Watcher receipt cycle over two actual go-ethereum JSON-RPC HTTP
// transports. The primary outage is simulated, never the operator's RPC.
// A real receipt can be read from an identity-fenced standby without ever
// sending or rebroadcasting through either transport.
func TestWatcherReadCycle6488_29HTTPFailoverAndDivergence(t *testing.T) {
	for _, diverge := range []bool{false, true} {
		t.Run(fmt.Sprintf("divergent=%t", diverge), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			txHash := common.HexToHash("0x648829")
			headers := map[uint64]*types.Header{}
			for _, n := range []uint64{0, 88, 98} {
				headers[n] = &types.Header{Number: new(big.Int).SetUint64(n), Difficulty: big.NewInt(1), Extra: []byte(fmt.Sprintf("chain-%d", n))}
			}
			receipt := &types.Receipt{TxHash: txHash, BlockHash: headers[98].Hash(), BlockNumber: big.NewInt(98), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, CumulativeGasUsed: 21000, Logs: []*types.Log{}}
			var primaryDown atomic.Bool
			var sends atomic.Int64
			var secondaryReads atomic.Int64
			makeNode := func(standby bool) *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						http.Error(w, "read-only", http.StatusMethodNotAllowed)
						return
					}
					var req struct {
						Method string            `json:"method"`
						ID     json.RawMessage   `json:"id"`
						Params []json.RawMessage `json:"params"`
					}
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
						http.Error(w, "bad", 400)
						return
					}
					if req.Method == "eth_sendRawTransaction" {
						sends.Add(1)
						http.Error(w, "broadcast forbidden", http.StatusForbidden)
						return
					}
					if !standby && primaryDown.Load() {
						http.Error(w, "primary offline", http.StatusServiceUnavailable)
						return
					}
					if standby {
						secondaryReads.Add(1)
					}
					var result any
					switch req.Method {
					case "eth_chainId":
						result = "0x7b"
					case "eth_blockNumber":
						result = "0x64"
					case "eth_getBlockByNumber":
						if len(req.Params) == 0 {
							http.Error(w, "bad height", 400)
							return
						}
						var heightRaw string
						if json.Unmarshal(req.Params[0], &heightRaw) != nil {
							http.Error(w, "bad height", 400)
							return
						}
						var height uint64
						if _, err := fmt.Sscanf(heightRaw, "0x%x", &height); err != nil {
							http.Error(w, "bad height", 400)
							return
						}
						h := headers[height]
						if h == nil {
							result = nil
						} else if standby && diverge && height == 88 {
							change := *h
							change.Extra = []byte("fork-88")
							result = &change
						} else {
							result = h
						}
					case "eth_getTransactionReceipt":
						result = receipt
					default:
						http.Error(w, "unexpected RPC", 400)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": result})
				}))
			}
			primary := makeNode(false)
			defer primary.Close()
			standby := makeNode(true)
			defer standby.Close()
			selected, err := NewClient(ctx, primary.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer selected.Close()
			fallback, err := NewWatcherReadFallback6388(ctx, selected, []string{standby.URL}, 123, 12)
			if err != nil {
				t.Fatal(err)
			}
			primaryDown.Store(true)
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-6488-29", TxHash: txHash}}}
			watcher := NewWatcher(store, fallback, WatcherConfig{PollInterval: time.Second, MinConfirmations: 1, BatchSize: 10}, nil)
			err = watcher.watchReceipts(ctx)
			if diverge {
				if err == nil || len(store.confirmed) != 0 || !strings.Contains(err.Error(), "anchor") {
					t.Fatalf("divergent standby incorrectly accepted: confirmed=%+v err=%v", store.confirmed, err)
				}
			} else if err != nil || len(store.confirmed) != 1 || store.confirmed[0].claimID != "claim-6488-29" {
				t.Fatalf("anchored secondary did not confirm: confirmed=%+v err=%v", store.confirmed, err)
			}
			if secondaryReads.Load() == 0 || sends.Load() != 0 {
				t.Fatalf("invalid RPC side effects: standby reads=%d sends=%d", secondaryReads.Load(), sends.Load())
			}
			if err = fallback.SendTransaction(ctx, nil); err == nil || sends.Load() != 0 {
				t.Fatalf("fallback exposed broadcast: %v", err)
			}
		})
	}
}

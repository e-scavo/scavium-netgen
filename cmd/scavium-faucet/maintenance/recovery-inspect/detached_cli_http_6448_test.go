package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// PX5.4 end-to-end local operator CLI -> two actual HTTP JSON-RPC servers:
// the marker is absent but a single verified signed journal still exists.
func TestDetachedJournalCLI6448ActualHTTPDualInspection(t *testing.T) {
	path, header, receipt := detachedFixture6445(t)
	header.Difficulty = big.NewInt(1)
	receipt.BlockHash = header.Hash()
	receipt.Type = 0
	receipt.Logs = []*types.Log{}
	receipt.CumulativeGasUsed = 21000
	genesis := &types.Header{Number: big.NewInt(0), Difficulty: big.NewInt(1), Extra: []byte("shared-genesis")}
	var forbidden atomic.Int32
	makeRPC := func() *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Method string            `json:"method"`
				Params []json.RawMessage `json:"params"`
				ID     json.RawMessage   `json:"id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad", 400)
				return
			}
			var out any
			switch req.Method {
			case "eth_chainId":
				out = "0x7a69"
			case "eth_blockNumber":
				out = "0x19"
			case "eth_getBlockByNumber":
				var number string
				if len(req.Params) > 0 {
					_ = json.Unmarshal(req.Params[0], &number)
				}
				if number == "0x0" {
					out = genesis
				} else {
					out = header
				}
			case "eth_getTransactionReceipt":
				out = receipt
			case "eth_sendRawTransaction":
				forbidden.Add(1)
				http.Error(w, "broadcast forbidden", http.StatusForbidden)
				return
			default:
				http.Error(w, "unexpected RPC method", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": out})
		}))
	}
	a, b := makeRPC(), makeRPC()
	defer a.Close()
	defer b.Close()
	var output bytes.Buffer
	err := run6410(context.Background(), []string{"--database", path, "--chain-id", "31337", "--rpc-url", a.URL, "--corroborate-rpc-url", b.URL, "--min-confirmations", "12"}, &output)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("unexpected result %v output=%s", err, &output)
	}
	var report Report6410
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "unresolved_signed" || !report.JournalVerified || report.MarkerPresent || report.RPC == nil || !report.RPC.Corroborated || report.Operator.Code != "detached_signed_receipt_manual_reconciliation" || report.Operator.PayoutAuthorized || report.Operator.FenceReleaseAuthorized {
		t.Fatalf("unsafe or missing detached CLI evidence: %+v", report)
	}
	if forbidden.Load() != 0 {
		t.Fatal("inspector sent transaction")
	}
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestRecoveryCLI6423RealHTTPReceiptCrossObservation(t *testing.T) {
	path, hash := signedRecoveryFixture6417(t)
	genesis := &types.Header{Number: big.NewInt(0), Difficulty: big.NewInt(1), Extra: []byte("genesis")}
	header := &types.Header{Number: big.NewInt(10), Difficulty: big.NewInt(1), Extra: []byte("canonical")}
	receipt := &types.Receipt{Type: 0, Status: types.ReceiptStatusSuccessful, CumulativeGasUsed: 21000, Logs: []*types.Log{}, TxHash: hash, GasUsed: 21000, BlockHash: header.Hash(), BlockNumber: big.NewInt(10)}
	var forbidden atomic.Int64
	newServer := func(wrongGenesis bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Method string            `json:"method"`
				Params []json.RawMessage `json:"params"`
				ID     json.RawMessage   `json:"id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad JSON", 400)
				return
			}
			var result any
			switch req.Method {
			case "eth_chainId":
				result = "0x7a69"
			case "eth_blockNumber":
				result = "0x19"
			case "eth_getBlockByNumber":
				var number string
				if len(req.Params) > 0 {
					_ = json.Unmarshal(req.Params[0], &number)
				}
				if number == "0x0" {
					if wrongGenesis {
						result = &types.Header{Number: big.NewInt(0), Difficulty: big.NewInt(1), Extra: []byte("wrong")}
					} else {
						result = genesis
					}
				} else {
					result = header
				}
			case "eth_getTransactionReceipt":
				result = receipt
			case "eth_sendRawTransaction":
				forbidden.Add(1)
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			default:
				http.Error(w, "unknown", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": result})
		}))
	}
	a, b := newServer(false), newServer(false)
	defer a.Close()
	defer b.Close()
	var out bytes.Buffer
	args := []string{"--database", path, "--chain-id", "31337", "--rpc-url", a.URL, "--corroborate-rpc-url", b.URL, "--min-confirmations", "12"}
	err := run6410(context.Background(), args, &out)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("unexpected result %v output=%s", err, &out)
	}
	var rep Report6410
	if err = json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.RPC == nil || rep.RPC.Status != "canonical_receipt_observed" || !rep.RPC.Corroborated || !rep.RPC.MeetsConfirmations {
		t.Fatalf("RPC HTTP evidence: %+v", rep)
	}
	if forbidden.Load() != 0 {
		t.Fatal("broadcast attempted")
	}
	// Keep this test intentionally asserting an unchanged, still blocked durable
	// recovery marker even after two HTTP RPCs corroborate canonical inclusion.
	fresh, err := inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) || fresh.TxHash != common.Hash(hash).Hex() {
		t.Fatalf("marker changed: %+v %v", fresh, err)
	}
}

func TestRecoveryCLI6424HTTPForkIsNotCorroboration(t *testing.T) {
	path, hash := signedRecoveryFixture6417(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10), Difficulty: big.NewInt(1), Extra: []byte("canonical")}
	receipt := &types.Receipt{Type: 0, Status: types.ReceiptStatusSuccessful, CumulativeGasUsed: 21000, Logs: []*types.Log{}, TxHash: hash, GasUsed: 21000, BlockHash: header.Hash(), BlockNumber: big.NewInt(10)}
	server := func(fork bool) *httptest.Server {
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
			var result any
			switch req.Method {
			case "eth_chainId":
				result = "0x7a69"
			case "eth_blockNumber":
				result = "0x19"
			case "eth_getBlockByNumber":
				var number string
				if len(req.Params) > 0 {
					_ = json.Unmarshal(req.Params[0], &number)
				}
				if number == "0x0" {
					extra := "genesis"
					if fork {
						extra = "foreign"
					}
					result = &types.Header{Number: big.NewInt(0), Difficulty: big.NewInt(1), Extra: []byte(extra)}
				} else {
					result = header
				}
			case "eth_getTransactionReceipt":
				result = receipt
			case "eth_sendRawTransaction":
				t.Error("CLI attempted broadcast")
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			default:
				http.Error(w, "unknown", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": result})
		}))
	}
	a, b := server(false), server(true)
	defer a.Close()
	defer b.Close()
	var out bytes.Buffer
	err = run6410(context.Background(), []string{"--database", path, "--chain-id", "31337", "--rpc-url", a.URL, "--corroborate-rpc-url", b.URL}, &out)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("fork approved: %v", err)
	}
	var report Report6410
	if err = json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.RPC == nil || report.RPC.Corroborated || report.RPC.Status != "rpc_disagreement" {
		t.Fatalf("fork accepted: %+v", report)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, after) {
		t.Fatalf("DB modified: %v", err)
	}
}

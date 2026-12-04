package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const tx6357 = "0x" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func receiptServer6357(t *testing.T, blockHash string, receiptHash string, blockHeight string, status string, pending bool) *httptest.Server {
	t.Helper()
	f := validFake6354()
	return newReceiptServer6357(t, f, blockHash, receiptHash, blockHeight, status, pending)
}
func newReceiptServer6357(t *testing.T, f *fakeRPC6354, blockHash, receiptHash, blockHeight, status string, pending bool) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Inspect with a clone while preserving request bytes for base fake handler.
		var req struct {
			Method string `json:"method"`
		}
		body := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(body)
		_ = json.Unmarshal(body, &req)
		r.Body = io.NopCloser(bytes.NewReader(body))
		if req.Method != "eth_getTransactionReceipt" && req.Method != "eth_getBlockByNumber" {
			f.serve(w, r)
			return
		}
		if req.Method == "eth_getBlockByNumber" {
			var params struct {
				Params []string `json:"params"`
			}
			_ = json.Unmarshal(body, &params)
			if len(params.Params) > 0 && params.Params[0] != "0x0" {
				writeJSON6357(w, map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"number": params.Params[0], "hash": blockHash}})
				return
			}
			f.serve(w, r)
			return
		}
		if pending {
			writeJSON6357(w, map[string]any{"jsonrpc": "2.0", "id": 1, "result": nil})
			return
		}
		writeJSON6357(w, map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{
			"transactionHash": tx6357, "blockNumber": blockHeight, "blockHash": receiptHash, "status": status,
		}})
	}))
	t.Cleanup(s.Close)
	return s
}
func TestRPCReceiptRehearsal6357(t *testing.T) {
	for _, tc := range []struct {
		name        string
		firstHash   string
		secondHash  string
		receiptHash string
		height      string
		status      string
		pending     bool
		want        error
	}{
		{name: "canonical", firstHash: stable6354, secondHash: stable6354, receiptHash: stable6354, height: "0x19", status: "0x1"},
		{name: "receipt-reorg", firstHash: stable6354, secondHash: stable6354, receiptHash: genesis6354, height: "0x19", status: "0x1", want: ErrCanonicalMismatch},
		{name: "endpoints-disagree", firstHash: stable6354, secondHash: genesis6354, receiptHash: stable6354, height: "0x19", status: "0x1", want: ErrCanonicalMismatch},
		{name: "not-enough-confirmations", firstHash: stable6354, secondHash: stable6354, receiptHash: stable6354, height: "0x1f", status: "0x1", want: ErrInsufficientHead},
		{name: "failed-transaction", firstHash: stable6354, secondHash: stable6354, receiptHash: stable6354, height: "0x19", status: "0x0", want: ErrReceiptFailed},
		{name: "pending-transaction", firstHash: stable6354, secondHash: stable6354, receiptHash: stable6354, height: "0x19", status: "0x1", pending: true, want: ErrRPCInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := receiptServer6357(t, tc.firstHash, tc.receiptHash, tc.height, tc.status, tc.pending)
			b := receiptServer6357(t, tc.secondHash, tc.receiptHash, tc.height, tc.status, tc.pending)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			report, err := runReceiptRehearsal(ctx, http.DefaultClient, a.URL, b.URL, 123, 6, tx6357)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err=%v want=%v", err, tc.want)
			}
			if tc.want == nil && (report.Receipt == nil || report.Receipt.BlockNumber != 25 || report.Receipt.TransactionHash != tx6357) {
				t.Fatalf("receipt %+v", report.Receipt)
			}
		})
	}
}

func writeJSON6357(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func receiptTimelineServer6373(t *testing.T) *httptest.Server {
	t.Helper()
	f := validFake6354()
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read", 400)
			return
		}
		var req struct {
			Method string `json:"method"`
		}
		if json.Unmarshal(body, &req) != nil {
			http.Error(w, "parse", 400)
			return
		}
		if req.Method == "eth_getTransactionReceipt" {
			n := reads.Add(1)
			block := "0x19"
			if n > 2 {
				block = "0x18"
			}
			writeJSON6357(w, map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{
				"transactionHash": tx6357, "blockNumber": block, "blockHash": stable6354, "status": "0x1",
			}})
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		f.serve(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestRPC6373ReceiptMustRemainStableBetweenSamples(t *testing.T) {
	a := receiptTimelineServer6373(t)
	b := receiptTimelineServer6373(t)
	_, err := runTimeline(context.Background(), http.DefaultClient, a.URL, b.URL, 123, 6, tx6357, 2, 0)
	if !errors.Is(err, ErrCanonicalMismatch) {
		t.Fatalf("receipt altered between valid snapshots: %v", err)
	}
}

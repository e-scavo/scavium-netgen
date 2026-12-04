package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// A persistent reorg can be invisible to two individually successful snapshots
// when both endpoints move to the same replacement fork between samples.
func timelineRPC6369(t *testing.T, move bool) *httptest.Server {
	t.Helper()
	var epoch atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
			ID     int               `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad JSON", 400)
			return
		}
		var result any
		switch req.Method {
		case "eth_chainId":
			if move {
				epoch.Add(1)
			}
			result = "0x7b"
		case "eth_blockNumber":
			result = "0x40"
		case "eth_getBlockByNumber":
			var number string
			if len(req.Params) > 0 {
				_ = json.Unmarshal(req.Params[0], &number)
			}
			hash := stable6354
			if number == "0x0" {
				hash = genesis6354
			} else if move && epoch.Load() >= 2 {
				hash = tx6357
			}
			result = map[string]any{"number": number, "hash": hash}
		default:
			http.Error(w, "unsupported method", 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
}
func TestTimeline6369StableAndSimulatedReorg(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reorg bool
		want  error
	}{{"stable", false, nil}, {"reorg-between-samples", true, ErrCanonicalMismatch}} {
		t.Run(tc.name, func(t *testing.T) {
			a := timelineRPC6369(t, tc.reorg)
			defer a.Close()
			b := timelineRPC6369(t, tc.reorg)
			defer b.Close()
			got, err := runTimeline(context.Background(), http.DefaultClient, a.URL, b.URL, 123, 6, "", 2, 0)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err=%v want=%v", err, tc.want)
			}
			if tc.want == nil && (len(got.Samples) != 2 || got.AnchorHeight != 58 || got.AnchorHash != stable6354 || !got.CrossChecked) {
				t.Fatalf("report=%+v", got)
			}
		})
	}
}
func TestTimeline6370CancellationAndLimits(t *testing.T) {
	a := timelineRPC6369(t, false)
	defer a.Close()
	for _, count := range []int{0, 101} {
		if _, err := runTimeline(context.Background(), http.DefaultClient, a.URL, "", 123, 6, "", count, 0); err == nil {
			t.Fatalf("accepted sample count %d", count)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := runTimeline(ctx, http.DefaultClient, a.URL, "", 123, 6, "", 2, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}

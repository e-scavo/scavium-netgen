package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const genesis6354 = "0x" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11" + "11"
const stable6354 = "0x" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22" + "22"

type fakeRPC6354 struct {
	chain     string
	head      string
	genesis   string
	stable    string
	malformed bool
	drift     bool
	readCount atomic.Int64
}

func (f *fakeRPC6354) serve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
		ID     int               `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad", 400)
		return
	}
	val := any(nil)
	switch req.Method {
	case "eth_chainId":
		val = f.chain
	case "eth_blockNumber":
		val = f.head
	case "eth_getBlockByNumber":
		var number string
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params[0], &number)
		}
		hash := f.stable
		if number == "0x0" {
			hash = f.genesis
		} else if f.drift && f.readCount.Add(1) >= 2 {
			hash = genesis6354
		}
		val = map[string]any{"number": number, "hash": hash}
	default:
		http.Error(w, "unknown", 400)
		return
	}
	if f.malformed && req.Method == "eth_getBlockByNumber" {
		val = map[string]any{"number": "0x99", "hash": "0xnotahash"}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": val})
}
func server6354(t *testing.T, f *fakeRPC6354) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(s.Close)
	return s
}
func validFake6354() *fakeRPC6354 {
	return &fakeRPC6354{chain: "0x7b", head: "0x20", genesis: genesis6354, stable: stable6354}
}
func TestRPCRehearsal6354(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*fakeRPC6354, *fakeRPC6354)
		single bool
		depth  uint64
		want   error
	}{
		{name: "two-matching", depth: 6},
		{name: "single-readonly", single: true, depth: 6},
		{name: "chain-mismatch", mutate: func(_, b *fakeRPC6354) { b.chain = "0x7c" }, depth: 6, want: ErrChainMismatch},
		{name: "genesis-mismatch", mutate: func(_, b *fakeRPC6354) { b.genesis = stable6354 }, depth: 6, want: ErrCanonicalMismatch},
		{name: "fork-stable", mutate: func(_, b *fakeRPC6354) { b.stable = genesis6354 }, depth: 6, want: ErrCanonicalMismatch},
		{name: "unstable-read", mutate: func(_, b *fakeRPC6354) { b.drift = true }, depth: 6, want: ErrCanonicalMismatch},
		{name: "lagging-head", mutate: func(_, b *fakeRPC6354) { b.head = "0x3" }, depth: 6, want: ErrInsufficientHead},
		{name: "malformed-header", mutate: func(_, b *fakeRPC6354) { b.malformed = true }, depth: 6, want: ErrRPCInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, b := validFake6354(), validFake6354()
			if tc.mutate != nil {
				tc.mutate(a, b)
			}
			sa := server6354(t, a)
			sb := server6354(t, b)
			secondary := sb.URL
			if tc.single {
				secondary = ""
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			report, err := runRehearsal(ctx, http.DefaultClient, sa.URL, secondary, 123, tc.depth)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if tc.want == nil {
				if report.ComparedHeight != 26 || report.StableHash != stable6354 || report.PrimaryHead != 32 {
					t.Fatalf("unexpected report: %+v", report)
				}
				if report.CrossChecked != (secondary != "") {
					t.Fatalf("crossCheck=%v", report.CrossChecked)
				}
			}
		})
	}
}
func TestRPCRehearsalRejectsBadArgs6355(t *testing.T) {
	for _, tc := range []struct {
		url   string
		chain uint64
		depth uint64
	}{
		{"", 123, 1}, {"file:///tmp/x", 123, 1}, {"https://example.test", 0, 1}, {"https://example.test", 123, 0},
	} {
		_, err := runRehearsal(context.Background(), http.DefaultClient, tc.url, "", tc.chain, tc.depth)
		if err == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := runRehearsal(ctx, http.DefaultClient, "https://example.test", "", 123, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	_ = fmt.Sprint(strings.Builder{})
}

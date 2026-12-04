package chain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Exercise the real go-ethereum HTTP transport, not only a mock factory.
// This is STARTUP selection, never an implicit retry of a signed transfer.
func TestRPCStartupHTTPFailover6383(t *testing.T) {
	primaryCalls, secondaryCalls := 0, 0
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		primaryCalls++
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	defer primary.Close()
	secondary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secondaryCalls++
		var req struct {
			Method string          `json:"method"`
			ID     json.RawMessage `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad", 400)
			return
		}
		if req.Method != "eth_chainId" {
			http.Error(w, "unexpected", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": "0x7b"})
	}))
	defer secondary.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	selected, err := NewValidatedClient(ctx, primary.URL, []string{secondary.URL}, 123)
	if err != nil {
		t.Fatalf("startup failover: %v", err)
	}
	defer selected.Client.Close()
	if selected.Index != 1 || selected.URL != secondary.URL || primaryCalls == 0 || secondaryCalls == 0 {
		t.Fatalf("wrong RPC selected: index=%d primaryCalls=%d secondaryCalls=%d", selected.Index, primaryCalls, secondaryCalls)
	}
}

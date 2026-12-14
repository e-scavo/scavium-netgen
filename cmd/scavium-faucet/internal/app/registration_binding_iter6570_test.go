package app

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

// Exercise the real app constructor and NewValidatedClient. A dry-run or a
// hand-bound mock AuthorityReader would hide the missing production interface.
func TestIter6570ProductionRegistrationBinding(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "registration-binding.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad JSON", 400)
			return
		}
		if req.Method != "eth_chainId" {
			t.Errorf("unexpected startup RPC %s (no worker/transfer permitted)", req.Method)
			http.Error(w, "unexpected RPC", 400)
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": hexutil.EncodeBig(big.NewInt(1987374788))}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.DryRun = false
	cfg.DatabasePath = path
	cfg.RPCURL = server.URL
	cfg.RPCSecondaryURLs = nil
	cfg.ChainID = 1987374788
	cfg.MinConfirmations = 1
	cfg.PrivateKeyHex = hexutil.Encode(crypto.FromECDSA(key))[2:]
	cfg.WorkerEnabled = false
	cfg.WatcherEnabled = false
	cfg.TokenAutoApprove = true
	var logs bytes.Buffer
	application, err := NewWithLogger(cfg, observability.NewLogger(&logs))
	if err != nil {
		t.Fatal(err)
	}
	if err := application.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, line := range bytes.Split(logs.Bytes(), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatal(err)
		}
		if entry["message"] != "token registration authority binding 6570" {
			continue
		}
		found++
		for _, field := range []string{"auto_approve", "authority_reader_available", "registration_reader_bound"} {
			if entry[field] != true {
				t.Fatalf("production binding %s=%v", field, entry[field])
			}
		}
	}
	if found != 1 {
		t.Fatalf("expected one startup binding event, got %d", found)
	}
}

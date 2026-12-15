package app

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
)

// Verify the actual configured application advertises the complete adapter on a local RPC fixture. No worker or broadcast is enabled.
func TestIter6572ProductionLifecycleBinding(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "owner-lifecycle-binding.db")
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
	cfg.PublicBaseURL = "https://faucet.fixture.invalid"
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
	resp := httptest.NewRecorder()
	application.Handler.ServeHTTP(resp, httptest.NewRequest("GET", "/api/v1/config", nil))
	if resp.Code != 200 {
		t.Fatal(resp.Code, resp.Body.String())
	}
	var decoded map[string]any
	if err = json.Unmarshal(resp.Body.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	cap, ok := decoded["owner_economic_lifecycle"].(map[string]any)
	if !ok || cap["enabled"] != true || cap["version"] != "6572" || cap["intent_audience"] != cfg.PublicBaseURL {
		t.Fatal(decoded)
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

// Actual startup, not only the resolver: a static alias must never take
// precedence over the durable identity of a managed/blocked registration.
func TestIter6572ProductionRejectsStaticAliases(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "owner-alias.db")
	s, e := testfixture.Open(t, path)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	now := time.Now().UTC()
	owner := common.HexToAddress("0x4321")
	contract := common.HexToAddress("0x1234")
	ch := domain.WalletChallenge{ID: "wch-startup-alias", Address: owner, Nonce: "nonce-alias", Message: "synthetic original proof", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	if _, e = s.CreateWalletChallenge(ctx, ch); e != nil {
		t.Fatal(e)
	}
	r := domain.FaucetTokenRegistration{ID: "reg-startup-alias", TokenID: "startup-managed", Symbol: "FIX", Name: "Fixture Token", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(1000000000000000000), DailyBudgetWei: big.NewInt(2000000000000000000), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: ch.ID, CreatedAt: now, UpdatedAt: now}
	ev := chain.AuthorityEvidence{ChainID: 1987374788, Block: 50, BlockHash: common.HexToHash("0x1234"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: r.Name, Symbol: r.Symbol, Decimals: 18, VerifiedAt: now}
	if _, e = s.CreateVerifiedTokenRegistrationWithChallenge(ctx, r, ev, now); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		name, id string
		address  common.Address
	}{{"id", "startup-managed", common.HexToAddress("0x8765")}, {"contract", "new-static-id", contract}} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Defaults()
			cfg.DryRun = true
			cfg.DatabasePath = path
			cfg.ChainID = 1987374788
			cfg.WorkerEnabled = false
			cfg.WatcherEnabled = false
			cfg.DefaultTokenID = tc.id
			cfg.Tokens = []config.TokenConfig{{ID: tc.id, Symbol: "FIX", Type: domain.TokenTypeERC20, Address: tc.address, Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(2)}}
			var logs bytes.Buffer
			application, e := NewWithLogger(cfg, observability.NewLogger(&logs))
			if application != nil {
				_ = application.Close(ctx)
			}
			if e == nil || !strings.Contains(e.Error(), "configured faucet token conflicts with owner lifecycle 6572") {
				t.Fatal("startup must reject alias", e)
			}
		})
	}
}

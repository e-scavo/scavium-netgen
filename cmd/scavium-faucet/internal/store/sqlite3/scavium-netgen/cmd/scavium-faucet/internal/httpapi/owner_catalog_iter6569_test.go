package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestIter6569HTTPDiscoveryAndSignedOwnerRoutes(t *testing.T) {
	ctx := context.Background()
	db, e := testfixture.Open(t, filepath.Join(t.TempDir(), "catalog.sqlite"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	key, e := crypto.GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	otherKey, e := crypto.GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	other := crypto.PubkeyToAddress(otherKey.PublicKey)
	token := domain.FaucetTokenCatalogEntry{ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9"), Decimals: 18, AmountWei: big.NewInt(100), DailyBudgetWei: big.NewInt(2000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"}
	if _, e = db.CreateFaucetToken(ctx, token); e != nil {
		t.Fatal(e)
	}
	cfg := config.Defaults()
	cfg.ChainID = 1987374788
	cfg.DefaultTokenID = "native"
	cfg.FaucetMode = "active"
	read := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	read.SetCampaignStore(db)
	proof := func(foreign bool) map[string]string {
		k, a := key, owner
		if foreign {
			k, a = otherKey, other
		}
		ch, e := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: a})
		if e != nil {
			t.Fatal(e)
		}
		sig, e := crypto.Sign(accounts.TextHash([]byte(ch.Message)), k)
		if e != nil {
			t.Fatal(e)
		}
		return map[string]string{"owner_address": a.Hex(), "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig)}
	}
	for _, c := range []domain.Campaign{{ID: "public-6569", Name: "Public", TokenID: token.ID, Scope: domain.CampaignScopePublic, Enabled: false, BudgetWei: big.NewInt(200)}, {ID: "private-6569", Name: "PRIVATE-NAME", TokenID: token.ID, Scope: domain.CampaignScopeInvite, Enabled: false, BudgetWei: big.NewInt(200)}} {
		p := proof(false)
		if e = db.RunOwnerCampaignWalletMutation(ctx, owner, p["wallet_challenge_id"], p["wallet_signature"], func(cctx context.Context) error {
			_, e := db.CreateOwnerCampaignWithAudit(cctx, owner, c, owner.Hex())
			return e
		}); e != nil {
			t.Fatal(e)
		}
	}
	h := NewHandler(Dependencies{ReadService: read, AdminService: admin.NewSQLiteReadAdminService(db), AdminToken: "admin-token-6569"})
	request := func(method, path string, body any, auth bool, want int) string {
		t.Helper()
		var b []byte
		if body != nil {
			b, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(b))
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		if auth {
			r.Header.Set("Authorization", "Bearer admin-token-6569")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s => %d want %d %s", method, strings.Split(path, "?")[0], w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	signed := func(path string, p map[string]string) string {
		q := url.Values{}
		for k, v := range p {
			q.Set(k, v)
		}
		return path + "?" + q.Encode()
	}
	if _, e := read.DiscoveryCampaigns6569(ctx, "sctest1", 50, 0, nil); e != nil {
		t.Fatalf("direct discovery: %v", e)
	}
	public := request(http.MethodGet, "/api/v1/catalog/campaigns?token_id=sctest1", nil, false, 200)
	if !strings.Contains(public, "public-6569") || strings.Contains(public, "PRIVATE-NAME") || strings.Contains(public, "private-6569") || strings.Contains(public, "budget_wei") || !strings.Contains(public, "campaign_disabled") {
		t.Fatal(public)
	}
	request(http.MethodGet, "/api/v1/catalog/campaigns?token_id=missing", nil, false, 404)
	request(http.MethodGet, "/api/v1/catalog/tokens?limit=1&limit=2", nil, false, 400)
	tokens := request(http.MethodGet, signed("/api/v1/wallet/tokens", proof(false)), nil, false, 200)
	if !strings.Contains(tokens, "sctest1") || !strings.Contains(tokens, "legacy") {
		t.Fatal(tokens)
	}
	foreign := request(http.MethodGet, signed("/api/v1/wallet/tokens", proof(true)), nil, false, 200)
	if strings.Contains(foreign, "sctest1") {
		t.Fatal("foreign token leaked")
	}
	path := "/api/v1/wallet/campaigns/private-6569/invitations"
	request(http.MethodGet, signed(path, proof(true)), nil, false, 404)
	body := proof(false)
	body["action"] = "create"
	body["request_key"] = "http-invite-6569"
	body["code"] = strings.Repeat("b", 32)
	raw := map[string]any{}
	for k, v := range body {
		raw[k] = v
	}
	raw["max_uses"] = 2
	request(http.MethodPost, path, raw, false, 200)
	request(http.MethodPost, path, raw, false, 401)
	inv := request(http.MethodGet, signed(path, proof(false)), nil, false, 200)
	if !strings.Contains(inv, strings.Repeat("b", 32)) {
		t.Fatal(inv)
	}
	request(http.MethodGet, signed("/api/v1/wallet/campaigns/private-6569/claims", proof(false)), nil, false, 200)
	request(http.MethodGet, "/api/v1/admin/publication?token_id=sctest1", nil, false, 401)
	request(http.MethodGet, "/api/v1/admin/publication?token_id=sctest1", nil, true, 200)
}

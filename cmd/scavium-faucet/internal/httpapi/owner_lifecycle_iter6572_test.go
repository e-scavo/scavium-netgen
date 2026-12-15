package httpapi

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type lifecycleHTTPRPC6572 struct{ registrationAuthority6570 }

func (lifecycleHTTPRPC6572) TransactionByHash(context.Context, common.Hash) (*types.Transaction, bool, error) {
	return nil, true, nil
}
func (lifecycleHTTPRPC6572) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return nil, nil
}
func (lifecycleHTTPRPC6572) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return big.NewInt(10000000000), nil
}
func (lifecycleHTTPRPC6572) SuggestGasPrice(context.Context) (*big.Int, error) {
	return big.NewInt(1000), nil
}
func (m lifecycleHTTPRPC6572) CallContract(ctx context.Context, msg ethereum.CallMsg, n *big.Int) ([]byte, error) {
	if len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]) {
		return common.LeftPadBytes(big.NewInt(2000000000000000000).Bytes(), 32), nil
	}
	return m.registrationAuthority6570.CallContract(ctx, msg, n)
}

func TestIter6572ManagedHTTPDraftReceiptHold(t *testing.T) {
	ctx := context.Background()
	f := registrationSetup6570(t)
	rec := f.post(ctx, f.body())
	if rec.Code != 202 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	rpc := lifecycleHTTPRPC6572{registrationAuthority6570{owner: f.owner}}
	p := funding.NewProcessor(f.store, rpc, rpc, common.HexToAddress("0x1234"), 1987374788, 1, nil)
	a, e := sqlite.NewOwnerLifecycle6572(ctx, f.store, p, "https://fixture.scavium.example", common.Hash{})
	if e != nil {
		t.Fatal(e)
	}
	f.handler = NewHandler(Dependencies{ReadService: f.read, AdminService: admin.NewSQLiteReadAdminService(f.store), CampaignFunding6562: p, OwnerLifecycle6572: a, AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "fixture-admin", admin.RoleViewer: "fixture-viewer"}})
	request := func(method, path string, body any, token string, want int) map[string]any {
		t.Helper()
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d != %d: %s", method, strings.Split(path, "?")[0], w.Code, want, w.Body.String())
		}
		var m map[string]any
		d := json.NewDecoder(w.Body)
		d.UseNumber()
		if e := d.Decode(&m); e != nil {
			t.Fatal(e)
		}
		return m
	}
	get := func(path string) map[string]any {
		ch, sig := f.proof(f.key)
		q := url.Values{"owner_address": {f.owner.Hex()}, "wallet_challenge_id": {ch}, "wallet_signature": {sig}}
		return request("GET", path+"?"+q.Encode(), nil, "", 200)
	}
	tokens := get("/api/v1/wallet/tokens")["tokens"].([]any)
	if len(tokens) != 1 {
		t.Fatal(tokens)
	}
	l := tokens[0].(map[string]any)["owner_lifecycle"].(map[string]any)
	if l["state"] != "preparation" || l["distribution_enabled"] != false {
		t.Fatal(l)
	}
	i := ownerintent.Intent{"protocol": "scavium-faucet-owner-intent/6572", "audience": "https://fixture.scavium.example", "chain_id": "1987374788", "owner_address": strings.ToLower(f.owner.Hex()), "operation": "campaign_create", "resource_type": "campaign", "resource_id": "managed-http-draft", "request_key": "http-draft-key", "token_id": registrationToken6570, "registration_id": l["registration_id"].(string), "token_contract": strings.ToLower(registrationContract6570.Hex()), "token_type": "erc20", "decimals": "18", "amount_wei": "1000000000000000000", "daily_budget_wei": "2000000000000000000", "name": "Draft HTTP", "scope": "public", "budget_wei": "2000000000000000000", "enabled": "false", "starts_at": "", "ends_at": "", "expected_token_version": l["resource_version"].(string)}
	generic, gsig := f.proof(f.key)
	issued := request("POST", "/api/v1/faucet/wallet/intent-challenge", map[string]any{"owner_address": f.owner.Hex(), "wallet_challenge_id": generic, "wallet_signature": gsig, "intent": i}, "", 201)
	raw, _ := json.Marshal(issued)
	var ch ownerintent.Challenge
	if e = json.Unmarshal(raw, &ch); e != nil || ch.Validate() != nil {
		t.Fatal(e, issued)
	}
	sig, e := crypto.Sign(accounts.TextHash([]byte(ch.Message)), f.key)
	if e != nil {
		t.Fatal(e)
	}
	body := map[string]any{"id": i["resource_id"], "name": i["name"], "token_id": i["token_id"], "scope": i["scope"], "budget_wei": i["budget_wei"], "enabled": false, "starts_at": "", "ends_at": "", "owner_address": f.owner.Hex(), "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + hex.EncodeToString(sig), "request_key": i["request_key"], "expected_token_version": i["expected_token_version"]}
	body["budget_wei"] = "3000000000000000000"
	request("POST", "/api/v1/wallet/campaigns", body, "", 401)
	body["budget_wei"] = i["budget_wei"]
	created := request("POST", "/api/v1/wallet/campaigns", body, "", 201)
	if created["ID"] != i["resource_id"] || created["Enabled"] != false {
		t.Fatal(created)
	}
	receipt := created["operation_receipt"].(map[string]any)
	if receipt["request_sha256"] != ch.RequestSHA256 || receipt["intent_sha256"] != ch.IntentSHA256 || receipt["status"] != "committed" {
		t.Fatal(receipt)
	}
	request("POST", "/api/v1/wallet/campaigns", body, "", 401)
	recovered := get("/api/v1/wallet/operations/" + i["request_key"])
	if recovered["status"] != "committed" || recovered["request_sha256"] != ch.RequestSHA256 {
		t.Fatal(recovered)
	}
	snap := get("/api/v1/wallet/campaigns/managed-http-draft/funding")
	policy := snap["deposit_policy"].(map[string]any)
	if policy["can_credit_erc20"] != true || policy["policy_id"] == nil {
		t.Fatal(snap)
	}
	request("POST", "/api/v1/admin/tokens/"+registrationToken6570+"/enable-verified", map[string]any{}, "fixture-admin", 409)
	adminPath := "/api/v1/admin/owner-lifecycle/token/" + registrationToken6570
	request("GET", adminPath, nil, "fixture-viewer", 403)
	ast := request("GET", adminPath, nil, "fixture-admin", 200)
	held := request("PUT", adminPath, map[string]any{"action": "hold", "reason": "fixture hold", "request_key": "http-hold", "expected_version": ast["resource_version"]}, "fixture-admin", 200)
	if held["held"] != true {
		t.Fatal(held)
	}
	snap = get("/api/v1/wallet/campaigns/managed-http-draft/funding")
	if snap["deposit_policy"].(map[string]any)["can_credit_erc20"] != false {
		t.Fatal(snap)
	}
	recovered = get("/api/v1/faucet/wallet/operations/" + i["request_key"])
	if recovered["status"] != "superseded" {
		t.Fatal(recovered)
	}
}

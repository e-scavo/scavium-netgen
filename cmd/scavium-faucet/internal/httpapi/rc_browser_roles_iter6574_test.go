package httpapi

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const walletOrigin6574 = "https://wallet.example"

func headerHasToken6574(raw, token string) bool {
	for _, part := range strings.Split(raw, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

// These expectations come from the frozen routes, not from the CORS helper.
// Both aliases must work from an allowed browser origin. Preflight must never
// advertise PUT for the claim, admin, collection or other unsupported paths.
func TestIter6574WalletBrowserPreflight(t *testing.T) {
	h := NewHandler(Dependencies{CORSOrigins: []string{walletOrigin6574}, WalletAllowedOrigins: []string{walletOrigin6574}})
	for _, prefix := range []string{"/api/v1/", "/api/v1/faucet/"} {
		for _, tc := range []struct {
			path string
			put  bool
		}{
			{"wallet/campaigns/draft-a", true}, {"wallet/tokens/token-a", true},
			{"wallet/tokens/register", false}, {"wallet/tokens", false}, {"wallet/campaigns", false},
			{"wallet/campaigns/draft-a/invitations", false}, {"wallet/campaigns/draft-a/allowlist", false},
			{"wallet/campaigns/draft-a/funding/deposits", false}, {"wallet/tokens/token-a/disable", false},
			{"wallet/operations/key-a", false}, {"wallet/intent-challenge", false},
			{"wallet/campaigns/draft-a/", false}, {"wallet/campaigns/draft%2Fa", false},
			{"claim", false}, {"claim-result", false}, {"catalog/tokens", false},
		} {
			for _, origin := range []string{walletOrigin6574, walletOrigin6574 + ".invalid"} {
				t.Run(prefix+tc.path+"/"+origin, func(t *testing.T) {
					req := httptest.NewRequest(http.MethodOptions, prefix+tc.path, nil)
					req.Header.Set("Origin", origin)
					req.Header.Set("Access-Control-Request-Method", "PUT")
					req.Header.Set("Access-Control-Request-Headers", "content-type")
					rec := httptest.NewRecorder()
					h.ServeHTTP(rec, req)
					if rec.Code != 204 || rec.Body.Len() != 0 {
						t.Fatal("preflight executed handler", rec.Code)
					}
					allowed := origin == walletOrigin6574
					if got := rec.Header().Get("Access-Control-Allow-Origin"); (allowed && got != origin) || (!allowed && got != "") {
						t.Fatal("origin changed", got)
					}
					if headerHasToken6574(rec.Header().Get("Access-Control-Allow-Methods"), "PUT") != (allowed && tc.put) {
						t.Fatal("incorrect PUT advertisement", rec.Header())
					}
					if allowed && (!headerHasToken6574(rec.Header().Get("Access-Control-Allow-Headers"), "Content-Type") || !headerHasToken6574(rec.Header().Get("Vary"), "Origin")) {
						t.Fatal("required preflight headers missing", rec.Header())
					}
					if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
						t.Fatal("credentialed CORS widened")
					}
				})
			}
		}
	}
}

func TestIter6574BrowserSignedOwnerAndAdminRoles(t *testing.T) {
	ctx := context.Background()
	f := registrationSetup6570(t)
	if rec := f.post(ctx, f.body()); rec.Code != 202 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	rpc := lifecycleHTTPRPC6572{registrationAuthority6570{owner: f.owner}}
	p := funding.NewProcessor(f.store, rpc, rpc, common.HexToAddress("0x1234"), 1987374788, 1, nil)
	a, err := sqlite.NewOwnerLifecycle6572(ctx, f.store, p, "https://fixture.scavium.example", common.Hash{})
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Dependencies{ReadService: f.read, AdminService: admin.NewSQLiteReadAdminService(f.store), CampaignFunding6562: p, OwnerLifecycle6572: a,
		CORSOrigins: []string{walletOrigin6574}, WalletAllowedOrigins: []string{walletOrigin6574},
		AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "fixture-admin", admin.RoleOperator: "fixture-op", admin.RoleViewer: "fixture-viewer"}})
	request := func(method, path, origin, token string, body any, want int) *httptest.ResponseRecorder {
		t.Helper()
		var raw []byte
		if body != nil {
			raw, err = json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if method == "OPTIONS" {
			req.Header.Set("Access-Control-Request-Method", "PUT")
			req.Header.Set("Access-Control-Request-Headers", "content-type")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s => %d (want %d): %s", method, path, rec.Code, want, rec.Body.String())
		}
		return rec
	}
	decode := func(rec *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var m map[string]any
		d := json.NewDecoder(rec.Body)
		d.UseNumber()
		if e := d.Decode(&m); e != nil {
			t.Fatal(e)
		}
		return m
	}
	getOwner := func(path string) map[string]any {
		t.Helper()
		id, sig := f.proof(f.key)
		return decode(request("GET", path+"?owner_address="+f.owner.Hex()+"&wallet_challenge_id="+id+"&wallet_signature="+sig, walletOrigin6574, "", nil, 200))
	}
	token := getOwner("/api/v1/wallet/tokens")["tokens"].([]any)[0].(map[string]any)
	l := token["owner_lifecycle"].(map[string]any)
	intent := ownerintent.Intent{"protocol": "scavium-faucet-owner-intent/6572", "audience": "https://fixture.scavium.example", "chain_id": "1987374788", "owner_address": strings.ToLower(f.owner.Hex()), "operation": "campaign_create", "resource_type": "campaign", "resource_id": "rc-browser-draft", "request_key": "rc-browser-create", "token_id": registrationToken6570, "registration_id": l["registration_id"].(string), "token_contract": strings.ToLower(registrationContract6570.Hex()), "token_type": "erc20", "decimals": "18", "amount_wei": "1000000000000000000", "daily_budget_wei": "2000000000000000000", "name": "RC browser draft", "scope": "public", "budget_wei": "2000000000000000000", "enabled": "false", "starts_at": "", "ends_at": "", "expected_token_version": l["resource_version"].(string)}
	execute := func(i ownerintent.Intent, method, path string, status int) map[string]any {
		t.Helper()
		id, sig := f.proof(f.key)
		rec := request("POST", "/api/v1/wallet/intent-challenge", walletOrigin6574, "", map[string]any{"owner_address": f.owner.Hex(), "wallet_challenge_id": id, "wallet_signature": sig, "intent": i}, 201)
		var ch ownerintent.Challenge
		if e := json.Unmarshal(rec.Body.Bytes(), &ch); e != nil || ch.Validate() != nil {
			t.Fatal("invalid intent challenge", e)
		}
		signed, e := crypto.Sign(accounts.TextHash([]byte(ch.Message)), f.key)
		if e != nil {
			t.Fatal(e)
		}
		b := map[string]any{"id": i["resource_id"], "name": i["name"], "token_id": i["token_id"], "scope": i["scope"], "budget_wei": i["budget_wei"], "enabled": false, "starts_at": "", "ends_at": "", "owner_address": f.owner.Hex(), "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + hex.EncodeToString(signed), "request_key": i["request_key"], "expected_token_version": i["expected_token_version"]}
		if method == "PUT" {
			b["expected_updated_at"] = i["expected_updated_at"]
			b["expected_version"] = i["expected_version"]
			pre := request("OPTIONS", path, walletOrigin6574, "", nil, 204)
			if !headerHasToken6574(pre.Header().Get("Access-Control-Allow-Methods"), "PUT") {
				t.Fatal("browser blocks signed edit")
			}
			request(method, path, walletOrigin6574+".invalid", "", b, 403)
		}
		result := decode(request(method, path, walletOrigin6574, "", b, status))
		if result["operation_receipt"].(map[string]any)["request_sha256"] != ch.RequestSHA256 {
			t.Fatal("receipt mismatch")
		}
		request(method, path, walletOrigin6574, "", b, 401)
		return result
	}
	execute(intent, "POST", "/api/v1/wallet/campaigns", 201)
	camp := getOwner("/api/v1/wallet/campaigns")["campaigns"].([]any)[0].(map[string]any)
	cl := camp["owner_lifecycle"].(map[string]any)
	intent["operation"] = "campaign_update"
	intent["request_key"] = "rc-browser-edit"
	intent["scope"] = "allowlist"
	intent["name"] = "RC browser edited"
	intent["expected_version"] = cl["resource_version"].(string)
	intent["expected_updated_at"] = camp["UpdatedAt"].(string)
	edited := execute(intent, "PUT", "/api/v1/faucet/wallet/campaigns/rc-browser-draft", 200)
	if edited["Scope"] != "allowlist" || edited["Enabled"] != false {
		t.Fatal("draft edit changed authorization", edited)
	}
	if got := getOwner("/api/v1/wallet/operations/rc-browser-edit"); got["status"] != "committed" {
		t.Fatal("edit recovery failed", got)
	}
	// The catalog metadata PUT is the other browser-only blocker. Exercise a
	// real generic owner proof, deny a foreign origin before the proof is spent,
	// and ensure metadata cannot enable the managed token.
	metaPath := "/api/v1/wallet/tokens/" + registrationToken6570
	id, sig := f.proof(f.key)
	metadata := map[string]any{"owner_address": f.owner.Hex(), "wallet_challenge_id": id, "wallet_signature": sig, "action": "update", "request_key": "rc-browser-metadata", "description": "Browser fixture metadata"}
	pre := request("OPTIONS", metaPath, walletOrigin6574, "", nil, 204)
	if !headerHasToken6574(pre.Header().Get("Access-Control-Allow-Methods"), "PUT") {
		t.Fatal("browser blocks token metadata")
	}
	request("PUT", metaPath, walletOrigin6574+".invalid", "", metadata, 403)
	if got := decode(request("PUT", metaPath, walletOrigin6574, "", metadata, 200)); got["status"] != "ok" {
		t.Fatal("metadata result", got)
	}
	request("PUT", metaPath, walletOrigin6574, "", metadata, 401)
	updatedToken := getOwner("/api/v1/wallet/tokens")["tokens"].([]any)[0].(map[string]any)
	if updatedToken["description"] != "Browser fixture metadata" || updatedToken["distribution_enabled"] != false {
		t.Fatal("metadata mutation altered distribution or was not saved", updatedToken)
	}
	// Exact independent role expectations for the new administration surface;
	// negative PUTs use only temporary SQLite and never perform a real action.
	for _, path := range []string{"/api/v1/admin/owner-lifecycle/token/" + registrationToken6570, "/api/v1/admin/owner-lifecycle/campaign/rc-browser-draft", "/api/v1/admin/publication?token_id=" + registrationToken6570} {
		before := request("GET", path, "", "fixture-admin", nil, 200).Body.String()
		for _, role := range []struct {
			token string
			want  int
		}{{"", 401}, {"wrong-token", 401}, {"fixture-op", 403}, {"fixture-viewer", 403}} {
			request("GET", path, "", role.token, nil, role.want)
			request("PUT", path, "", role.token, map[string]any{}, role.want)
		}
		pre := request("OPTIONS", path, walletOrigin6574, "", nil, 401)
		if pre.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("admin exposed to browser cross-origin")
		}
		if after := request("GET", path, "", "fixture-admin", nil, 200).Body.String(); before != after {
			t.Fatal("denied requests changed state")
		}
	}
}

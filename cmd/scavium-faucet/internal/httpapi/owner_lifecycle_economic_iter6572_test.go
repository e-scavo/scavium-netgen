package httpapi

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Synthetic RPC: no method capable of broadcasting a transaction.
type lifecycleEconomicHTTPRPC6572 struct {
	lifecycleHTTPRPC6572
	tx                *types.Transaction
	receipt           *types.Receipt
	failBalances      bool
	failAfterReceipts int
	receipts          int
}

func (r *lifecycleEconomicHTTPRPC6572) TransactionByHash(_ context.Context, h common.Hash) (*types.Transaction, bool, error) {
	if r.tx == nil || r.tx.Hash() != h {
		return nil, false, errors.New("fixture unknown transaction")
	}
	return r.tx, false, nil
}
func (r *lifecycleEconomicHTTPRPC6572) TransactionReceipt(_ context.Context, h common.Hash) (*types.Receipt, error) {
	if r.receipt == nil || r.receipt.TxHash != h {
		return nil, errors.New("fixture unknown receipt")
	}
	r.receipts++
	return r.receipt, nil
}
func (r *lifecycleEconomicHTTPRPC6572) BalanceAt(ctx context.Context, a common.Address, n *big.Int) (*big.Int, error) {
	if r.failBalances || r.failAfterReceipts > 0 && r.receipts >= r.failAfterReceipts {
		return nil, errors.New("fixture snapshot unavailable")
	}
	return r.lifecycleHTTPRPC6572.BalanceAt(ctx, a, n)
}
func (r *lifecycleEconomicHTTPRPC6572) deposit(t *testing.T, f *registrationFixture6570, distributor common.Address, asset string, amount *big.Int, nonce uint64) string {
	t.Helper()
	target := distributor
	value := new(big.Int).Set(amount)
	var data []byte
	var logs []*types.Log
	if asset == "erc20" {
		target = registrationContract6570
		value.SetInt64(0)
		data = make([]byte, 68)
		copy(data, []byte{0xa9, 5, 0x9c, 0xbb})
		copy(data[16:36], distributor.Bytes())
		amount.FillBytes(data[36:])
		logs = []*types.Log{{Address: target, Topics: []common.Hash{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(f.owner.Bytes()), common.BytesToHash(distributor.Bytes())}, Data: common.LeftPadBytes(amount.Bytes(), 32)}}
	}
	tx, e := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: nonce, To: &target, Value: value, GasPrice: big.NewInt(1000), Gas: 100000, Data: data}), types.LatestSignerForChainID(big.NewInt(1987374788)), f.key)
	if e != nil {
		t.Fatal(e)
	}
	r.tx = tx
	r.receipts = 0
	r.receipt = &types.Receipt{TxHash: tx.Hash(), Status: 1, BlockNumber: big.NewInt(50), BlockHash: common.HexToHash("0x6570"), Logs: logs}
	return strings.ToLower(tx.Hash().Hex())
}

func TestIter6572ManagedHTTPEconomicRecovery(t *testing.T) {
	ctx := context.Background()
	f := registrationSetup6570(t)
	rec := f.post(ctx, f.body())
	if rec.Code != 202 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	rpc := &lifecycleEconomicHTTPRPC6572{lifecycleHTTPRPC6572: lifecycleHTTPRPC6572{registrationAuthority6570{owner: f.owner}}}
	distributor := common.HexToAddress("0x1234")
	p := funding.NewProcessor(f.store, rpc, rpc, distributor, 1987374788, 1, nil)
	a, e := sqlite.NewOwnerLifecycle6572(ctx, f.store, p, "https://fixture.scavium.example", common.Hash{})
	if e != nil {
		t.Fatal(e)
	}
	f.handler = NewHandler(Dependencies{ReadService: f.read, AdminService: admin.NewSQLiteReadAdminService(f.store), CampaignFunding6562: p, OwnerLifecycle6572: a, AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "fixture-admin"}})
	request := func(method, path string, body any, adminToken string, want int) map[string]any {
		t.Helper()
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		q := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if body != nil {
			q.Header.Set("Content-Type", "application/json")
		}
		if adminToken != "" {
			q.Header.Set("Authorization", "Bearer "+adminToken)
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, q)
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
	getWith := func(path string, extra url.Values, want int) map[string]any {
		t.Helper()
		ch, sig := f.proof(f.key)
		q := url.Values{"owner_address": {f.owner.Hex()}, "wallet_challenge_id": {ch}, "wallet_signature": {sig}}
		for k, v := range extra {
			q[k] = v
		}
		return request("GET", path+"?"+q.Encode(), nil, "", want)
	}
	get := func(path string) map[string]any { return getWith(path, nil, 200) }
	const campaign = "economic-http-draft"
	base := "/api/v1/wallet/campaigns/" + campaign
	tokenPath := "/api/v1/wallet/tokens/" + registrationToken6570
	token := func() map[string]any {
		return get("/api/v1/wallet/tokens")["tokens"].([]any)[0].(map[string]any)["owner_lifecycle"].(map[string]any)
	}
	campaignState := func() map[string]any { return get("/api/v1/wallet/campaigns")["campaigns"].([]any)[0].(map[string]any) }
	initial := token()
	checkLifecycleWire6572(t, "token_preparation", get("/api/v1/wallet/tokens"))
	checkLifecycleWire6572(t, "recovery_never_issued", get("/api/v1/wallet/operations/unissued-key"))
	checkLifecycleWire6572(t, "error_invalid_request_key", getWith("/api/v1/wallet/operations/invalid,key", nil, 400))
	intent := func(op, typ, id, key string, fields map[string]string) ownerintent.Intent {
		i := ownerintent.Intent{"protocol": "scavium-faucet-owner-intent/6572", "audience": "https://fixture.scavium.example", "chain_id": "1987374788", "owner_address": strings.ToLower(f.owner.Hex()), "operation": op, "resource_type": typ, "resource_id": id, "request_key": key, "token_id": registrationToken6570, "registration_id": initial["registration_id"].(string), "token_contract": strings.ToLower(registrationContract6570.Hex()), "token_type": "erc20", "decimals": "18", "amount_wei": "1000000000000000000", "daily_budget_wei": "2000000000000000000"}
		for k, v := range fields {
			i[k] = v
		}
		return i
	}
	issue := func(i ownerintent.Intent) (ownerintent.Challenge, map[string]any) {
		t.Helper()
		ch, sig := f.proof(f.key)
		issued := request("POST", "/api/v1/wallet/intent-challenge", map[string]any{"owner_address": f.owner.Hex(), "wallet_challenge_id": ch, "wallet_signature": sig, "intent": i}, "", 201)
		raw, _ := json.Marshal(issued)
		var c ownerintent.Challenge
		if e := json.Unmarshal(raw, &c); e != nil || c.Validate() != nil {
			t.Fatal(e, issued)
		}
		s, e := crypto.Sign(accounts.TextHash([]byte(c.Message)), f.key)
		if e != nil {
			t.Fatal(e)
		}
		body := map[string]any{"owner_address": f.owner.Hex(), "wallet_challenge_id": c.ID, "wallet_signature": "0x" + hex.EncodeToString(s)}
		for _, k := range ownerLifecycleOperationFields6572(i["operation"]) {
			switch k {
			case "id":
				body[k] = i["resource_id"]
			case "enabled":
				body[k] = false
			default:
				body[k] = i[k]
			}
		}
		return c, body
	}
	i := intent("campaign_create", "campaign", campaign, "economic-draft", map[string]string{"name": "Economic draft", "scope": "public", "budget_wei": "2000000000000000000", "enabled": "false", "starts_at": "", "ends_at": "", "expected_token_version": initial["resource_version"].(string)})
	_, body := issue(i)
	created := request("POST", "/api/v1/wallet/campaigns", body, "", 201)
	checkLifecycleWire6572(t, "mutation_campaign_create", created)
	checkLifecycleWire6572(t, "campaign_draft", get("/api/v1/wallet/campaigns"))
	checkLifecycleWire6572(t, "error_resource_not_found", getWith("/api/v1/wallet/campaigns/missing-draft/funding", nil, 404))
	campaignLC := func() map[string]any { return campaignState()["owner_lifecycle"].(map[string]any) }
	enableToken := func(key string) ownerintent.Intent {
		return intent("token_enable_verified", "token", registrationToken6570, key, map[string]string{"expected_version": token()["resource_version"].(string), "campaign_id": campaign, "expected_campaign_version": campaignLC()["resource_version"].(string)})
	}
	_, body = issue(enableToken("unfunded-token"))
	out := request("POST", tokenPath+"/enable-verified", body, "", 409)
	if out["code"] != "campaign_funding_insufficient" {
		t.Fatal(out)
	}
	for n, want := range []int{422, 503} {
		policy := get(base + "/funding")["deposit_policy"].(map[string]any)
		hash := rpc.deposit(t, f, common.HexToAddress("0x9999"), "scv", big.NewInt(300000000), uint64(90+n))
		dep := intent("funding_deposit", "campaign", campaign, "deposit:"+hash, map[string]string{"asset": "scv", "tx_hash": hash, "origin_policy_id": policy["policy_id"].(string), "policy_id": policy["policy_id"].(string), "policy_revision": policy["revision"].(string), "policy_expires_at": policy["expires_at"].(string), "erc20_recipient": policy["erc20_recipient"].(string), "scv_recipient": policy["scv_recipient"].(string), "min_canonical_confirmations": fmt.Sprint(policy["min_canonical_confirmations"])})
		_, b := issue(dep)
		if want == 503 {
			rpc.tx = nil
		}
		errorBody := request("POST", base+"/funding/deposits", b, "", want)
		code := "funding_deposit_invalid"
		if want == 503 {
			code = "owner_lifecycle_unavailable"
		}
		if errorBody["code"] != code {
			t.Fatal(errorBody)
		}
		checkLifecycleWire6572(t, "error_"+code, errorBody)
		recovered := get("/api/v1/wallet/operations/deposit:" + hash)
		if recovered["status"] != "not_committed" || recovered["execution_state"] != "aborted" {
			t.Fatal(recovered)
		}
		checkLifecycleWire6572(t, "recovery_aborted", recovered)
	}
	for n, asset := range []string{"erc20", "scv"} {
		policy := get(base + "/funding")["deposit_policy"].(map[string]any)
		if policy["can_credit_erc20"] != true || policy["can_credit_scv"] != true {
			t.Fatal(policy)
		}
		amount := big.NewInt(1000000000000000000)
		if asset == "scv" {
			amount = big.NewInt(300000000)
		}
		hash := rpc.deposit(t, f, distributor, asset, amount, uint64(n+1))
		key := "deposit:" + hash
		dep := intent("funding_deposit", "campaign", campaign, key, map[string]string{"asset": asset, "tx_hash": hash, "origin_policy_id": policy["policy_id"].(string), "policy_id": policy["policy_id"].(string), "policy_revision": policy["revision"].(string), "policy_expires_at": policy["expires_at"].(string), "erc20_recipient": policy["erc20_recipient"].(string), "scv_recipient": policy["scv_recipient"].(string), "min_canonical_confirmations": fmt.Sprint(policy["min_canonical_confirmations"])})
		ch, b := issue(dep)
		// Substitute a generic proof: managed economic writer must reject it.
		generic, gsig := f.proof(f.key)
		bad := map[string]any{}
		for k, v := range b {
			bad[k] = v
		}
		bad["wallet_challenge_id"], bad["wallet_signature"] = generic, gsig
		request("POST", base+"/funding/deposits", bad, "", 401)
		if asset == "erc20" {
			// Actual socket response lost after successful handler commit. Capture
			// server result only for the test; client observes an empty connection.
			codes := make(chan int, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
				rr := httptest.NewRecorder()
				f.handler.ServeHTTP(rr, q)
				codes <- rr.Code
				conn, _, e := w.(http.Hijacker).Hijack()
				if e != nil {
					t.Error(e)
					return
				}
				_ = conn.Close()
			}))
			raw, _ := json.Marshal(b)
			resp, e := server.Client().Post(server.URL+base+"/funding/deposits", "application/json", bytes.NewReader(raw))
			if resp != nil {
				resp.Body.Close()
			}
			server.Close()
			if e == nil || <-codes != 201 {
				t.Fatal("lost response fixture did not commit", e)
			}
		} else {
			// Two receipt observations per verification, two verifications. Balance
			// read fails only in the post-commit snapshot, not in deposit evidence.
			rpc.failAfterReceipts = 4
			out := request("POST", base+"/funding/deposits", b, "", 201)
			checkLifecycleWire6572(t, "mutation_deposit_snapshot_pending", out)
			if out["status"] != "credited_chain_snapshot_pending" || out["affordable_claims"] != "0" || out["solvent"] != false {
				t.Fatal(out)
			}
			rpc.failAfterReceipts = 0
		}
		recovered := get("/api/v1/wallet/operations/" + key)
		checkLifecycleWire6572(t, "recovery_deposit_committed", recovered)
		if recovered["status"] != "committed" || recovered["request_sha256"] != ch.RequestSHA256 || recovered["intent_sha256"] != ch.IntentSHA256 || recovered["credited_amount_wei"] != amount.String() {
			t.Fatal(recovered)
		}
		rpc.failBalances = true
		credited := getWith(base+"/funding/deposits/"+hash, url.Values{"asset": {asset}}, 200)
		checkLifecycleWire6572(t, "reconcile_"+asset+"_credited", credited)
		rpc.failBalances = false
		if credited["status"] != "credited" || credited["credited_amount_wei"] != amount.String() {
			t.Fatal(credited)
		}
		request("POST", base+"/funding/deposits", b, "", 401)
	}
	snap := get(base + "/funding")
	checkLifecycleWire6572(t, "funding_disabled_positive", snap)
	if snap["affordable_claims"] != "1" || snap["solvent"] != true || snap["enabled"] != false {
		t.Fatal(snap)
	}
	_, body = issue(enableToken("funded-token"))
	checkLifecycleWire6572(t, "mutation_token_enable_verified", request("POST", tokenPath+"/enable-verified", body, "", 200))
	if token()["distribution_enabled"] != true || campaignLC()["campaign_enabled"] != false {
		t.Fatal("token activation changed campaign")
	}
	activation := intent("campaign_enable_verified", "campaign", campaign, "funded-campaign", map[string]string{"expected_version": campaignLC()["resource_version"].(string), "expected_token_version": token()["resource_version"].(string)})
	_, body = issue(activation)
	checkLifecycleWire6572(t, "mutation_campaign_enable_verified", request("POST", base+"/enable-verified", body, "", 200))
	if campaignLC()["campaign_enabled"] != true {
		t.Fatal("campaign not effective")
	}
	disable := intent("campaign_disable", "campaign", campaign, "disabled-campaign", map[string]string{"expected_version": campaignLC()["resource_version"].(string), "expected_token_version": token()["resource_version"].(string)})
	_, body = issue(disable)
	checkLifecycleWire6572(t, "mutation_campaign_disable", request("POST", base+"/disable", body, "", 200))
	if campaignLC()["campaign_enabled"] != false || token()["distribution_enabled"] != true {
		t.Fatal("wrong cascade")
	}
	disableToken := intent("token_disable", "token", registrationToken6570, "disabled-token", map[string]string{"expected_version": token()["resource_version"].(string)})
	_, body = issue(disableToken)
	checkLifecycleWire6572(t, "mutation_token_disable", request("POST", tokenPath+"/disable", body, "", 200))
	if token()["distribution_enabled"] != false {
		t.Fatal("token not disabled")
	}
	snap = get(base + "/funding")
	if snap["token_credited_wei"] != "1000000000000000000" || snap["gas_credited_wei"] != "300000000" {
		t.Fatal(snap)
	}
}

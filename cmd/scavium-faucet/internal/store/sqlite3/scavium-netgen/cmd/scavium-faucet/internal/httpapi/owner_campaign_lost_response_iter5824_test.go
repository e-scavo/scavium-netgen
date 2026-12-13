package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"math/big"
	"net/http"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// A lost HTTP response after a successful SQLite commit must be recoverable
// through the durable keyed receipt, but only with a NEW signed challenge.
// This also exercises reopening the Store between commit and recovery.
func TestIter5824OwnerLostResponseKeyedRecoverAfterReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-lost-response.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if store != nil {
			_ = store.Close()
		}
	}()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = store.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5824", Symbol: "T", Name: "Recovery", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005824"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var read *faucet.PersistentReadService
	var service *admin.SQLiteReadAdminService
	configure := func() {
		read = faucet.NewPersistentReadServiceWithClock(config.Config{}, store, store, store, func() time.Time { return time.Now().UTC() })
		service = admin.NewSQLiteReadAdminService(store)
	}
	configure()
	signedBody := func(fields map[string]any) string {
		t.Helper()
		challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		copy := make(map[string]any, len(fields)+3)
		for k, v := range fields {
			copy[k] = v
		}
		copy["owner_address"] = owner.Hex()
		copy["wallet_challenge_id"] = challenge.ID
		copy["wallet_signature"] = "0x" + common.Bytes2Hex(sig)
		data, err := json.Marshal(copy)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	count := func(action, want string) {
		t.Helper()
		var n int
		if err := raw.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target='campaign5824' AND action=?`, action).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("%s audit count %d (want 1) at %s", action, n, want)
		}
	}
	campaignFields := map[string]any{
		"id": "campaign5824", "name": "Initial", "token_id": "token5824",
		"scope": "public", "budget_wei": "100", "enabled": true,
		"request_key": "recover5824create",
	}
	firstBody := signedBody(campaignFields)
	first := sendOwner5500(t, read, service, http.MethodPost, "/api/v1/wallet/campaigns", firstBody, nil)
	if first.Code != http.StatusCreated {
		t.Fatalf("first create: %d %s", first.Code, first.Body)
	}
	var created domain.Campaign
	if err := json.Unmarshal(first.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	// The client has not observed first.Body and cannot reuse its proof.
	oldProof := sendOwner5500(t, read, service, http.MethodPost, "/api/v1/wallet/campaigns", firstBody, nil)
	if oldProof.Code != http.StatusUnauthorized {
		t.Fatalf("consumed proof accepted: %d %s", oldProof.Code, oldProof.Body)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = nil
	store, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	configure()
	replayBody := signedBody(campaignFields)
	replay := sendOwner5500(t, read, service, http.MethodPost, "/api/v1/wallet/campaigns", replayBody, nil)
	if replay.Code != http.StatusCreated || replay.Body.String() != first.Body.String() {
		t.Fatalf("create recovery after reopen: %d %s (first %s)", replay.Code, replay.Body, first.Body)
	}
	count("campaign_create", "replay")

	updateFields := map[string]any{
		"id": "campaign5824", "name": "Updated", "token_id": "token5824",
		"scope": "public", "budget_wei": "100", "enabled": true,
		"expected_updated_at": created.UpdatedAt.Format(time.RFC3339Nano),
		"request_key":         "recover5824update",
	}
	updatePath := "/api/v1/wallet/campaigns/campaign5824"
	firstUpdate := sendOwner5500(t, read, service, http.MethodPut, updatePath, signedBody(updateFields), nil)
	if firstUpdate.Code != http.StatusOK {
		t.Fatalf("first update: %d %s", firstUpdate.Code, firstUpdate.Body)
	}
	replayUpdate := sendOwner5500(t, read, service, http.MethodPut, updatePath, signedBody(updateFields), nil)
	if replayUpdate.Code != http.StatusOK || replayUpdate.Body.String() != firstUpdate.Body.String() {
		t.Fatalf("update recovery: %d %s (first %s)", replayUpdate.Code, replayUpdate.Body, firstUpdate.Body)
	}
	count("campaign_update", "replay")

	// The same key with changed payload must NOT be interpreted as a retry;
	// the rejected operation must not consume the new proof, either.
	modified := make(map[string]any, len(updateFields))
	for k, v := range updateFields {
		modified[k] = v
	}
	modified["name"] = "Tampered"
	badProof := signedBody(modified)
	bad := sendOwner5500(t, read, service, http.MethodPut, updatePath, badProof, nil)
	if bad.Code != http.StatusConflict {
		t.Fatalf("key collision: %d %s", bad.Code, bad.Body)
	}
	var invalid map[string]any
	if err := json.Unmarshal([]byte(badProof), &invalid); err != nil {
		t.Fatal(err)
	}
	invalid["name"] = "Updated"
	repaired, err := json.Marshal(invalid)
	if err != nil {
		t.Fatal(err)
	}
	repairedResponse := sendOwner5500(t, read, service, http.MethodPut, updatePath, string(repaired), nil)
	if repairedResponse.Code != http.StatusOK || repairedResponse.Body.String() != firstUpdate.Body.String() {
		t.Fatalf("key collision burned proof: %d %s", repairedResponse.Code, repairedResponse.Body)
	}
	count("campaign_update", "collision")

	disabledFields := map[string]any{"id": "campaign5824", "request_key": "recover5824disable"}
	disablePath := "/api/v1/wallet/campaigns/campaign5824/disable"
	firstDisable := sendOwner5500(t, read, service, http.MethodPost, disablePath, signedBody(disabledFields), nil)
	if firstDisable.Code != http.StatusOK {
		t.Fatalf("first disable: %d %s", firstDisable.Code, firstDisable.Body)
	}
	replayDisable := sendOwner5500(t, read, service, http.MethodPost, disablePath, signedBody(disabledFields), nil)
	if replayDisable.Code != http.StatusOK || replayDisable.Body.String() != firstDisable.Body.String() {
		t.Fatalf("disable recovery: %d %s (first %s)", replayDisable.Code, replayDisable.Body, firstDisable.Body)
	}
	count("campaign_disable", "replay")
	var records int
	if err := raw.QueryRowContext(ctx, `SELECT count(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key LIKE 'recover5824%'`, owner.Hex()).Scan(&records); err != nil {
		t.Fatal(err)
	}
	if records != 3 {
		t.Fatalf("durable results=%d, want 3", records)
	}
	campaign, err := store.GetCampaign(ctx, "campaign5824")
	if err != nil || campaign.Enabled || campaign.Name != "Updated" {
		t.Fatalf("final campaign: %+v %v", campaign, err)
	}

	// Iter5825: old receipts cannot promise success once a later mutation
	// supersedes their committed snapshot. These are deterministic conflicts,
	// not retryable SQLite/HTTP infrastructure outages.
	assertProofUnspent := func(body string) {
		t.Helper()
		var request struct {
			ChallengeID string `json:"wallet_challenge_id"`
		}
		if err := json.Unmarshal([]byte(body), &request); err != nil {
			t.Fatal(err)
		}
		if _, err := store.GetWalletChallenge(ctx, request.ChallengeID, owner, time.Now()); err != nil {
			t.Fatalf("failed idempotent retry consumed a usable proof: %v", err)
		}
	}
	staleCreateBody := signedBody(campaignFields)
	staleCreate := sendOwner5500(t, read, service, http.MethodPost, "/api/v1/wallet/campaigns", staleCreateBody, nil)
	if staleCreate.Code != http.StatusConflict {
		t.Fatalf("stale create recovery: %d %s", staleCreate.Code, staleCreate.Body)
	}
	assertProofUnspent(staleCreateBody)
	staleUpdateBody := signedBody(updateFields)
	staleUpdate := sendOwner5500(t, read, service, http.MethodPut, updatePath, staleUpdateBody, nil)
	if staleUpdate.Code != http.StatusConflict {
		t.Fatalf("stale update recovery: %d %s", staleUpdate.Code, staleUpdate.Body)
	}
	assertProofUnspent(staleUpdateBody)
	campaign.Enabled = true
	if _, err := store.UpdateOwnerCampaignWithAudit(ctx, owner, campaign, owner.Hex()); err != nil {
		t.Fatalf("reenable after original disable: %v", err)
	}
	staleDisableBody := signedBody(disabledFields)
	staleDisable := sendOwner5500(t, read, service, http.MethodPost, disablePath, staleDisableBody, nil)
	if staleDisable.Code != http.StatusConflict {
		t.Fatalf("stale disable recovery: %d %s", staleDisable.Code, staleDisable.Body)
	}
	assertProofUnspent(staleDisableBody)

	// Iter5831: revoking the backing token after a committed keyed mutation
	// invalidates its receipt. A verified owner must receive the definitive
	// 409 from the durable SQLite ledger, not a preflight 400. Neither rejected
	// replay may burn a freshly signed challenge.
	if err := store.DisableOwnerCampaignWithAudit(ctx, owner, "campaign5824", owner.Hex()); err != nil {
		t.Fatalf("disable campaign before token: %v", err)
	}
	if err := store.DisableTokenWithAudit(ctx, "token5824", "operator"); err != nil {
		t.Fatalf("disable ordinary wallet token: %v", err)
	}
	for _, tc := range []struct {
		name, method, path string
		fields             map[string]any
	}{
		{"create", http.MethodPost, "/api/v1/wallet/campaigns", campaignFields},
		{"update", http.MethodPut, updatePath, updateFields},
	} {
		t.Run("revoked_token_"+tc.name, func(t *testing.T) {
			body := signedBody(tc.fields)
			result := sendOwner5500(t, read, service, tc.method, tc.path, body, nil)
			if result.Code != http.StatusConflict {
				t.Fatalf("obsolete keyed receipt after token disable: %d %s", result.Code, result.Body)
			}
			assertProofUnspent(body)
		})
	}
}

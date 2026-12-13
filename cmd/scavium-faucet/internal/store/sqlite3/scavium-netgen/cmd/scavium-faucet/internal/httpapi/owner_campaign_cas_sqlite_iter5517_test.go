package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestOwnerCampaign5517SignedCASPreflightSQLiteRecoveryAndDisable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-cas-5517.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	inspection, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer inspection.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5517", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005517"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	initial, err := svc.CreateOwnerCampaign(ctx, owner, admin.CampaignRequest{
		ID: "campaign5517", Name: "before", TokenID: "token5517", Scope: "public", BudgetWei: "100", Enabled: true}, owner.Hex())
	if err != nil {
		t.Fatal(err)
	}
	signedFields := func() map[string]any {
		t.Helper()
		challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5517", "name": "after", "token_id": "token5517", "scope": "public", "budget_wei": "100", "enabled": true}
	}
	send := func(method, path string, fields map[string]any, want int) {
		t.Helper()
		raw, _ := json.Marshal(fields)
		req := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaignDispatch(read, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, rec.Code, want, rec.Body)
		}
	}
	update := signedFields()
	update["request_key"] = "update5517"
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign5517", update, http.StatusBadRequest)
	persisted, err := db.GetCampaign(ctx, "campaign5517")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "before" {
		t.Fatalf("failed CAS preflight wrote: %+v", persisted)
	}
	update["expected_updated_at"] = initial.UpdatedAt.UTC().Format(time.RFC3339Nano)
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign5517", update, http.StatusOK)
	send(http.MethodPut, "/api/v1/wallet/campaigns/campaign5517", update, http.StatusUnauthorized)
	persisted, err = db.GetCampaign(ctx, "campaign5517")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "after" {
		t.Fatalf("valid CAS update failed: %+v", persisted)
	}
	disable := signedFields()
	disable["request_key"] = "disable5517"
	disable["expected_updated_at"] = persisted.UpdatedAt.UTC().Format(time.RFC3339Nano)
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign5517/disable", disable, http.StatusBadRequest)
	persisted, err = db.GetCampaign(ctx, "campaign5517")
	if err != nil {
		t.Fatal(err)
	}
	if !persisted.Enabled {
		t.Fatal("unsupported CAS disabled campaign")
	}
	delete(disable, "expected_updated_at")
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign5517/disable", disable, http.StatusOK)
	send(http.MethodPost, "/api/v1/wallet/campaigns/campaign5517/disable", disable, http.StatusUnauthorized)
	persisted, err = db.GetCampaign(ctx, "campaign5517")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Enabled {
		t.Fatal("legitimate disable did not persist")
	}
	for _, action := range []string{"campaign_create", "campaign_update", "campaign_disable"} {
		var count int
		if err := inspection.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?", "campaign5517", action).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("action=%s audits=%d want 1", action, count)
		}
	}
}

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
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// A valid owner proof must not be burned when a database audit constraint
// rolls back the administrative mutation. This is the end-to-end red test
// for the durable transaction boundary, not a read-only preflight check.
func TestIter5801OwnerCampaignAuditFailureRollsBackWalletProof(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-atomic-5801.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5801", Symbol: "T", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005801"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	challenge, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5801", "name": "Atomic", "token_id": "token5801", "scope": "public", "budget_wei": "10", "enabled": true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = raw.ExecContext(ctx, `CREATE TRIGGER fail_owner_campaign_audit5801 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='campaign_create' BEGIN SELECT RAISE(FAIL, 'injected audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	bad := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", string(payload), nil)
	if bad.Code != http.StatusServiceUnavailable {
		t.Fatalf("audit failure status=%d body=%s", bad.Code, bad.Body.String())
	}
	if _, err = db.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err != nil {
		t.Fatalf("audit failure burned signed proof: %v", err)
	}
	if _, err = raw.ExecContext(ctx, `DROP TRIGGER fail_owner_campaign_audit5801`); err != nil {
		t.Fatal(err)
	}
	good := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", string(payload), nil)
	if good.Code != http.StatusCreated {
		t.Fatalf("retry after recovering writer status=%d body=%s", good.Code, good.Body.String())
	}
	if _, err = db.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err == nil {
		t.Fatal("successful mutation left proof reusable")
	}
	reused := sendOwner5500(t, read, svc, http.MethodPost, "/api/v1/wallet/campaigns", string(payload), nil)
	if reused.Code != http.StatusUnauthorized {
		t.Fatalf("reused proof status=%d body=%s", reused.Code, reused.Body.String())
	}
}

func TestIter5803OwnerUpdateAndDisableAuditRollbackProof(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-atomic-5803.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5803", Symbol: "T", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005803"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "campaign5803", Name: "Original", TokenID: "token5803", Scope: domain.CampaignScope("public"), BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex())
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	sign := func() (string, string) {
		t.Helper()
		ch, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return ch.ID, "0x" + common.Bytes2Hex(sig)
	}
	makeBody := func(ch, sig, name string) string {
		t.Helper()
		data, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": ch, "wallet_signature": sig, "id": "campaign5803", "name": name, "token_id": "token5803", "scope": "public", "budget_wei": "10", "enabled": true})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, tc := range []struct {
		name, action, method, path, newName string
		success                             int
	}{
		{"update", "campaign_update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5803", "Updated", http.StatusOK},
		{"disable", "campaign_disable", http.MethodPost, "/api/v1/wallet/campaigns/campaign5803/disable", "Updated", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ch, sig := sign()
			body := makeBody(ch, sig, tc.newName)
			trigger := "fail_owner_5803"
			if _, err := raw.ExecContext(ctx, `CREATE TRIGGER `+trigger+` BEFORE INSERT ON admin_audit_logs WHEN NEW.action='`+tc.action+`' BEGIN SELECT RAISE(FAIL,'injected owner failure'); END`); err != nil {
				t.Fatal(err)
			}
			failed := sendOwner5500(t, read, svc, tc.method, tc.path, body, nil)
			if failed.Code != http.StatusServiceUnavailable {
				t.Fatalf("audit failure status=%d body=%s", failed.Code, failed.Body.String())
			}
			if _, err := db.GetWalletChallenge(ctx, ch, owner, time.Now()); err != nil {
				t.Fatalf("failed mutation burned proof: %v", err)
			}
			state, err := db.GetCampaign(ctx, "campaign5803")
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "update" && state.Name != "Original" {
				t.Fatal("update committed despite audit rollback")
			}
			if tc.name == "disable" && !state.Enabled {
				t.Fatal("disable committed despite audit rollback")
			}
			if _, err = raw.ExecContext(ctx, `DROP TRIGGER `+trigger); err != nil {
				t.Fatal(err)
			}
			good := sendOwner5500(t, read, svc, tc.method, tc.path, body, nil)
			if good.Code != tc.success {
				t.Fatalf("retry after removing trigger status=%d body=%s", good.Code, good.Body.String())
			}
			if _, err := db.GetWalletChallenge(ctx, ch, owner, time.Now()); err == nil {
				t.Fatal("successful mutation left challenge reusable")
			}
			again := sendOwner5500(t, read, svc, tc.method, tc.path, body, nil)
			if again.Code != http.StatusUnauthorized {
				t.Fatalf("replay accepted status=%d body=%s", again.Code, again.Body.String())
			}
		})
	}
}

func TestIter5804TransactionalSourceIdentityRequiresSameStore(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "two-sources-5804.db")
	first, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, first, first, first, func() time.Time { return time.Now().UTC() })
	if _, ok := ownerCampaignAtomicWriterFor5801(read, admin.NewSQLiteReadAdminService(second)); ok {
		t.Fatal("separate adapters incorrectly claimed shared atomic transaction")
	}
	if _, ok := ownerCampaignAtomicWriterFor5801(read, admin.NewSQLiteReadAdminService(first)); !ok {
		t.Fatal("same-store adapters should use atomic transaction")
	}
	_ = ctx
}

func TestIter5807ConcurrentSignedOwnerClaimsAcrossSQLiteStores(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-race-5807.db")
	first, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = first.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5807", Symbol: "T", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005807"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read1 := faucet.NewPersistentReadServiceWithClock(config.Config{}, first, first, first, func() time.Time { return time.Now().UTC() })
	read2 := faucet.NewPersistentReadServiceWithClock(config.Config{}, second, second, second, func() time.Time { return time.Now().UTC() })
	ch, err := read1.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	prepare := func(id string) string {
		b, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig), "id": id, "name": "Atomic", "token_id": "token5807", "scope": "public", "budget_wei": "10", "enabled": true})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type result struct {
		code int
		body string
	}
	results := make(chan result, 2)
	gate := make(chan struct{})
	invoke := func(read faucet.ReadService, svc admin.AdminService, id string) {
		<-gate
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(prepare(id)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaigns(read, svc, "", nil)(rec, req)
		results <- result{rec.Code, rec.Body.String()}
	}
	go invoke(read1, admin.NewSQLiteReadAdminService(first), "c5807-a")
	go invoke(read2, admin.NewSQLiteReadAdminService(second), "c5807-b")
	close(gate)
	a, b := <-results, <-results
	successes := 0
	for _, r := range []result{a, b} {
		if r.code == http.StatusCreated {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("one proof produced %d successful campaigns: first=%+v second=%+v", successes, a, b)
	}
	rows, err := first.ListCampaignsByOwner(ctx, owner, 10, 0)
	if err != nil || len(rows) != 1 {
		t.Fatalf("persisted campaigns=%d err=%v", len(rows), err)
	}
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var audits int
	if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target IN ('c5807-a','c5807-b')").Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("one signed proof produced %d successful campaign audits", audits)
	}
}

// Different Store pointers must never be treated as one transactional unit,
// including when they happen to point to the same SQLite database file.
func TestIter5809OwnerSQLiteStoreMismatchFailsClosedWithoutBurningProof(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "owner-mismatch-5809.db")
	first, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = first.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5809", Symbol: "T", Name: "Owner", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005809"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	read := faucet.NewPersistentReadServiceWithClock(config.Config{}, first, first, first, func() time.Time { return time.Now().UTC() })
	ch, err := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5809", "name": "Atomic", "token_id": "token5809", "scope": "public", "budget_wei": "10", "enabled": true})
	if err != nil {
		t.Fatal(err)
	}
	failed := sendOwner5500(t, read, admin.NewSQLiteReadAdminService(second), http.MethodPost, "/api/v1/wallet/campaigns", string(body), nil)
	if failed.Code != http.StatusServiceUnavailable {
		t.Fatalf("miswired writer did not fail closed status=%d body=%s", failed.Code, failed.Body.String())
	}
	if _, err := first.GetWalletChallenge(ctx, ch.ID, owner, time.Now()); err != nil {
		t.Fatalf("miswired writer burned proof: %v", err)
	}
	if _, err := first.GetCampaign(ctx, "campaign5809"); err == nil {
		t.Fatal("miswired writer committed campaign")
	}
	corrected := sendOwner5500(t, read, admin.NewSQLiteReadAdminService(first), http.MethodPost, "/api/v1/wallet/campaigns", string(body), nil)
	if corrected.Code != http.StatusCreated {
		t.Fatalf("correctly wired writer failed status=%d body=%s", corrected.Code, corrected.Body.String())
	}
}

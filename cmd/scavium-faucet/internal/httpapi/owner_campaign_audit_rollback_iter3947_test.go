package httpapi

import (
	"context"
	"database/sql"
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

// A valid one-use cryptographic proof cannot commit a campaign mutation when
// its audit insert fails. The transaction must roll back both state and audit.
func TestOwnerCampaign3947SignedHTTPAuditFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "audit-rollback.db")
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
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token3947", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000000047"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	svc := admin.NewSQLiteReadAdminService(db)
	send := func(method, path, fields string) *httptest.ResponseRecorder {
		t.Helper()
		challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
		if err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		body := `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge.ID + `","wallet_signature":"0x` + common.Bytes2Hex(sig) + `",` + fields + `}`
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		if path == "/api/v1/wallet/campaigns" {
			handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
		} else {
			handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		}
		return rec
	}
	create := `"id":"campaign3947","name":"before","token_id":"token3947","scope":"public","budget_wei":"100"`
	update := `"id":"campaign3947","name":"after","token_id":"token3947","scope":"public","budget_wei":"200","enabled":true`
	for _, tc := range []struct{ action, method, path, fields string }{
		{"campaign_create", http.MethodPost, "/api/v1/wallet/campaigns", create},
		{"campaign_update", http.MethodPut, "/api/v1/wallet/campaigns/campaign3947", update},
		{"campaign_disable", http.MethodPost, "/api/v1/wallet/campaigns/campaign3947/disable", `"id":"campaign3947"`},
	} {
		t.Run(tc.action, func(t *testing.T) {
			trigger := "CREATE TRIGGER reject_3947 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='" + tc.action + "' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END"
			if _, err := raw.ExecContext(ctx, trigger); err != nil {
				t.Fatal(err)
			}
			before, priorErr := db.GetCampaign(ctx, "campaign3947")
			rec := send(tc.method, tc.path, tc.fields)
			if rec.Code < 400 {
				t.Fatalf("audit failure accepted: %d %s", rec.Code, rec.Body.String())
			}
			after, afterErr := db.GetCampaign(ctx, "campaign3947")
			if (priorErr == nil) != (afterErr == nil) {
				t.Fatalf("campaign existence changed: before %v after %v", priorErr, afterErr)
			}
			if priorErr == nil && (before.Name != after.Name || before.Enabled != after.Enabled || before.BudgetWei.Cmp(after.BudgetWei) != 0) {
				t.Fatalf("state changed after rollback: before %+v after %+v", before, after)
			}
			var failedAuditCount int
			if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", tc.action, "campaign3947").Scan(&failedAuditCount); err != nil {
				t.Fatal(err)
			}
			if failedAuditCount != 0 {
				t.Fatalf("failed mutation persisted %d audit records", failedAuditCount)
			}
			if _, err := raw.ExecContext(ctx, "DROP TRIGGER reject_3947"); err != nil {
				t.Fatal(err)
			}
			rec = send(tc.method, tc.path, tc.fields)
			if rec.Code >= 400 {
				t.Fatalf("retry after audit recovery failed: %d %s", rec.Code, rec.Body.String())
			}
			var committedAuditCount int
			if err := raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", tc.action, "campaign3947").Scan(&committedAuditCount); err != nil {
				t.Fatal(err)
			}
			if committedAuditCount != 1 {
				t.Fatalf("successful retry persisted %d audit records, want 1", committedAuditCount)
			}
		})
	}
}

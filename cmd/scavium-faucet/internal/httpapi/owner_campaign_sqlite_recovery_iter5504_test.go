package httpapi

import (
	"context"
	"database/sql"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// 5504: the HTTP 503 contract must hold with an actual SQLite transaction,
// never exposing internal SQL. A consumed wallet challenge is one-use even if
// the later campaign mutation failed; a fresh signed challenge can retry.
func TestOwnerCampaign5504SignedSQLiteAuditFailureRecoverWithNewProof(t *testing.T) {
	// 5506: exercise both unkeyed and keyed creation. A trigger failure
	// must not strand the request-key reservation in the rollback path.
	for _, tc := range []struct {
		name  string
		keyed bool
	}{{"unkeyed", false}, {"keyed", true}} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "owner5504.db")
			db, err := sqlite.Open(path)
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
			_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
				ID: "token5504", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20,
				Address:  common.HexToAddress("0x0000000000000000000000000000000000005504"),
				Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1000),
				Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
			if err != nil {
				t.Fatal(err)
			}
			proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
			svc := admin.NewSQLiteReadAdminService(db)
			sign := func() string {
				t.Helper()
				challenge, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
				if err != nil {
					t.Fatal(err)
				}
				signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
				if err != nil {
					t.Fatal(err)
				}
				keyedField := ""
				if tc.keyed {
					keyedField = `,"request_key":"key5506-` + challenge.ID + `"`
				}
				return `{"owner_address":"` + owner.Hex() + `","wallet_challenge_id":"` + challenge.ID + `","wallet_signature":"0x` + common.Bytes2Hex(signature) + `","id":"campaign5504","name":"signed","token_id":"token5504","scope":"public","budget_wei":"100"` + keyedField + `}`
			}
			send := func(body string) *httptest.ResponseRecorder {
				t.Helper()
				req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
				return rec
			}
			if _, err = raw.ExecContext(ctx, `CREATE TRIGGER reject_5504 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='campaign_create' BEGIN SELECT RAISE(ABORT, 'sqlite private owner data'); END`); err != nil {
				t.Fatal(err)
			}
			signed := sign()
			failed := send(signed)
			if failed.Code != http.StatusServiceUnavailable || strings.Contains(failed.Body.String(), "sqlite") || strings.Contains(failed.Body.String(), "private") {
				t.Fatalf("failure status=%d body=%s", failed.Code, failed.Body.String())
			}
			if _, err = db.GetCampaign(ctx, "campaign5504"); err == nil {
				t.Fatal("audit failure committed a campaign")
			}
			if _, err = raw.ExecContext(ctx, "DROP TRIGGER reject_5504"); err != nil {
				t.Fatal(err)
			}
			// The proof was consumed before the campaign transaction. A replay must not
			// be silently accepted; the owner can request a new proof and retry.
			replay := send(signed)
			if replay.Code != http.StatusUnauthorized {
				t.Fatalf("replay status=%d body=%s", replay.Code, replay.Body.String())
			}
			successBody := sign()
			success := send(successBody)
			if success.Code != http.StatusCreated {
				t.Fatalf("retry status=%d body=%s", success.Code, success.Body.String())
			}
			if _, err = db.GetCampaign(ctx, "campaign5504"); err != nil {
				t.Fatalf("missing retried campaign: %v", err)
			}
			repeat := send(successBody)
			if repeat.Code != http.StatusUnauthorized {
				t.Fatalf("successful replay status=%d body=%s", repeat.Code, repeat.Body.String())
			}
			var count int
			if err = raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target='campaign5504'").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("campaign audit count=%d, want 1", count)
			}
			// 5505: a genuine duplicate ID must remain a functional HTTP 400,
			// unlike the SQLITE_CONSTRAINT_TRIGGER audit outage above. Neither
			// a duplicate nor its discarded proof may create a second audit entry.
			duplicate := send(sign())
			if duplicate.Code != http.StatusBadRequest {
				t.Fatalf("duplicate campaign status=%d body=%s", duplicate.Code, duplicate.Body.String())
			}
			if err = raw.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target='campaign5504'").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("duplicate added audit: count=%d", count)
			}
			// A second independent campaign still succeeds after both failures.
			fresh := strings.Replace(sign(), "campaign5504", "campaign5505", 1)
			created := send(fresh)
			if created.Code != http.StatusCreated {
				t.Fatalf("new campaign status=%d body=%s", created.Code, created.Body.String())
			}
		})
	}
}

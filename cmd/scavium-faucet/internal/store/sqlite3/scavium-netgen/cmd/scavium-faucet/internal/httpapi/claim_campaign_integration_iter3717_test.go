package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// Iter3717-3718: exercise campaign invitation and budget contracts across HTTP, service and SQLite.
func TestClaim3717HTTPPersistentSQLiteInvitationAndCampaignBudget(t *testing.T) {
	ctx := context.Background()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "campaign-http.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now().UTC()
	_, err = store.CreateCampaign(ctx, domain.Campaign{ID: "http-invite-3717", Name: "HTTP invite", TokenID: "native", Scope: domain.CampaignScopeInvite, BudgetWei: big.NewInt(4), Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateInvitationCode(ctx, domain.InvitationCode{Code: "HTTP3717", CampaignID: "http-invite-3717", MaxUses: 1, Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
	svc.SetCampaignStore(store)
	handler := NewHandler(Dependencies{ReadService: svc})
	send := func(address, key, invitation string) (int, faucet.ClaimResponse, string) {
		t.Helper()
		payload := `{"address":"` + address + `","token_id":"native","campaign_id":"http-invite-3717","invitation_code":"` + invitation + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(idempotencyKeyHeader, key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var response faucet.ClaimResponse
		if rec.Code == http.StatusAccepted {
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, response, rec.Body.String()
	}
	addr := "0x52908400098527886E0F7030069857D2E4169EE7"
	status, first, body := send(addr, "http-invite-key-3717", "HTTP3717")
	if status != http.StatusAccepted {
		t.Fatalf("initial=%d body=%s", status, body)
	}
	status, retry, body := send(addr, "http-invite-key-3717", "HTTP3717")
	if status != http.StatusAccepted || retry.ID != first.ID {
		t.Fatalf("retry=%d first=%s retry=%s body=%s", status, first.ID, retry.ID, body)
	}
	invite, err := store.GetInvitationCode(ctx, "HTTP3717")
	if err != nil || invite.Uses != 1 {
		t.Fatalf("invite=%+v err=%v", invite, err)
	}
	status, _, body = send("0x8617E340B3D01FA5F11F306F4090FD50E238070D", "http-invite-key-3718", "HTTP3717")
	if status == http.StatusAccepted {
		t.Fatalf("second use accepted: %s", body)
	}
	status, _, body = send(addr, "http-invite-key-3717", " HTTP3717")
	if status != http.StatusBadRequest {
		t.Fatalf("noncanonical replay=%d body=%s", status, body)
	}
	invite, err = store.GetInvitationCode(ctx, "HTTP3717")
	if err != nil || invite.Uses != 1 {
		t.Fatalf("final invite=%+v err=%v", invite, err)
	}
}

// Iter3718: campaign budget is enforced end-to-end even when the global token budget has room.
func TestClaim3718HTTPPersistentSQLitePublicCampaignBudget(t *testing.T) {
	ctx := context.Background()
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "public-campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	now := time.Now().UTC()
	_, err = store.CreateCampaign(ctx, domain.Campaign{ID: "http-public-3718", Name: "Public budget", TokenID: "native", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(4), Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, store, store, store, func() time.Time { return time.Now().UTC() })
	svc.SetCampaignStore(store)
	handler := NewHandler(Dependencies{ReadService: svc})
	send := func(addr, key string) (int, string) {
		t.Helper()
		body := `{"address":"` + addr + `","token_id":"native","campaign_id":"http-public-3718"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(idempotencyKeyHeader, key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	status, body := send("0x52908400098527886E0F7030069857D2E4169EE7", "public-3718-a")
	if status != http.StatusAccepted {
		t.Fatalf("first=%d %s", status, body)
	}
	status, body = send("0x8617E340B3D01FA5F11F306F4090FD50E238070D", "public-3718-b")
	if status == http.StatusAccepted {
		t.Fatalf("campaign budget bypass: %s", body)
	}
}

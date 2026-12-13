package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strconv"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInvitation4215HTTPDurableReplayAndConflict(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "invitations.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.CreateCampaignWithAudit(context.Background(), domain.Campaign{ID: "campaign4215", Name: "Invitations", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	h := handleAdminInvitations(admin.NewSQLiteReadAdminService(s), nil, "")
	call := func(maxUses int, key string) *httptest.ResponseRecorder {
		t.Helper()
		body := `{"code":"invite4215","campaign_id":"campaign4215","max_uses":` + strconv.Itoa(maxUses) + `,"enabled":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/invitations", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.21:4321"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	first := call(2, "key4215")
	if first.Code != http.StatusCreated {
		t.Fatalf("first %d %s", first.Code, first.Body.String())
	}
	replay := call(2, "key4215")
	if replay.Code != http.StatusCreated || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay %d %s", replay.Code, replay.Body.String())
	}
	conflict := call(3, "key4215")
	if conflict.Code != http.StatusConflict {
		t.Fatalf("conflict %d %s", conflict.Code, conflict.Body.String())
	}
	if err = s.ConsumeInvitationCode(context.Background(), "invite4215"); err != nil {
		t.Fatal(err)
	}
	stale := call(2, "key4215")
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale %d %s", stale.Code, stale.Body.String())
	}
}

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4885: exercise the durable keyed lifecycle through the actual HTTP,
// admin and SQLite layers, including retry after process-like reopen.
func TestCampaign4885HTTPKeyedLifecycleDurableRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "campaign4885.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(s)
	collection := handleAdminCampaigns(svc, nil, "")
	item := handleAdminCampaignDispatch(svc, nil, "", "/api/v1/admin/campaigns/")
	send := func(h http.HandlerFunc, method, url, body, key string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if key != "" {
			r.Header.Set(idempotencyKeyHeader, key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s key=%q: status=%d body=%s want=%d", method, url, key, w.Code, w.Body.String(), want)
		}
	}
	send(collection, "POST", "/api/v1/admin/campaigns", `{"id":"keyed4885","name":"Original","scope":"public","enabled":true}`, "", 201)
	update := `{"id":"keyed4885","name":"Changed","scope":"public","enabled":true}`
	url := "/api/v1/admin/campaigns/keyed4885"
	send(item, "PUT", url, update, "campaign4885-update", 200)
	send(item, "PUT", url, update, "campaign4885-update", 200)
	send(item, "PUT", url, `{"id":"keyed4885","name":"Different","scope":"public","enabled":true}`, "campaign4885-update", 409)
	disableURL := url + "/disable"
	send(item, "POST", disableURL, "", "campaign4885-disable", 200)
	send(item, "POST", disableURL, "", "campaign4885-disable", 200)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	item = handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(s), nil, "", "/api/v1/admin/campaigns/")
	send(item, "POST", disableURL, "", "campaign4885-disable", 200)
	persisted, err := s.GetCampaign(context.Background(), "keyed4885")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "Changed" || persisted.Enabled {
		t.Fatalf("unexpected persisted campaign: %+v", persisted)
	}
	audits, err := s.ListAdminAudit(context.Background(), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 {
		t.Fatalf("expected exactly 3 durable audit mutations, got %d: %+v", len(audits), audits)
	}
}

// Iter4886: a previously committed keyed update cannot silently overwrite a
// later successful mutation, even when the stale receipt is replayed after reopen.
func TestCampaign4886HTTPKeyedUpdateSupersededAfterReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "campaign4886.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(db)
	collection := handleAdminCampaigns(svc, nil, "")
	item := handleAdminCampaignDispatch(svc, nil, "", "/api/v1/admin/campaigns/")
	send := func(h http.HandlerFunc, method, url, body, key string, want int, code string) {
		t.Helper()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if key != "" {
			r.Header.Set(idempotencyKeyHeader, key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || (code != "" && !strings.Contains(w.Body.String(), code)) {
			t.Fatalf("status=%d body=%s want=%d %s", w.Code, w.Body.String(), want, code)
		}
	}
	url := "/api/v1/admin/campaigns/keyed4886"
	send(collection, "POST", "/api/v1/admin/campaigns", `{"id":"keyed4886","name":"Original","scope":"public","enabled":true}`, "", 201, "")
	first := `{"id":"keyed4886","name":"First","scope":"public","enabled":true}`
	second := `{"id":"keyed4886","name":"Second","scope":"public","enabled":true}`
	send(item, "PUT", url, first, "campaign4886-first", 200, "")
	send(item, "PUT", url, second, "campaign4886-second", 200, "")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	item = handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
	send(item, "PUT", url, first, "campaign4886-first", 409, "campaign_update_superseded")
	send(item, "PUT", url, second, "campaign4886-second", 200, "")
	got, err := db.GetCampaign(context.Background(), "keyed4886")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Second" {
		t.Fatalf("stale replay changed state: %+v", got)
	}
	audits, err := db.ListAdminAudit(context.Background(), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 {
		t.Fatalf("stale replay wrote audit: count=%d", len(audits))
	}
}

// Iter4887: authorization is enforced at the real router boundary, before
// keyed mutations can create a campaign, receipt, or durable audit event.
func TestCampaign4887RoleDeniedMutationsHaveNoSQLiteEffects(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "roles4887.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(db)
	deps.AdminRoleTokens = map[admin.Role]string{admin.RoleOperator: "operator-4887", admin.RoleViewer: "viewer-4887"}
	h := NewHandler(deps)
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/api/v1/admin/campaigns", `{"id":"denied4887","name":"Denied","scope":"public","enabled":true}`},
		{"PUT", "/api/v1/admin/campaigns/denied4887", `{"id":"denied4887","name":"Denied","scope":"public","enabled":true}`},
		{"POST", "/api/v1/admin/campaigns/denied4887/disable", ""},
		{"POST", "/api/v1/admin/campaigns/denied4887/enable-verified", ""},
	} {
		for _, token := range []string{"operator-4887", "viewer-4887"} {
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("Authorization", "Bearer "+token)
			r.Header.Set(idempotencyKeyHeader, "denied-4887-key")
			if tc.body != "" {
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 403 {
				t.Fatalf("%s %s %s: %d %s", token, tc.method, tc.path, w.Code, w.Body.String())
			}
		}
	}
	campaigns, err := db.ListCampaigns(context.Background(), 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(campaigns) != 0 {
		t.Fatalf("unauthorized writes: %+v", campaigns)
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 {
		t.Fatalf("unauthorized audits: %+v", audits)
	}
}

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
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4881-4883: all three administrative campaign mutations must preserve
// the durable-audit failure boundary; missing rows are not internal failures.
type campaignFault4881 struct {
	admin.AdminService
	err error
}

func (f campaignFault4881) CreateCampaign(context.Context, admin.CampaignRequest, string) (domain.Campaign, error) {
	return domain.Campaign{}, f.err
}
func (f campaignFault4881) UpdateCampaign(context.Context, string, admin.CampaignRequest, string) (domain.Campaign, error) {
	return domain.Campaign{}, f.err
}
func (f campaignFault4881) DisableCampaign(context.Context, string, string) error { return f.err }

func TestCampaign4881HTTPMutationErrorParity(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		err                error
		status             int
		code               string
	}{
		{"POST", "/api/v1/admin/campaigns", `{"id":"test","name":"Test","scope":"public"}`, admin.ErrAtomicAuditRequired, 503, "campaign_create_audit_unavailable"},
		{"PUT", "/api/v1/admin/campaigns/test", `{"id":"test","name":"Test","scope":"public"}`, admin.ErrAtomicAuditRequired, 503, "campaign_update_audit_unavailable"},
		{"POST", "/api/v1/admin/campaigns/test/disable", "", admin.ErrAtomicAuditRequired, 503, "campaign_disable_audit_unavailable"},
		{"PUT", "/api/v1/admin/campaigns/test", `{"id":"test","name":"Test","scope":"public"}`, domain.ErrNotFound, 404, "campaign_not_found"},
		{"POST", "/api/v1/admin/campaigns/test/disable", "", domain.ErrNotFound, 404, "campaign_not_found"},
	} {
		t.Run(tc.method+tc.path+tc.code, func(t *testing.T) {
			svc := campaignFault4881{err: tc.err}
			var h http.HandlerFunc
			if tc.path == "/api/v1/admin/campaigns" {
				h = handleAdminCampaigns(svc, nil, "")
			} else {
				h = handleAdminCampaignDispatch(svc, nil, "", "/api/v1/admin/campaigns/")
			}
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.body != "" {
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) {
				t.Fatalf("status=%d body=%s want=%d %s", w.Code, w.Body.String(), tc.status, tc.code)
			}
		})
	}
}

// The same HTTP handler must cross the actual admin and SQLite layers for
// missing resources, without turning a failed mutation into a new row.
func TestCampaign4882HTTPMissingSQLiteNoSideEffects(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "campaign4882.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := admin.NewSQLiteReadAdminService(s)
	h := handleAdminCampaignDispatch(svc, nil, "", "/api/v1/admin/campaigns/")
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/api/v1/admin/campaigns/absent4882", `{"id":"absent4882","name":"Missing","scope":"public","enabled":false}`},
		{"POST", "/api/v1/admin/campaigns/absent4882/disable", ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 404 || !strings.Contains(w.Body.String(), "campaign_not_found") {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
	rows, err := s.ListCampaigns(context.Background(), 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("missing mutations created rows: %+v", rows)
	}
}

// Iter4883: the complete unkeyed HTTP -> admin -> SQLite lifecycle commits
// a durable audit record for each successful mutation and survives reopen.
func TestCampaign4883HTTPLifecycleSQLiteAudit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lifecycle4883.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.NewSQLiteReadAdminService(s)
	collection := handleAdminCampaigns(svc, nil, "")
	item := handleAdminCampaignDispatch(svc, nil, "", "/api/v1/admin/campaigns/")
	send := func(h http.HandlerFunc, method, url, body string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s (want %d)", method, url, w.Code, w.Body.String(), want)
		}
	}
	send(collection, "POST", "/api/v1/admin/campaigns", `{"id":"lifecycle4883","name":"Original","scope":"public","enabled":true}`, 201)
	send(item, "PUT", "/api/v1/admin/campaigns/lifecycle4883", `{"id":"lifecycle4883","name":"Updated","scope":"public","enabled":true}`, 200)
	send(item, "POST", "/api/v1/admin/campaigns/lifecycle4883/disable", "", 200)
	rows, err := s.ListCampaigns(context.Background(), 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "Updated" || rows[0].Enabled {
		t.Fatalf("unexpected campaign: %+v", rows)
	}
	audits, err := s.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) < 3 {
		t.Fatalf("missing durable audit events: %+v", audits)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	persisted, err := reopened.GetCampaign(context.Background(), "lifecycle4883")
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "Updated" || persisted.Enabled {
		t.Fatalf("reopen lost lifecycle: %+v", persisted)
	}
}

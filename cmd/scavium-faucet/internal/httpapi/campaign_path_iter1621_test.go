package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminCampaignPath1621(t *testing.T) {
	handler := handleAdminCampaignDispatch(nil, nil, "", "/api/v1/admin/campaigns/")
	for _, tc := range []struct {
		name, path string
		status     int
		allow      string
	}{
		{"empty-leading-id", "/api/v1/admin/campaigns//abc", 404, ""},
		{"empty-id", "/api/v1/admin/campaigns/", 404, ""},
		{"double-trailing-slash", "/api/v1/admin/campaigns/abc//", 404, ""},
		{"known-id-method", "/api/v1/admin/campaigns/abc", 405, "PUT"},
		{"known-id-trailing-slash", "/api/v1/admin/campaigns/abc/", 405, "PUT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status=%d want=%d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow=%q want=%q", got, tc.allow)
			}
		})
	}
}

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminQueueDispatchPath1622(t *testing.T) {
	h := handleAdminQueueDispatch(nil, nil, "", "/api/v1/admin/queue/")
	for _, tc := range []struct {
		name, path string
		status     int
		allow      string
	}{
		{"empty-action", "/api/v1/admin/queue/", 404, ""},
		{"empty-leading", "/api/v1/admin/queue//retry", 404, ""},
		{"double-trailing", "/api/v1/admin/queue/retry//", 404, ""},
		{"unsupported-action", "/api/v1/admin/queue/other", 404, ""},
		{"valid-retry", "/api/v1/admin/queue/retry", 405, "POST"},
		{"valid-cancel-trailing", "/api/v1/admin/queue/cancel/", 405, "POST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status %d want %d", w.Code, tc.status)
			}
			if got := w.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow %q want %q", got, tc.allow)
			}
		})
	}
}

func TestWalletOwnerCampaignDispatchPath1623(t *testing.T) {
	h := handleWalletOwnerCampaignDispatch(nil, nil, "", nil, "/api/v1/wallet/campaigns/")
	for _, tc := range []struct {
		name, path string
		status     int
		allow      string
	}{
		{"empty-id", "/api/v1/wallet/campaigns/", 404, ""},
		{"empty-leading", "/api/v1/wallet/campaigns//abc", 404, ""},
		{"double-trailing", "/api/v1/wallet/campaigns/abc//", 404, ""},
		{"unknown-action", "/api/v1/wallet/campaigns/abc/other", 404, ""},
		{"update-wrong-verb", "/api/v1/wallet/campaigns/abc", 405, "PUT"},
		{"disable-wrong-verb", "/api/v1/wallet/campaigns/abc/disable", 405, "POST"},
		{"disable-trailing", "/api/v1/wallet/campaigns/abc/disable/", 405, "POST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status %d want %d", w.Code, tc.status)
			}
			if got := w.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow %q want %q", got, tc.allow)
			}
		})
	}
}

// A valid route and verb reach optional-capability detection only after
// malformed routes and unsupported methods have been rejected.
func TestWalletOwnerCampaignDispatchCapability1624(t *testing.T) {
	h := handleWalletOwnerCampaignDispatch(nil, nil, "", nil, "/api/v1/wallet/campaigns/")
	for _, tc := range []struct{ method, path string }{
		{http.MethodPut, "/api/v1/wallet/campaigns/abc"},
		{http.MethodPost, "/api/v1/wallet/campaigns/abc/disable"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s: status %d want 503", tc.method, tc.path, w.Code)
		}
	}
}

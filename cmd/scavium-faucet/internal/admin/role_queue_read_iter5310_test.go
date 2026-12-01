package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Queue retry/cancel are POST-only privileged actions, not read resources.
// A future GET handler at either URL must never inherit viewer rights.
func TestAdmin5310QueueActionsNeverReceiveReadGrants(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleOperator} {
		for _, path := range []string{"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel"} {
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				if RoleAllowsRequest(role, method, path) {
					t.Errorf("%s granted %s %s", role, method, path)
				}
			}
		}
		for _, path := range []string{"/api/v1/admin/queue", "/api/v1/admin/claim/valid_id"} {
			if !RoleAllowsRequest(role, http.MethodGet, path) {
				t.Errorf("%s lost read grant %s", role, path)
			}
		}
	}
	for _, path := range []string{"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel"} {
		if !RoleAllowsRequest(RoleAdmin, http.MethodPost, path) {
			t.Errorf("admin mutation blocked %s", path)
		}
	}
	calls := 0
	handler := RoleAuthMiddleware(map[Role]string{RoleViewer: "viewer5310", RoleOperator: "operator5310"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	for _, roleToken := range []string{"viewer5310", "operator5310"} {
		for _, path := range []string{"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Authorization", "Bearer "+roleToken)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Errorf("%s %s: %d", roleToken, path, rec.Code)
			}
		}
	}
	if calls != 0 {
		t.Fatalf("read-only action reached downstream: %d", calls)
	}
}

package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdmin5306ControlBytePathsFailClosed(t *testing.T) {
	calls := 0
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "adm5306", RoleViewer: "view5306"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	for _, control := range []byte{0, 1, 9, 10, 13, 31, 127} {
		path := "/api/v1/admin/dashboard" + string([]byte{control})
		for _, role := range []Role{RoleAdmin, RoleViewer} {
			if RoleAllowsRequest(role, http.MethodGet, path) {
				t.Errorf("role %s permitted control %d", role, control)
			}
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
			r.URL.Path = path
			if role == RoleAdmin {
				r.Header.Set("Authorization", "Bearer adm5306")
			} else {
				r.Header.Set("Authorization", "Bearer view5306")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden {
				t.Errorf("control %d role %s: %d", control, role, w.Code)
			}
		}
	}
	if calls != 0 {
		t.Fatalf("unexpected dispatches: %d", calls)
	}
}

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAddressRouteValidationPrecedesMethod1626(t *testing.T) {
	prefix := "/api/v1/address/"
	for _, endpoint := range []struct {
		name   string
		h      http.Handler
		suffix string
	}{
		{"history", handleAddressHistory(nil, prefix, "/history"), "/history"},
		{"status", handleAddressStatus(nil, prefix, "/status"), "/status"},
	} {
		for _, tc := range []struct {
			name, path string
			status     int
			allow      string
		}{
			{"empty-id", prefix + endpoint.suffix, 404, ""},
			{"empty-segment", prefix + "/abc" + endpoint.suffix, 404, ""},
			{"nested-segment", prefix + "abc/def" + endpoint.suffix, 404, ""},
			{"valid-resource-wrong-verb", prefix + "abc" + endpoint.suffix, 405, "GET"},
		} {
			t.Run(endpoint.name+"/"+tc.name, func(t *testing.T) {
				w := httptest.NewRecorder()
				endpoint.h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, tc.path, nil))
				if w.Code != tc.status {
					t.Fatalf("status=%d want=%d", w.Code, tc.status)
				}
				if got := w.Header().Get("Allow"); got != tc.allow {
					t.Fatalf("Allow=%q want=%q", got, tc.allow)
				}
			})
		}
	}
}

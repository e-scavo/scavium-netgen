package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJSONContentType5436RejectsAmbiguousHeaderVariants(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values http.Header
		want   int
	}{
		{"absent", http.Header{}, http.StatusOK},
		{"canonical", http.Header{"Content-Type": {"application/json"}}, http.StatusOK},
		{"lowercase-only", http.Header{"content-type": {"application/json"}}, http.StatusOK},
		{"duplicate-values", http.Header{"Content-Type": {"application/json", "text/plain"}}, http.StatusUnsupportedMediaType},
		{"case-variant", http.Header{"Content-Type": {"application/json"}, "content-type": {"text/plain"}}, http.StatusUnsupportedMediaType},
		{"case-variant-same", http.Header{"Content-Type": {"application/json"}, "content-type": {"application/json"}}, http.StatusUnsupportedMediaType},
		{"malformed", http.Header{"Content-Type": {"application/json; charset=\""}}, http.StatusUnsupportedMediaType},
		{"wrong", http.Header{"Content-Type": {"text/plain"}}, http.StatusUnsupportedMediaType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", nil)
			r.Header = tc.values
			w := httptest.NewRecorder()
			if requireJSONContentType(w, r) {
				w.WriteHeader(http.StatusOK)
			}
			if w.Code != tc.want {
				t.Fatalf("status=%d want=%d", w.Code, tc.want)
			}
		})
	}
}

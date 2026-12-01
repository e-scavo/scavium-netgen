package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifiedRevocation5437RejectsAmbiguousContentEncoding(t *testing.T) {
	for _, tc := range []struct {
		name   string
		header http.Header
		good   bool
	}{
		{"absent", http.Header{}, true},
		{"identity", http.Header{"Content-Encoding": {"identity"}}, true},
		{"gzip", http.Header{"Content-Encoding": {"gzip"}}, false},
		{"multi-value", http.Header{"Content-Encoding": {"identity", "gzip"}}, false},
		{"case-variant", http.Header{"Content-Encoding": {"identity"}, "content-encoding": {"gzip"}}, false},
		{"duplicate-identities", http.Header{"Content-Encoding": {"identity", "identity"}}, false},
		{"comma-list", http.Header{"Content-Encoding": {"identity,gzip"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", nil)
			r.Header = tc.header
			w := httptest.NewRecorder()
			got := requireIdentityEncoding5437(w, r)
			if got != tc.good {
				t.Fatalf("accepted=%v want=%v", got, tc.good)
			}
			if !tc.good && w.Code != http.StatusUnsupportedMediaType {
				t.Fatalf("status=%d", w.Code)
			}
		})
	}
}

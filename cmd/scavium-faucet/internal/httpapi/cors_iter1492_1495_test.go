package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Iter1492: the admin namespace root must not inherit public CORS.
func TestIter1492AdminRootIsNotPublicCORS(t *testing.T) {
	if isCORSPublicPath("/api/v1/admin") {
		t.Fatal("bare admin path exposed as public CORS")
	}
}

// Iter1493: protect the entire admin namespace without accidentally blocking
// unrelated public paths that merely share the same textual prefix.
func TestIter1493CORSNamespaceBoundaries(t *testing.T) {
	cases := []struct {
		path   string
		public bool
	}{
		{"/api/v1/admin", false}, {"/api/v1/admin/", false},
		{"/api/v1/admin/dashboard", false}, {"/api/v1/admin/audit", false},
		{"/api/v1/administrator", true}, {"/api/v1/administer", true},
		{"/api/v1/claims", true}, {"/health", true}, {"/ready", true},
		{"/internal", false},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			if got := isCORSPublicPath(tc.path); got != tc.public {
				t.Fatalf("public=%v want %v", got, tc.public)
			}
		})
	}
}

// Iter1494: private paths must reach their authentication middleware unchanged
// even for a permitted browser origin and for OPTIONS requests.
func TestIter1494AdminCORSDoesNotBypassAuth(t *testing.T) {
	calls := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusUnauthorized) })
	handler := CORSHandler(next, []string{"https://wallet.example"})
	for _, method := range []string{http.MethodGet, http.MethodOptions} {
		req := httptest.NewRequest(method, "/api/v1/admin", nil)
		req.Header.Set("Origin", "https://wallet.example")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s status %d", method, rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("%s leaked CORS %q", method, got)
		}
	}
	if calls != 2 {
		t.Fatalf("auth handler called %d times", calls)
	}
}

// Iter1495: the fix must not change normal public preflight and GET behavior.
func TestIter1495PublicCORSUnchanged(t *testing.T) {
	calls := 0
	handler := CORSHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusAccepted) }), []string{"https://wallet.example"})
	for _, tc := range []struct {
		method string
		status int
		calls  int
	}{
		{http.MethodOptions, http.StatusNoContent, 0},
		{http.MethodGet, http.StatusAccepted, 1},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1/claims", nil)
		req.Header.Set("Origin", "https://wallet.example")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.status || calls != tc.calls {
			t.Fatalf("%s status=%d calls=%d", tc.method, rec.Code, calls)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://wallet.example" {
			t.Fatalf("%s origin %q", tc.method, got)
		}
	}
}

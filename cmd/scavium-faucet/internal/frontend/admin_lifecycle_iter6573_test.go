package frontend

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIter6573ManagedAdminEmbeddedControls(t *testing.T) {
	h := Handler()
	load := func(path string) string {
		t.Helper()
		r := httptest.NewRecorder()
		h.ServeHTTP(r, httptest.NewRequest(http.MethodGet, path, nil))
		if r.Code != http.StatusOK {
			t.Fatalf("%s: %d", path, r.Code)
		}
		return r.Body.String()
	}
	html := load("/admin/")
	for _, field := range []string{`id="managedKind"`, `id="managedId"`, `id="managedReason"`, `id="managedRead"`, `id="managedHold" disabled`, `id="managedRelease" disabled`, `id="managedResolve" hidden disabled`, `value="publication"`, `src="/admin/managed-lifecycle-6573.js"`} {
		if !strings.Contains(html, field) {
			t.Fatalf("missing embedded control %s", field)
		}
	}
	js := load("/admin/managed-lifecycle-6573.js")
	for _, expected := range []string{"/api/v1/admin/owner-lifecycle/", "/api/v1/admin/publication", "expected_updated_at", "expected_version", "request_key", "sessionStorage", "textContent"} {
		if !strings.Contains(js, expected) {
			t.Fatalf("missing embedded behavior %s", expected)
		}
	}
	for _, forbidden := range []string{"innerHTML", "localStorage", "document.cookie", "/api/v1/claim", "/enable-verified", "private_key"} {
		if strings.Contains(js, forbidden) {
			t.Fatalf("unexpected operation %s", forbidden)
		}
	}
	if strings.Contains(load("/"), "managed-lifecycle-6573.js") {
		t.Fatal("admin controls leaked into public UI")
	}
}

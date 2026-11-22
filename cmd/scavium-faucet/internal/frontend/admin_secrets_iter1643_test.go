package frontend

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAdmin1643NoSecretEditing checks the actual embedded operator bundle,
// rather than trusting a source-only assertion. Admin bearer entry is an
// authentication mechanism, not an API for editing server secrets. This
// intentionally does not claim browser-level secret isolation or CSP coverage.
func TestAdmin1643NoSecretEditing(t *testing.T) {
	h := Handler()
	load := func(path string) string {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		return rec.Body.String()
	}
	html := load("/admin/")
	js := load("/admin/admin.js")
	if !strings.Contains(html, `id="token" type="password"`) {
		t.Fatal("admin bearer input is not masked")
	}
	for _, forbidden := range []string{"id=\"privateKey\"", "id=\"rpcPassword\"", "id=\"mnemonic\"", "id=\"adminSecret\"", "id=\"jwtSecret\""} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("server-secret editor present: %s", forbidden)
		}
	}
	for _, forbidden := range []string{"localStorage", "document.cookie", "/api/v1/admin/secrets", "/api/v1/admin/config/secrets", "private_key", "mnemonic"} {
		if strings.Contains(js, forbidden) {
			t.Fatalf("admin bundle contains forbidden secret operation %q", forbidden)
		}
	}
	if !strings.Contains(js, "sessionStorage") || !strings.Contains(js, "Authorization") {
		t.Fatal("admin bundle missing session-scoped bearer authentication")
	}
}

// TestAdmin1644StaticDispatch ensures both operator entry forms and the
// script are reachable, while missing operator assets never become public UI.
func TestAdmin1644StaticDispatch(t *testing.T) {
	h := Handler()
	for _, path := range []string{"/admin", "/admin/"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "SCAVIUM Faucet Admin") {
			t.Fatalf("%s: code=%d, admin entry absent", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/index.html", nil))
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "./" {
		t.Fatalf("admin index canonical redirect: status=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/admin.js", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "saveToken") {
		t.Fatalf("admin JS: code=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/does-not-exist.js", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing admin asset: code=%d, want 404", rec.Code)
	}
}

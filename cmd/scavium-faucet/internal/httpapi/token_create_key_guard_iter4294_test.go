package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
)

func TestTokenCreate4294RejectsAmbiguousIdempotencyKeys(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "tokens.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	svc := admin.NewSQLiteReadAdminService(store)
	for _, key := range []string{"a b", "a,b", "caf\u00e9", "bad\tkey", strings.Repeat("a", 129)} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handleAdminTokens(svc, nil, "")(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_request_key") {
			t.Fatalf("key %q: %d %s", key, rec.Code, rec.Body.String())
		}
	}
}

func TestTokenCreate4295RejectsDuplicateKeys(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "tokens.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Idempotency-Key", "first")
	req.Header.Add("Idempotency-Key", "second")
	rec := httptest.NewRecorder()
	handleAdminTokens(admin.NewSQLiteReadAdminService(store), nil, "")(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_request_key") {
		t.Fatalf("duplicate keys: %d %s", rec.Code, rec.Body.String())
	}
}

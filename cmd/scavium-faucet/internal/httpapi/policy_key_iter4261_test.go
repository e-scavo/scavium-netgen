package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestPolicy4261HTTPDurableReplayAndConflict(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "policy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := handleAdminPolicy(admin.NewSQLiteReadAdminService(store), nil, "")
	call := func(method, body, key string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/admin/policy", strings.NewReader(body))
		req.RemoteAddr = "192.0.2.44:1234"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	first := call(http.MethodPut, `{"cooldown_seconds":42}`, "key4261")
	if first.Code != 200 {
		t.Fatalf("first %d %s", first.Code, first.Body.String())
	}
	replay := call(http.MethodPut, `{"cooldown_seconds":42}`, "key4261")
	if replay.Code != 200 || replay.Body.String() != first.Body.String() {
		t.Fatalf("replay %d %s", replay.Code, replay.Body.String())
	}
	conflict := call(http.MethodPut, `{"cooldown_seconds":43}`, "key4261")
	if conflict.Code != 409 {
		t.Fatalf("conflict %d %s", conflict.Code, conflict.Body.String())
	}
	// A different request changes the revision, making the old replay stale.
	changed := call(http.MethodPut, `{"cooldown_seconds":42}`, "key4261b")
	if changed.Code != 200 {
		t.Fatalf("changed %d %s", changed.Code, changed.Body.String())
	}
	stale := call(http.MethodPut, `{"cooldown_seconds":42}`, "key4261")
	if stale.Code != 409 {
		t.Fatalf("stale %d %s", stale.Code, stale.Body.String())
	}
	cleared := call(http.MethodDelete, "", "key4261c")
	if cleared.Code != 200 {
		t.Fatalf("clear %d %s", cleared.Code, cleared.Body.String())
	}
	clearReplay := call(http.MethodDelete, "", "key4261c")
	if clearReplay.Code != 200 {
		t.Fatalf("clear replay %d %s", clearReplay.Code, clearReplay.Body.String())
	}
	got, err := store.GetRuntimePolicy(context.Background())
	if err != nil || got.CooldownSeconds != 0 {
		t.Fatalf("policy after clear %+v %v", got, err)
	}
}

package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type failedModeRead4286 struct {
	*storesqlite.Store
	failures int
}

func (s *failedModeRead4286) LatestAuditedFaucetMode(ctx context.Context) (string, bool, error) {
	if s.failures > 0 {
		s.failures--
		return "", false, errors.New("simulated read outage")
	}
	return s.Store.LatestAuditedFaucetMode(ctx)
}

func TestAdmin4286PostcommitReconciliationReturnsRetryable503(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	adapter := &failedModeRead4286{Store: db, failures: 2}
	svc := admin.NewSQLiteReadAdminService(adapter)
	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/faucet/mode", strings.NewReader(`{"mode":"paused"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "reconcile-4286")
		rec := httptest.NewRecorder()
		handleAdminSetMode(svc, nil, "")(rec, req)
		return rec
	}
	first := send()
	if first.Code != 503 || !strings.Contains(first.Body.String(), "mode_reconciliation_required") {
		t.Fatalf("first=%d %s", first.Code, first.Body.String())
	}
	second := send()
	if second.Code != 200 {
		t.Fatalf("replay=%d %s", second.Code, second.Body.String())
	}
	audits, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("audits=%d err=%v", len(audits), err)
	}
}

func TestAdmin4287ConflictWithPersistentReadFailureReturns503(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	winner := admin.NewSQLiteReadAdminService(db)
	if err := winner.SetModeWithAuditKey(context.Background(), "maintenance", "192.0.2.1", "conflict-4287"); err != nil {
		t.Fatal(err)
	}
	adapter := &failedModeRead4286{Store: db, failures: 2}
	loser := admin.NewSQLiteReadAdminService(adapter)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/faucet/mode", strings.NewReader(`{"mode":"paused"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "conflict-4287")
	rec := httptest.NewRecorder()
	handleAdminSetMode(loser, nil, "")(rec, req)
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "mode_reconciliation_required") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/admin/faucet/mode", strings.NewReader(`{"mode":"paused"}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", "conflict-4287")
	rec2 := httptest.NewRecorder()
	handleAdminSetMode(loser, nil, "")(rec2, req2)
	if rec2.Code != 409 {
		t.Fatalf("after recovery status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	audits, err := db.ListAdminAudit(context.Background(), 10)
	if err != nil || len(audits) != 1 {
		t.Fatalf("audits=%d err=%v", len(audits), err)
	}
}

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

type modeConflictService4268 struct{ admin.AdminService }

func (s modeConflictService4268) SetMode(context.Context, string, string) error {
	return admin.ErrModeConflict
}

func TestAdmin4268ModeCASConflictIsHTTP409(t *testing.T) {
	svc := modeConflictService4268{AdminService: admin.NewInMemoryAdminService()}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/faucet/mode", strings.NewReader(`{"mode":"paused"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handleAdminSetMode(svc, nil, "")(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "mode_conflict") {
		t.Fatalf("missing stable conflict code: %s", rec.Body.String())
	}
}

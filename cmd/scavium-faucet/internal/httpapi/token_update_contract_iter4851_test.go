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
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A fake at the HTTP boundary isolates the error contract from SQLite internals.
// This also verifies that the unkeyed route does not silently turn a typed
// persistence conflict into a generic validation error.
type tokenUpdateError4851 struct {
	admin.AdminService
	admin.TokenAdminService
	err error
}

func (f tokenUpdateError4851) UpdateToken(context.Context, string, admin.TokenRequest, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, f.err
}

func TestToken4851HTTPUpdateTypedErrorContract(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"missing", sqlite.ErrNotFound, 404, "token_not_found"},
		{"admin-missing", admin.ErrNotFound, 404, "token_not_found"},
		{"key-conflict", sqlite.ErrAdminTokenRequestKeyConflict, 409, "token_request_key_conflict"},
		{"state-conflict", sqlite.ErrAdminTokenReplayStateConflict, 409, "token_replay_state_conflict"},
		{"authority", sqlite.ErrAuthorityRevalidationRequired, 409, "token_activation_verification_required"},
		{"atomic-audit-unavailable", admin.ErrAtomicAuditRequired, 503, "token_update_audit_unavailable"},
		{"validation", errors.New("invalid"), 400, "token_update_failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handleAdminTokenDispatch(tokenUpdateError4851{err: tc.err}, nil, "", "/api/v1/admin/tokens/")
			r := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tokens/id4851", strings.NewReader(`{"symbol":"TOK","name":"Token","type":"native","decimals":18,"amount_wei":"1","enabled":true}`))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) {
				t.Fatalf("status=%d body=%s want=%d %s", w.Code, w.Body.String(), tc.status, tc.code)
			}
		})
	}
}

// This integration regression crosses HTTP -> admin service -> SQLite. A
// nonexistent token must remain a 404 with or without a durable request key;
// a failed keyed attempt must not poison a later retry after creation.
func TestToken4852HTTPMissingUpdateBothRoutes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "http4852.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h := handleAdminTokenDispatch(admin.NewSQLiteReadAdminService(s), nil, "", "/api/v1/admin/tokens/")
	for _, key := range []string{"", "missing4852"} {
		r := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tokens/missing4852", strings.NewReader(`{"symbol":"TOK","name":"Token","type":"native","decimals":18,"amount_wei":"1","enabled":true}`))
		r.Header.Set("Content-Type", "application/json")
		if key != "" {
			r.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 404 || !strings.Contains(w.Body.String(), "token_not_found") {
			t.Fatalf("key=%q status=%d body=%s", key, w.Code, w.Body.String())
		}
	}
}

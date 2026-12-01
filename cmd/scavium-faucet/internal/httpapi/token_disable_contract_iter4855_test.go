package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type tokenDisableError4855 struct {
	admin.AdminService
	admin.TokenAdminService
	err error
}

func (f tokenDisableError4855) DisableToken(context.Context, string, string) error { return f.err }
func (f tokenDisableError4855) DisableTokenKey(context.Context, string, string, string) error {
	return f.err
}

func TestToken4855HTTPDisableErrorContractBothPaths(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"missing", admin.ErrNotFound, 404, "token_not_found_or_disabled"},
		{"state", sqlite.ErrAdminTokenReplayStateConflict, 409, "token_replay_state_conflict"},
		{"chronology", sqlite.ErrTokenDisableChronologyConflict, 409, "token_disable_chronology_conflict"},
		{"key", sqlite.ErrAdminTokenRequestKeyConflict, 409, "token_request_key_conflict"},
		{"audit", admin.ErrAtomicAuditRequired, 503, "token_disable_audit_unavailable"},
		{"authority-or-campaign-blocked", admin.ErrInvalidCampaign, 409, "token_disable_state_conflict"},
		{"validation", errors.New("bad input"), 400, "token_disable_failed"},
		{"canonical-input", admin.ErrInvalidTokenDisableInput, 400, "token_disable_invalid_input"},
	}
	for _, c := range cases {
		for _, keyed := range []bool{false, true} {
			t.Run(c.name+map[bool]string{true: "-keyed", false: "-unkeyed"}[keyed], func(t *testing.T) {
				h := handleAdminTokenDispatch(tokenDisableError4855{err: c.err}, nil, "", "/api/v1/admin/tokens/")
				r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/id4855/disable", nil)
				if keyed {
					r.Header.Set("Idempotency-Key", "request4855")
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != c.status || !strings.Contains(w.Body.String(), c.code) {
					t.Fatalf("keyed=%v status=%d body=%s want=%d %s", keyed, w.Code, w.Body.String(), c.status, c.code)
				}
			})
		}
	}
}

// Invalid paths and methods must be rejected before attempting to invoke
// optional admin capabilities. This protects the public HTTP contract when
// a deployment does not expose a token writer.
func TestToken4857DisableDispatchMethodAndPathPrecedence(t *testing.T) {
	h := handleAdminTokenDispatch(tokenDisableError4855{err: admin.ErrAtomicAuditRequired}, nil, "", "/api/v1/admin/tokens/")
	for _, tc := range []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{"wrong-method", "PUT", "/api/v1/admin/tokens/id4857/disable", 405, "POST"},
		{"wrong-path", "POST", "/api/v1/admin/tokens/id4857/unknown", 404, ""},
		{"missing-id", "POST", "/api/v1/admin/tokens//disable", 404, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status || w.Header().Get("Allow") != tc.allow {
				t.Fatalf("status=%d allow=%q body=%s", w.Code, w.Header().Get("Allow"), w.Body.String())
			}
		})
	}
}

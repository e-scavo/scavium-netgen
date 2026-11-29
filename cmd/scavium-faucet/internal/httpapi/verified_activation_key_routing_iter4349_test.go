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

type verifiedActivationRouting4349 struct {
	admin.AdminService
	calls                      int
	lastID, lastActor, lastKey string
	failure                    error
}

func (s *verifiedActivationRouting4349) EnableVerifiedToken(context.Context, string, string) error {
	return nil
}
func (s *verifiedActivationRouting4349) EnableVerifiedCampaign(context.Context, string, string) error {
	return nil
}
func (s *verifiedActivationRouting4349) EnableVerifiedTokenKey4331(_ context.Context, id, actor, key string) error {
	s.calls++
	s.lastID, s.lastActor, s.lastKey = id, actor, key
	return s.failure
}
func (s *verifiedActivationRouting4349) EnableVerifiedCampaignKey4331(_ context.Context, id, actor, key string) error {
	s.calls++
	s.lastID, s.lastActor, s.lastKey = id, actor, key
	return s.failure
}

func TestAdmin4349VerifiedActivationKeyHTTPRouting(t *testing.T) {
	for _, kind := range []string{"tokens", "campaigns"} {
		t.Run(kind, func(t *testing.T) {
			svc := &verifiedActivationRouting4349{}
			prefix := "/api/v1/admin/" + kind + "/"
			var h http.HandlerFunc
			if kind == "tokens" {
				h = handleAdminTokenDispatch(svc, nil, "", prefix)
			} else {
				h = handleAdminCampaignDispatch(svc, nil, "", prefix)
			}
			call := func(key string) (int, string) {
				t.Helper()
				req := httptest.NewRequest(http.MethodPost, prefix+"asset4349/enable-verified", nil)
				req.RemoteAddr = "192.0.2.19:1234"
				req.Header.Set("Idempotency-Key", key)
				w := httptest.NewRecorder()
				h(w, req)
				return w.Code, w.Body.String()
			}
			for i := 0; i < 2; i++ {
				code, body := call("activation4349")
				if code != 200 || !strings.Contains(body, "enabled") {
					t.Fatalf("replay %d: %d %s", i, code, body)
				}
			}
			if svc.calls != 2 || svc.lastID != "asset4349" || svc.lastKey != "activation4349" {
				t.Fatalf("routing: %+v", svc)
			}
			svc.failure = sqlite.ErrVerifiedActivationKeyConflict4330
			if code, body := call("activation4349"); code != 409 || !strings.Contains(body, "admin_idempotency_key_conflict") {
				t.Fatalf("conflict: %d %s", code, body)
			}
			svc.failure = sqlite.ErrVerifiedActivationReplayStale4438
			if code, body := call("activation4349"); code != 409 || !strings.Contains(body, "verified_activation_superseded") {
				t.Fatalf("superseded: %d %s", code, body)
			}
			svc.failure = errors.New("uncertain commit")
			if code, body := call("activation4349"); code != 503 || !strings.Contains(body, "verified_activation_retry_required") {
				t.Fatalf("uncertain: %d %s", code, body)
			}
		})
	}
}

func TestAdmin4350VerifiedActivationPreflightDoesNotMutate(t *testing.T) {
	for _, kind := range []string{"tokens", "campaigns"} {
		svc := &verifiedActivationRouting4349{}
		prefix := "/api/v1/admin/" + kind + "/"
		var h http.HandlerFunc
		if kind == "tokens" {
			h = handleAdminTokenDispatch(svc, nil, "", prefix)
		} else {
			h = handleAdminCampaignDispatch(svc, nil, "", prefix)
		}
		for _, tc := range []struct {
			name, method string
			keys         []string
			want         int
		}{
			{"wrong-method", http.MethodGet, []string{"stable4350"}, 405},
			{"duplicate", http.MethodPost, []string{"stable4350", "another4350"}, 400},
			{"comma", http.MethodPost, []string{"bad,key"}, 400},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, prefix+"asset4350/enable-verified", nil)
				for _, key := range tc.keys {
					req.Header.Add("Idempotency-Key", key)
				}
				w := httptest.NewRecorder()
				h(w, req)
				if w.Code != tc.want {
					t.Fatalf("status %d body %s", w.Code, w.Body.String())
				}
				if svc.calls != 0 {
					t.Fatalf("mutated on invalid request: %d", svc.calls)
				}
			})
		}
	}
}

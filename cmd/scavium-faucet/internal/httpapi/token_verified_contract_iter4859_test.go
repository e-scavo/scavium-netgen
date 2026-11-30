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

type verifiedContract4859 struct {
	admin.AdminService
	err   error
	calls int
}

func (s *verifiedContract4859) EnableVerifiedToken(context.Context, string, string) error {
	s.calls++
	return s.err
}
func (s *verifiedContract4859) EnableVerifiedCampaign(context.Context, string, string) error {
	s.calls++
	return s.err
}
func (s *verifiedContract4859) EnableVerifiedCampaignKey4331(context.Context, string, string, string) error {
	s.calls++
	return s.err
}
func (s *verifiedContract4859) EnableVerifiedTokenKey4331(context.Context, string, string, string) error {
	s.calls++
	return s.err
}

func TestVerified4859HTTPErrorContractBothPaths(t *testing.T) {
	for _, tc := range []struct {
		name           string
		err            error
		unkeyed, keyed int
		code           string
	}{
		{"missing", admin.ErrNotFound, 404, 404, "verified_token_not_found"},
		{"audit", admin.ErrAtomicAuditRequired, 503, 503, "verified_activation_audit_unavailable"},
		{"authority", errors.New("authority rejected"), 409, 503, ""},
		{"key-conflict", sqlite.ErrVerifiedActivationKeyConflict4330, 409, 409, ""},
		{"stale", sqlite.ErrVerifiedActivationReplayStale4438, 409, 409, ""},
	} {
		for _, keyed := range []bool{false, true} {
			t.Run(tc.name+map[bool]string{true: "-keyed", false: "-unkeyed"}[keyed], func(t *testing.T) {
				svc := &verifiedContract4859{err: tc.err, AdminService: admin.NewInMemoryAdminService()}
				h := handleAdminTokenDispatch(svc, nil, "", "/api/v1/admin/tokens/")
				req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/one/enable-verified", nil)
				if keyed {
					req.Header.Set("Idempotency-Key", "request4859")
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				want := tc.unkeyed
				if keyed {
					want = tc.keyed
				}
				if rec.Code != want || (tc.code != "" && !strings.Contains(rec.Body.String(), tc.code)) || svc.calls != 1 {
					t.Fatalf("status=%d want=%d calls=%d body=%s", rec.Code, want, svc.calls, rec.Body.String())
				}
			})
		}
	}
}

func TestVerified4860CampaignErrorContractBothPaths(t *testing.T) {
	for _, tc := range []struct {
		name           string
		err            error
		unkeyed, keyed int
		code           string
	}{
		{"missing", admin.ErrNotFound, 404, 404, "verified_campaign_not_found"},
		{"audit", admin.ErrAtomicAuditRequired, 503, 503, "verified_activation_audit_unavailable"},
		{"authority", errors.New("authority rejected"), 409, 503, ""},
		{"key-conflict", sqlite.ErrVerifiedActivationKeyConflict4330, 409, 409, ""},
		{"stale", sqlite.ErrVerifiedActivationReplayStale4438, 409, 409, ""},
	} {
		for _, keyed := range []bool{false, true} {
			t.Run(tc.name+map[bool]string{true: "-keyed", false: "-unkeyed"}[keyed], func(t *testing.T) {
				svc := &verifiedContract4859{err: tc.err, AdminService: admin.NewInMemoryAdminService()}
				h := handleAdminCampaignDispatch(svc, nil, "", "/api/v1/admin/campaigns/")
				req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns/one/enable-verified", nil)
				if keyed {
					req.Header.Set("Idempotency-Key", "request4860")
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				want := tc.unkeyed
				if keyed {
					want = tc.keyed
				}
				if rec.Code != want || (tc.code != "" && !strings.Contains(rec.Body.String(), tc.code)) || svc.calls != 1 {
					t.Fatalf("status=%d want=%d calls=%d body=%s", rec.Code, want, svc.calls, rec.Body.String())
				}
			})
		}
	}
}

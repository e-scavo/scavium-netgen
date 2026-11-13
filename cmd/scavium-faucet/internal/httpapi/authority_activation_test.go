package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

type activationAdminStub struct {
	admin.AdminService
	tokenCalls    int
	campaignCalls int
	tokenErr      error
	campaignErr   error
	tokenActor    string
	campaignActor string
}

func (s *activationAdminStub) EnableVerifiedToken(_ context.Context, id, actor string) error {
	s.tokenCalls++
	s.tokenActor = actor
	if id != "token-1" {
		return errors.New("unexpected token")
	}
	return s.tokenErr
}
func (s *activationAdminStub) EnableVerifiedCampaign(_ context.Context, id, actor string) error {
	s.campaignCalls++
	s.campaignActor = actor
	if id != "campaign-1" {
		return errors.New("unexpected campaign")
	}
	return s.campaignErr
}

func TestVerifiedActivationHTTPAuthorizationAndRouting(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		token      bool
	}{
		{"token", "/api/v1/admin/tokens/token-1/enable-verified", true},
		{"campaign", "/api/v1/admin/campaigns/campaign-1/enable-verified", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &activationAdminStub{AdminService: admin.NewInMemoryAdminService()}
			deps := testAdminDeps()
			deps.AdminService = svc
			handler := NewHandler(deps)
			for _, tt := range []struct {
				name, method, auth string
				status             int
			}{
				{"unauthenticated", http.MethodPost, "", http.StatusUnauthorized},
				{"wrong bearer", http.MethodPost, "wrong", http.StatusUnauthorized},
				{"wrong method", http.MethodGet, testAdminToken, http.StatusMethodNotAllowed},
				{"success", http.MethodPost, testAdminToken, http.StatusOK},
			} {
				t.Run(tt.name, func(t *testing.T) {
					req := httptest.NewRequest(tt.method, tc.path, nil)
					if tt.auth != "" {
						req.Header.Set("Authorization", "Bearer "+tt.auth)
					}
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					if rec.Code != tt.status {
						t.Fatalf("status %d, want %d: %s", rec.Code, tt.status, rec.Body.String())
					}
				})
			}
			if tc.token && (svc.tokenCalls != 1 || svc.campaignCalls != 0) {
				t.Fatalf("unexpected calls token=%d campaign=%d", svc.tokenCalls, svc.campaignCalls)
			}
			if !tc.token && (svc.campaignCalls != 1 || svc.tokenCalls != 0) {
				t.Fatalf("unexpected calls token=%d campaign=%d", svc.tokenCalls, svc.campaignCalls)
			}
		})
	}
}

// Verified activation is intentionally independent of the token catalog API.
// A service implementing only AuthorityActivationService must still reach this
// route, while ordinary token catalog endpoints remain unavailable.
func TestVerifiedActivationWithoutTokenCatalog(t *testing.T) {
	svc := &activationAdminStub{AdminService: admin.NewInMemoryAdminService()}
	deps := testAdminDeps()
	deps.AdminService = svc
	handler := NewHandler(deps)
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodPost, "/api/v1/admin/tokens/token-1/enable-verified", http.StatusOK},
		{http.MethodGet, "/api/v1/admin/tokens/token-1/enable-verified", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/v1/admin/tokens", http.StatusServiceUnavailable},
		{http.MethodPut, "/api/v1/admin/tokens/token-1", http.StatusServiceUnavailable},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, adminRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s %s: status=%d, want=%d: %s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
	if svc.tokenCalls != 1 {
		t.Errorf("verified token activation calls=%d, want 1", svc.tokenCalls)
	}
}

func TestVerifiedActivationHTTPFailClosed(t *testing.T) {
	for _, path := range []string{
		"/api/v1/admin/tokens/token-1/enable-verified",
		"/api/v1/admin/campaigns/campaign-1/enable-verified",
	} {
		t.Run(path, func(t *testing.T) {
			deps := testAdminDeps()
			rec := httptest.NewRecorder()
			NewHandler(deps).ServeHTTP(rec, adminRequest(http.MethodPost, path, nil))
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("unsupported store status=%d want 503", rec.Code)
			}
			svc := &activationAdminStub{AdminService: admin.NewInMemoryAdminService(), tokenErr: errors.New("rpc failed"), campaignErr: errors.New("rpc failed")}
			deps.AdminService = svc
			rec = httptest.NewRecorder()
			NewHandler(deps).ServeHTTP(rec, adminRequest(http.MethodPost, path, nil))
			if rec.Code != http.StatusConflict {
				t.Fatalf("failed authority status=%d want 409", rec.Code)
			}
			if rec.Body.String() == "" {
				t.Fatal("missing error envelope")
			}
		})
	}
}

// The in-memory admin implementation intentionally does not expose verified
// activation: it cannot provide durable on-chain evidence and atomic auditing.
func TestVerifiedActivationInMemoryExplicitlyUnavailable(t *testing.T) {
	deps := testAdminDeps()
	deps.AdminService = admin.NewInMemoryAdminService()
	for _, path := range []string{
		"/api/v1/admin/tokens/token-1/enable-verified",
		"/api/v1/admin/campaigns/campaign-1/enable-verified",
	} {
		rec := httptest.NewRecorder()
		NewHandler(deps).ServeHTTP(rec, adminRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("in-memory verified activation %s: status %d, want 503", path, rec.Code)
		}
	}
}

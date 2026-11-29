package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type reviewRetry4315 struct {
	admin.AdminService
	admin.TokenAdminService
	calls int
	key   string
	err   error
}

func (s *reviewRetry4315) ReviewTokenRegistrationWithAuditKey4306(_ context.Context, _ string, _ admin.RegistrationReviewRequest, _, key string) (domain.FaucetTokenRegistration, error) {
	s.calls++
	s.key = key
	return domain.FaucetTokenRegistration{}, s.err
}

func TestReview4315UncertainCommitRequiresSameKeyRetry(t *testing.T) {
	svc := &reviewRetry4315{AdminService: admin.NewInMemoryAdminService(), err: errors.New("database unavailable after commit")}
	handler := handleAdminTokenRegistrationDispatch(svc, nil, "", "/api/v1/admin/token-registrations/")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/token-registrations/registration-4315/review", strings.NewReader(`{"status":"rejected","reason":"invalid"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "recovery-4315")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "registration_review_retry_required") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if svc.calls != 1 || svc.key != "recovery-4315" {
		t.Fatalf("calls=%d key=%q", svc.calls, svc.key)
	}
}

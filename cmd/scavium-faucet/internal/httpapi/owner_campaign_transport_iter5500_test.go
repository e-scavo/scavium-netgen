package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

const owner5500 = "0x1111111111111111111111111111111111111111"
const ownerPayload5500 = `{"owner_address":"` + owner5500 + `","wallet_challenge_id":"proof","wallet_signature":"signature","id":"campaign5500","name":"test","token_id":"token5500","scope":"public","budget_wei":"100","enabled":true}`

type ownerFaultService5500 struct {
	admin.AdminService
	err    error
	cancel context.CancelFunc
	calls  int
}

func (s *ownerFaultService5500) fail() error {
	s.calls++
	if s.cancel != nil {
		s.cancel()
	}
	return s.err
}
func (s *ownerFaultService5500) CreateOwnerCampaign(context.Context, common.Address, admin.CampaignRequest, string) (domain.Campaign, error) {
	return domain.Campaign{}, s.fail()
}
func (s *ownerFaultService5500) UpdateOwnerCampaign(context.Context, common.Address, string, admin.CampaignRequest, string) (domain.Campaign, error) {
	return domain.Campaign{}, s.fail()
}
func (s *ownerFaultService5500) DisableOwnerCampaign(context.Context, common.Address, string, string) error {
	return s.fail()
}
func (s *ownerFaultService5500) ListOwnerCampaigns(context.Context, common.Address, int, int) ([]domain.Campaign, error) {
	return nil, s.fail()
}

type proofFault5500 struct {
	faucet.ReadService
	err    error
	cancel context.CancelFunc
	calls  int
}

func (p *proofFault5500) VerifyWalletProof(context.Context, common.Address, string, string) error {
	p.calls++
	if p.cancel != nil {
		p.cancel()
	}
	return p.err
}

func sendOwner5500(t *testing.T, proof faucet.ReadService, svc admin.AdminService, method, path, body string, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if ctx != nil {
		req = req.WithContext(ctx)
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	if strings.SplitN(path, "?", 2)[0] == "/api/v1/wallet/campaigns" {
		handleWalletOwnerCampaigns(proof, svc, "", nil)(rec, req)
	} else {
		handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
	}
	return rec
}

func TestOwnerCampaign5500StorageFaultIsUnavailableNotBadRequest(t *testing.T) {
	for _, tc := range []struct{ name, method, path, body string }{
		{"create", http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500},
		{"update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", ownerPayload5500},
		{"disable", http.MethodPost, "/api/v1/wallet/campaigns/campaign5500/disable", ownerPayload5500},
		{"list", http.MethodGet, "/api/v1/wallet/campaigns", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &ownerFaultService5500{err: errors.New("sqlite secret owner campaign")}
			proof := &proofFault5500{}
			path := tc.path
			if tc.name == "list" {
				path += "?owner_address=" + owner5500 + "&wallet_challenge_id=proof&wallet_signature=signature"
			}
			// List query keeps same path for router and adds query to URL.
			req := httptest.NewRequest(tc.method, path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			if tc.name == "list" {
				handleWalletOwnerCampaigns(proof, service, "", nil)(rec, req)
			} else if tc.name == "create" {
				handleWalletOwnerCampaigns(proof, service, "", nil)(rec, req)
			} else {
				handleWalletOwnerCampaignDispatch(proof, service, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
			}
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			if service.calls != 1 {
				t.Fatalf("service calls=%d", service.calls)
			}
			if strings.Contains(rec.Body.String(), "sqlite") || strings.Contains(rec.Body.String(), "secret") {
				t.Fatalf("leaked backend: %s", rec.Body.String())
			}
		})
	}
}

func TestOwnerCampaign5501ProofBackendErrorIsUnavailable(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"storage", errors.New("sqlite challenge read failed"), http.StatusServiceUnavailable},
		{"invalid", faucet.ErrClaimRejected, http.StatusUnauthorized},
		{"expired", domain.ErrWalletChallengeInvalid, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &ownerFaultService5500{}
			proof := &proofFault5500{err: tc.err}
			rec := sendOwner5500(t, proof, service, http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500, nil)
			if rec.Code != tc.status || service.calls != 0 {
				t.Fatalf("status=%d want=%d calls=%d body=%s", rec.Code, tc.status, service.calls, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "sqlite") {
				t.Fatalf("leaked backend: %s", rec.Body.String())
			}
		})
	}
}

func TestOwnerCampaign5502CancellationBeforeOrDuringProof(t *testing.T) {
	for _, during := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		service := &ownerFaultService5500{}
		proof := &proofFault5500{}
		if during {
			proof.cancel = cancel
		} else {
			cancel()
		}
		rec := sendOwner5500(t, proof, service, http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500, ctx)
		if rec.Code != http.StatusServiceUnavailable || service.calls != 0 {
			t.Fatalf("during=%v status=%d calls=%d body=%s", during, rec.Code, service.calls, rec.Body.String())
		}
		if !during && proof.calls != 0 {
			t.Fatalf("pre-cancel invoked proof: %d", proof.calls)
		}
	}
}

func TestOwnerCampaign5503CanceledAdapterCannotAdvertiseSuccess(t *testing.T) {
	for _, tc := range []struct{ name, method, path, body string }{
		{"create", http.MethodPost, "/api/v1/wallet/campaigns", ownerPayload5500},
		{"update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", ownerPayload5500},
		{"disable", http.MethodPost, "/api/v1/wallet/campaigns/campaign5500/disable", ownerPayload5500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			service := &ownerFaultService5500{cancel: cancel}
			proof := &proofFault5500{}
			rec := sendOwner5500(t, proof, service, tc.method, tc.path, tc.body, ctx)
			if rec.Code != http.StatusServiceUnavailable || service.calls != 1 {
				t.Fatalf("status=%d calls=%d body=%s", rec.Code, service.calls, rec.Body.String())
			}
		})
	}
}

// 5507: read-side owner campaign operations must not advertise a successful
// listing when cancellation arrives inside the backend adapter or proof step.
func TestOwnerCampaign5507CanceledListDoesNotAdvertiseData(t *testing.T) {
	for _, tc := range []struct {
		name        string
		cancelProof bool
	}{
		{"cancel-during-proof", true}, {"cancel-during-list", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			service := &ownerFaultService5500{}
			proof := &proofFault5500{}
			if tc.cancelProof {
				proof.cancel = cancel
			} else {
				service.cancel = cancel
			}
			path := "/api/v1/wallet/campaigns?owner_address=" + owner5500 + "&wallet_challenge_id=proof&wallet_signature=signature"
			rec := sendOwner5500(t, proof, service, http.MethodGet, path, "", ctx)
			wantCalls := 1
			if tc.cancelProof {
				wantCalls = 0
			}
			if rec.Code != http.StatusServiceUnavailable || service.calls != wantCalls || strings.Contains(rec.Body.String(), "campaigns\": [") {
				t.Fatalf("status=%d list calls=%d body=%s", rec.Code, service.calls, rec.Body.String())
			}
		})
	}
}

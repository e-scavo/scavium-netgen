package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type registrationFault5487 struct {
	faucet.ReadService
	err error
}

func (f registrationFault5487) SubmitTokenRegistration(context.Context, faucet.TokenRegistrationRequest) (domain.FaucetTokenRegistration, error) {
	return domain.FaucetTokenRegistration{}, f.err
}

// Wallet registration is public. SQL faults, paths, RPC errors and free-form
// adapter strings must not cross its HTTP boundary as error.details.reason.
func TestWalletRegistration5487ErrorClassificationAndRedaction(t *testing.T) {
	const payload = `{"owner_address":"0x1111111111111111111111111111111111111111","token_id":"test5487","symbol":"TST","name":"Test","type":"erc20","address":"0x2222222222222222222222222222222222222222","decimals":18,"amount_wei":"1","wallet_challenge_id":"challenge","wallet_signature":"0xsignature"}`
	for _, tc := range []struct {
		name      string
		err       error
		code      int
		errorCode string
		reason    string
	}{
		{"rejected-known", &faucet.ClaimError{Kind: faucet.ErrClaimRejected, Reason: "wallet_proof_incomplete"}, http.StatusBadRequest, "token_registration_failed", "wallet_proof_incomplete"},
		{"rejected-unknown", &faucet.ClaimError{Kind: faucet.ErrClaimRejected, Reason: "sqlite /var/lib/private/key"}, http.StatusBadRequest, "token_registration_failed", ""},
		{"storage-fault", errors.New("sqlite /var/lib/private/key: disk I/O failure"), http.StatusServiceUnavailable, "token_registration_unavailable", ""},
		{"canceled", context.Canceled, http.StatusServiceUnavailable, "token_registration_unavailable", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/tokens/register", strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			handleWalletTokenRegistration(registrationFault5487{err: tc.err}, "", nil)(recorder, req)
			output := recorder.Body.String()
			if recorder.Code != tc.code || !strings.Contains(output, tc.errorCode) {
				t.Fatalf("response %d %q expected %d %s", recorder.Code, output, tc.code, tc.errorCode)
			}
			if strings.Contains(output, "sqlite") || strings.Contains(output, "/var/lib") || strings.Contains(output, "disk I/O") {
				t.Fatalf("sensitive backend details leaked: %s", output)
			}
			if tc.reason != "" && !strings.Contains(output, tc.reason) {
				t.Fatalf("expected safe reason %s in %s", tc.reason, output)
			}
		})
	}
}

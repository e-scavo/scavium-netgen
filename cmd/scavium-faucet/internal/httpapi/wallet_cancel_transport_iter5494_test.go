package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type walletIgnoringCancellation5494 struct {
	faucet.ReadService
	challengeCalls    int
	registrationCalls int
	cancel            context.CancelFunc
}

func (f *walletIgnoringCancellation5494) CreateWalletChallenge(context.Context, faucet.WalletChallengeRequest) (faucet.WalletChallengeResponse, error) {
	f.challengeCalls++
	if f.cancel != nil {
		f.cancel()
	}
	return faucet.WalletChallengeResponse{ID: "unexpected-success", Message: "not-signable"}, nil
}
func (f *walletIgnoringCancellation5494) SubmitTokenRegistration(context.Context, faucet.TokenRegistrationRequest) (domain.FaucetTokenRegistration, error) {
	f.registrationCalls++
	if f.cancel != nil {
		f.cancel()
	}
	return domain.FaucetTokenRegistration{ID: "unexpected-success"}, nil
}
func TestWallet5494CanceledTransportCannotAdvertiseSuccess(t *testing.T) {
	for _, tc := range []struct {
		name, path, payload string
		registration        bool
	}{
		{"challenge", "/api/v1/wallet/challenge", `{"address":"0x1111111111111111111111111111111111111111"}`, false},
		{"registration", "/api/v1/wallet/tokens/register", `{"owner_address":"0x1111111111111111111111111111111111111111","token_id":"test5494","symbol":"T5494","name":"Registration","type":"erc20","address":"0x2222222222222222222222222222222222222222","decimals":18,"amount_wei":"1"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invoke := func(cancelDuring bool) (int, string, int) {
				t.Helper()
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				service := &walletIgnoringCancellation5494{}
				if cancelDuring {
					service.cancel = cancel
				} else {
					cancel()
				}
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.payload)).WithContext(ctx)
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				NewHandler(Dependencies{ReadService: service}).ServeHTTP(rec, req)
				calls := service.challengeCalls + service.registrationCalls
				return rec.Code, rec.Body.String(), calls
			}
			code, body, calls := invoke(false)
			if code != http.StatusServiceUnavailable || calls != 0 || strings.Contains(body, "unexpected-success") {
				t.Fatalf("pre-cancel: status=%d calls=%d body=%s", code, calls, body)
			}
			code, body, calls = invoke(true)
			if code != http.StatusServiceUnavailable || calls != 1 || strings.Contains(body, "unexpected-success") {
				t.Fatalf("during-backend-cancel: status=%d calls=%d body=%s", code, calls, body)
			}
		})
	}
}

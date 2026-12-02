package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type walletChallengeFault5492 struct {
	faucet.ReadService
	err error
}

func (f walletChallengeFault5492) CreateWalletChallenge(context.Context, faucet.WalletChallengeRequest) (faucet.WalletChallengeResponse, error) {
	return faucet.WalletChallengeResponse{}, f.err
}

func TestWalletChallenge5492BackendFailureIsRetryable503(t *testing.T) {
	const payload = `{"address":"0x1111111111111111111111111111111111111111"}`
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"database-unavailable", errors.New("sqlite /private/secret.db disk I/O failure")},
		{"canceled", context.Canceled},
		{"deadline", context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/challenge", strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handleWalletChallenge(walletChallengeFault5492{err: tc.err}, nil)(rec, req)
			output := rec.Body.String()
			if rec.Code != http.StatusServiceUnavailable || !strings.Contains(output, "wallet_challenge_unavailable") {
				t.Fatalf("got %d %s; expected retryable 503", rec.Code, output)
			}
			if strings.Contains(output, "sqlite") || strings.Contains(output, "/private") || strings.Contains(output, "secret") {
				t.Fatalf("error leaked: %s", output)
			}
		})
	}
}

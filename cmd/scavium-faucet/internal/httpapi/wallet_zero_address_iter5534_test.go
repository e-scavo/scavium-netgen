package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type walletZeroAddressAdapter5534 struct {
	faucet.ReadService
	calls int
}

func (s *walletZeroAddressAdapter5534) CreateWalletChallenge(context.Context, faucet.WalletChallengeRequest) (faucet.WalletChallengeResponse, error) {
	s.calls++
	return faucet.WalletChallengeResponse{ID: "bad", Address: "0x0000000000000000000000000000000000000000"}, nil
}

func TestWallet5534RejectUnsignableZeroAddressBeforeAdapter(t *testing.T) {
	adapter := &walletZeroAddressAdapter5534{}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/challenge", strings.NewReader(`{"address":"0x0000000000000000000000000000000000000000"}`))
	request.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	handleWalletChallenge(adapter, nil)(out, request)
	if out.Code != http.StatusBadRequest || !strings.Contains(out.Body.String(), "invalid_address") || adapter.calls != 0 {
		t.Fatalf("zero address must fail before adapter; status=%d calls=%d body=%s", out.Code, adapter.calls, out.Body.String())
	}
}

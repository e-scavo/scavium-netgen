package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type zeroClaimAdapter5537 struct {
	faucet.ReadService
	calls int
}

func (s *zeroClaimAdapter5537) CreateClaim(context.Context, faucet.ClaimRequest) (faucet.ClaimResponse, error) {
	s.calls++
	return faucet.ClaimResponse{}, nil
}
func TestClaim5537ZeroRecipientRejectedBeforeClaimService(t *testing.T) {
	stub := &zeroClaimAdapter5537{}
	h := NewHandler(Dependencies{ReadService: stub})
	for _, tc := range []struct {
		name, address string
		want          int
		calls         int
	}{
		{"zero", "0x0000000000000000000000000000000000000000", http.StatusBadRequest, 0},
		{"valid", "0x1111111111111111111111111111111111111111", http.StatusAccepted, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"`+tc.address+`"}`))
			req.Header.Set("Content-Type", "application/json")
			out := httptest.NewRecorder()
			h.ServeHTTP(out, req)
			if out.Code != tc.want || stub.calls != tc.calls {
				t.Fatalf("got HTTP %d calls %d; want HTTP %d calls %d; body=%s", out.Code, stub.calls, tc.want, tc.calls, out.Body.String())
			}
			if tc.want == http.StatusBadRequest && !strings.Contains(out.Body.String(), "invalid_address") {
				t.Fatalf("zero address rejection is not public invalid_address: %s", out.Body.String())
			}
		})
	}
}

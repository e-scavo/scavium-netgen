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
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type proofCounter3936 struct {
	faucet.ReadService
	calls int
}

func (p *proofCounter3936) VerifyWalletProof(_ context.Context, _ common.Address, _, _ string) error {
	p.calls++
	return errors.New("test proof rejected")
}

func TestOwnerCampaign3936DisableIdentityDoesNotConsumeProof(t *testing.T) {
	svc := admin.NewInMemoryAdminService()
	proof := &proofCounter3936{}
	owner := "0x52908400098527886E0F7030069857D2E4169EE7"
	for _, tc := range []struct {
		id     string
		status int
		calls  int
	}{
		{"different", http.StatusBadRequest, 0},
		{"camp", http.StatusUnauthorized, 1},
		{"", http.StatusUnauthorized, 2},
	} {
		payload := `{"owner_address":"` + owner + `","id":"` + tc.id + `","wallet_challenge_id":"challenge","wallet_signature":"signature"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns/camp/disable", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaignDispatch(proof, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		if rec.Code != tc.status || proof.calls != tc.calls {
			t.Fatalf("id=%q status=%d calls=%d body=%s", tc.id, rec.Code, proof.calls, rec.Body.String())
		}
	}
}

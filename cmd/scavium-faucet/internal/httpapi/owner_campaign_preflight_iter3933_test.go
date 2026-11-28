package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestOwnerCampaign3933InvalidMutationBeforeWalletProof(t *testing.T) {
	svc := admin.NewInMemoryAdminService()
	owner := "0x52908400098527886E0F7030069857D2E4169EE7"
	cases := []struct{ method, path, payload string }{
		{http.MethodPost, "/api/v1/wallet/campaigns", `{"owner_address":"` + owner + `","id":"camp","name":"name","token_id":"token","scope":"public","budget_wei":"-1"}`},
		{http.MethodPut, "/api/v1/wallet/campaigns/camp", `{"owner_address":"` + owner + `","name":"name","token_id":"token","scope":"public","budget_wei":"invalid"}`},
		{http.MethodPut, "/api/v1/wallet/campaigns/camp", `{"owner_address":"` + owner + `","name":"name","token_id":"token","scope":"public","starts_at":"2026-11-29T00:00:00Z","ends_at":"2026-11-28T00:00:00Z"}`},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.payload))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		if tc.method == http.MethodPost {
			handleWalletOwnerCampaigns(nil, svc, "", nil)(res, req)
		} else {
			handleWalletOwnerCampaignDispatch(nil, svc, "", nil, "/api/v1/wallet/campaigns/")(res, req)
		}
		if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "invalid_campaign") {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, res.Code, res.Body.String())
		}
	}
}

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// A contradictory disable request must fail before consuming a one-use proof.
func TestOwnerCampaign3935DisableRejectsContradictoryBodyID(t *testing.T) {
	svc := admin.NewInMemoryAdminService()
	owner := "0x52908400098527886E0F7030069857D2E4169EE7"
	for _, bodyID := range []string{"other", " camp", "camp "} {
		payload := `{"owner_address":"` + owner + `","id":"` + bodyID + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns/camp/disable", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handleWalletOwnerCampaignDispatch(nil, svc, "", nil, "/api/v1/wallet/campaigns/")(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_campaign_id") {
			t.Fatalf("bodyID=%q status=%d body=%s", bodyID, rec.Code, rec.Body.String())
		}
	}
}

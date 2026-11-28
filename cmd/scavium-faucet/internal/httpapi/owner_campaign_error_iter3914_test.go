package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOwnerCampaign3914MutationErrorsDoNotDiscloseBackendDetails(t *testing.T) {
	for _, tc := range []struct{ code, message string }{
		{"owner_campaign_create_failed", "owner campaign create failed"},
		{"owner_campaign_update_failed", "owner campaign update failed"},
		{"owner_campaign_disable_failed", "owner campaign disable failed"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/campaigns", nil)
			res := httptest.NewRecorder()
			writeOwnerCampaignMutationError(res, req, tc.code, tc.message)
			if res.Code != http.StatusBadRequest {
				t.Fatalf("status=%d", res.Code)
			}
			body := res.Body.String()
			if !strings.Contains(body, tc.code) {
				t.Fatalf("missing stable code: %s", body)
			}
			for _, secret := range []string{"reason", "sqlite", "owner_address", "token_id", "campaign_id", "membership"} {
				if strings.Contains(strings.ToLower(body), secret) {
					t.Fatalf("leaked %q in %s", secret, body)
				}
			}
		})
	}
}

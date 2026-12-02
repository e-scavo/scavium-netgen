package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestOwnerCampaign4113VersionConflictHTTP409(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"stale", fmtWrap4113(sqlite.ErrCampaignVersionConflict), http.StatusConflict, "campaign_version_conflict"},
		{"request-key", fmtWrap4113(sqlite.ErrCampaignRequestKeyConflict), http.StatusConflict, "campaign_request_key_conflict"},
		{"storage", errors.New("sqlite secret owner_address"), http.StatusServiceUnavailable, "owner_campaigns_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/api/v1/wallet/campaigns/example", nil)
			res := httptest.NewRecorder()
			writeOwnerCampaignUpdateError(res, req, tc.err)
			if res.Code != tc.status {
				t.Fatalf("status=%d want=%d", res.Code, tc.status)
			}
			body := res.Body.String()
			if !strings.Contains(body, tc.code) {
				t.Fatalf("body=%s", body)
			}
			if strings.Contains(body, "owner_address") || strings.Contains(body, "sqlite secret") {
				t.Fatalf("leaked backend: %s", body)
			}
		})
	}
}
func fmtWrap4113(err error) error { return errors.Join(errors.New("wrapped"), err) }

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClaim3712HTTPRejectsNoncanonicalIdentity(t *testing.T) {
	for _, tc := range []struct{ name, field string }{
		{"token", `"token_id":" native"`},
		{"campaign", `"campaign_id":"campaign "`},
		{"invitation", `"invitation_code":" CODE"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"address":"0x52908400098527886E0F7030069857D2E4169EE7",` + tc.field + `}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			NewHandler(Dependencies{ReadService: testClaimService()}).ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

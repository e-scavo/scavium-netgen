package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

func TestCampaignCompatibility6572_1PrivacySafeCorrelation(t *testing.T) {
	log := func(path string, status int) map[string]any {
		t.Helper()
		var buf bytes.Buffer
		h := RequestLoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }), observability.NewLogger(&buf), "")
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		if strings.Contains(buf.String(), "private-campaign") || strings.Contains(buf.String(), "token-example") || strings.Contains(buf.String(), "unrelated-secret") {
			t.Fatalf("query leaked: %s", buf.String())
		}
		var fields map[string]any
		if err := json.Unmarshal(buf.Bytes(), &fields); err != nil {
			t.Fatal(err)
		}
		return fields
	}
	const query = "?token_id=token-example&campaign_id=private-campaign&ignored=unrelated-secret"
	a := log("/api/v1/campaigns/compatibility"+query, 404)
	b := log("/api/v1/faucet/campaigns/compatibility"+query, 200)
	c := log("/api/v1/campaigns/compatibility?token_id=token-other&campaign_id=private-campaign", 503)
	x, ok := a["campaign_pair_sha256"].(string)
	if !ok || len(x) != 64 || x != b["campaign_pair_sha256"] || x == c["campaign_pair_sha256"] || a["campaign_compatibility_result"] != "pair_not_found" || b["campaign_compatibility_result"] != "pair_found" || c["campaign_compatibility_result"] != "unavailable" {
		t.Fatalf("correlation fields %+v %+v %+v", a, b, c)
	}
	for _, path := range []string{"/health" + query, "/api/v1/campaigns/compatibility" + query + "&token_id=duplicate", "/api/v1/campaigns/compatibility?token_id=%20&campaign_id=private-campaign"} {
		if fields := log(path, 404); fields["campaign_pair_sha256"] != nil {
			t.Fatalf("invalid/other route logged %+v", fields)
		}
	}
}

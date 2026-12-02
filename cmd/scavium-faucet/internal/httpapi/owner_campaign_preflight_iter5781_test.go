package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// A keyed owner mutation must not consume a one-use signed wallet challenge
// if the selected admin adapter cannot perform that keyed operation at all.
func TestIter5781KeyedOwnerDisableUnavailableDoesNotConsumeWalletProof(t *testing.T) {
	service := &ownerFaultService5500{err: errors.New("unavailable")}
	proof := &proofFault5500{}
	body := strings.TrimSuffix(ownerPayload5500, "}") + `,"request_key":"owner-key5781"}`
	rec := sendOwner5500(t, proof, service, http.MethodPost, "/api/v1/wallet/campaigns/campaign5500/disable", body, nil)
	if rec.Code != http.StatusServiceUnavailable || proof.calls != 0 || service.calls != 0 || !strings.Contains(rec.Body.String(), "owner_campaign_key_unavailable") {
		t.Fatalf("status=%d proof=%d admin=%d body=%s", rec.Code, proof.calls, service.calls, rec.Body.String())
	}
}

// The built-in in-memory administrator has no durable replay or CAS contract.
// A signed proof must remain usable when the selected operation cannot execute.
func TestIter5783OwnerCampaignUnsupportedFallbackCapabilitiesDoNotBurnProof(t *testing.T) {
	service := admin.NewInMemoryAdminService()
	for _, tc := range []struct{ name, method, path, extra string }{
		{"keyed-create", http.MethodPost, "/api/v1/wallet/campaigns", `,"request_key":"owner-key5783"`},
		{"keyed-update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", `,"request_key":"owner-key5783","expected_updated_at":"2026-12-01T10:00:00Z"`},
		{"versioned-update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", `,"expected_updated_at":"2026-12-01T10:00:00Z"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			proof := &proofFault5500{}
			body := strings.TrimSuffix(ownerPayload5500, "}") + tc.extra + "}"
			rec := sendOwner5500(t, proof, service, tc.method, tc.path, body, nil)
			if rec.Code != http.StatusServiceUnavailable || proof.calls != 0 {
				t.Fatalf("status=%d proof=%d body=%s", rec.Code, proof.calls, rec.Body.String())
			}
		})
	}
}

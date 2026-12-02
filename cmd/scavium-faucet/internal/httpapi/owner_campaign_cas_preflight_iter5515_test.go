package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// Invalid optimistic-write preconditions must fail before one-time proof use.
// A create has no previous version; a keyed update must include a valid CAS.
func TestOwnerCampaign5515VersionPreflightDoesNotConsumeProof(t *testing.T) {
	for _, tc := range []struct{ name, method, path, fields string }{
		{"create-version", http.MethodPost, "/api/v1/wallet/campaigns", `,"expected_updated_at":"2026-11-30T12:00:00Z"`},
		{"update-key-without-version", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", `,"request_key":"valid-5515"`},
		{"update-malformed-version", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", `,"expected_updated_at":"invalid"`},
		{"update-blank-version", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", `,"expected_updated_at":" ","request_key":"valid-5515"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.TrimSuffix(ownerPayload5500, "}") + tc.fields + "}"
			svc := &ownerFaultService5500{err: errors.New("sqlite secret")}
			proof := &proofFault5500{}
			r := sendOwner5500(t, proof, svc, tc.method, tc.path, body, nil)
			if r.Code != http.StatusBadRequest || proof.calls != 0 || svc.calls != 0 {
				t.Fatalf("HTTP=%d proof=%d service=%d body=%s", r.Code, proof.calls, svc.calls, r.Body)
			}
		})
	}
	for _, tc := range []struct{ name, fields string }{
		{"without-cas", ""},
		{"with-cas", `,"expected_updated_at":"2026-11-30T12:00:00Z"`},
		{"with-key-cas", `,"request_key":"valid5515","expected_updated_at":"2026-11-30T12:00:00Z"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.TrimSuffix(ownerPayload5500, "}") + tc.fields + "}"
			svc := &ownerFaultService5500{err: errors.New("sqlite secret")}
			proof := &proofFault5500{}
			r := sendOwner5500(t, proof, svc, http.MethodPut, "/api/v1/wallet/campaigns/campaign5500", body, nil)
			if r.Code != http.StatusServiceUnavailable || proof.calls != 1 || svc.calls != 1 {
				t.Fatalf("HTTP=%d proof=%d service=%d body=%s", r.Code, proof.calls, svc.calls, r.Body)
			}
		})
	}
}

package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// A disable operation has no CAS semantics. A caller-supplied version must not
// be silently dropped, especially after using a single-use wallet signature.
func TestOwnerCampaign5516DisableRejectsUnsupportedCASBeforeProof(t *testing.T) {
	for _, tc := range []struct {
		name, extra string
		wantStatus  int
		wantProof   int
	}{
		{"version", `,"expected_updated_at":"2026-11-30T12:00:00Z"`, http.StatusBadRequest, 0},
		{"blank-version", `,"expected_updated_at":" "`, http.StatusBadRequest, 0},
		{"version-with-key", `,"request_key":"replay5516","expected_updated_at":"2026-11-30T12:00:00Z"`, http.StatusBadRequest, 0},
		{"no-version", "", http.StatusServiceUnavailable, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.TrimSuffix(ownerPayload5500, "}") + tc.extra + "}"
			svc := &keyedOwnerFault5512{&ownerFaultService5500{err: errors.New("sqlite secret")}}
			proof := &proofFault5500{}
			r := sendOwner5500(t, proof, svc, http.MethodPost, "/api/v1/wallet/campaigns/campaign5500/disable", body, nil)
			if r.Code != tc.wantStatus || proof.calls != tc.wantProof || svc.calls != tc.wantProof {
				t.Fatalf("HTTP=%d proof=%d service=%d body=%s", r.Code, proof.calls, svc.calls, r.Body)
			}
		})
	}
}

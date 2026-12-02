package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"net/http"
	"strings"
	"testing"
)

// Invalid durable keys must be rejected before the one-time wallet proof is
// consumed. HTTP, admin and SQLite must accept precisely the same byte policy.
type keyedOwnerFault5512 struct{ *ownerFaultService5500 }

func (s *keyedOwnerFault5512) DisableOwnerCampaignKey(context.Context, common.Address, string, string, string) error {
	return s.fail()
}

func TestOwnerCampaign5512InvalidReplayKeyRejectedBeforeWalletProof(t *testing.T) {
	routes := []struct{ name, method, path string }{
		{"create", http.MethodPost, "/api/v1/wallet/campaigns"},
		{"update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5500"},
		{"disable", http.MethodPost, "/api/v1/wallet/campaigns/campaign5500/disable"},
	}
	keys := []string{"bad,key", "bad key", " leading", "trailing ", "unicode-\u00e9", "bad\nkey", strings.Repeat("a", 129)}
	for _, route := range routes {
		for _, key := range keys {
			t.Run(route.name+"/"+key, func(t *testing.T) {
				encoded, _ := json.Marshal(key)
				body := strings.TrimSuffix(ownerPayload5500, "}") + `,"request_key":` + string(encoded) + `}`
				svc := &keyedOwnerFault5512{&ownerFaultService5500{err: errors.New("sqlite secret")}}
				proof := &proofFault5500{}
				response := sendOwner5500(t, proof, svc, route.method, route.path, body, nil)
				if response.Code != http.StatusBadRequest || proof.calls != 0 || svc.calls != 0 {
					t.Fatalf("key=%q HTTP=%d proof=%d service=%d body=%s", key, response.Code, proof.calls, svc.calls, response.Body.String())
				}
			})
		}
		t.Run(route.name+"/valid", func(t *testing.T) {
			fields := `,"request_key":"valid-Key_1"`
			if route.name == "update" {
				fields += `,"expected_updated_at":"2026-11-30T12:00:00Z"`
			}
			body := strings.TrimSuffix(ownerPayload5500, "}") + fields + `}`
			svc := &keyedOwnerFault5512{&ownerFaultService5500{err: errors.New("sqlite secret")}}
			proof := &proofFault5500{}
			response := sendOwner5500(t, proof, svc, route.method, route.path, body, nil)
			if response.Code != http.StatusServiceUnavailable || proof.calls != 1 || svc.calls != 1 {
				t.Fatalf("valid key HTTP=%d proof=%d service=%d body=%s", response.Code, proof.calls, svc.calls, response.Body.String())
			}
		})
	}
}

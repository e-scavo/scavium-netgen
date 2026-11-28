package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestOwnerCampaign3923ProofQueryRejectsAmbiguity(t *testing.T) {
	base := "/api/v1/wallet/campaigns?owner_address=0x0000000000000000000000000000000000000001&wallet_challenge_id=abc&wallet_signature=0x123"
	for _, tc := range []struct {
		name, suffix string
		valid        bool
	}{
		{"valid", "", true},
		{"duplicate owner", "&owner_address=0x0000000000000000000000000000000000000002", false},
		{"duplicate challenge", "&wallet_challenge_id=def", false},
		{"duplicate signature", "&wallet_signature=0x456", false},
		{"empty owner", "&owner_address=", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owner, challenge, sig, err := ownerCampaignProofQuery3923(httptest.NewRequest("GET", base+tc.suffix, nil))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
			if tc.valid && (owner == "" || challenge != "abc" || sig != "0x123") {
				t.Fatalf("unexpected values %q %q %q", owner, challenge, sig)
			}
		})
	}
	for _, key := range []string{"owner_address", "wallet_challenge_id", "wallet_signature"} {
		req := httptest.NewRequest("GET", base, nil)
		q := req.URL.Query()
		q.Del(key)
		req.URL.RawQuery = q.Encode()
		if _, _, _, err := ownerCampaignProofQuery3923(req); err == nil {
			t.Fatalf("missing %s accepted", key)
		}
	}
}

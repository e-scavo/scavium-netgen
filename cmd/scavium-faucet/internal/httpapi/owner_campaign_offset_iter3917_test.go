package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestOwnerCampaign3917OffsetValidation(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		want    int
		invalid bool
	}{
		{"", 0, false}, {"0", 0, false}, {"2", 2, false},
		{"999", 999, false}, {"-1", 0, true}, {"nope", 0, true},
		{"999999999999999999999999999999", 0, true},
	} {
		req := httptest.NewRequest("GET", "/api/v1/wallet/campaigns?offset="+tc.raw, nil)
		got, err := ownerCampaignOffset3917(req)
		if (err != nil) != tc.invalid || (!tc.invalid && got != tc.want) {
			t.Errorf("offset %q got %d err %v", tc.raw, got, err)
		}
	}
}

func TestOwnerCampaign3921DuplicateOffsetRejected(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v1/wallet/campaigns?offset=0&offset=2", nil)
	if _, err := ownerCampaignOffset3917(req); err == nil {
		t.Fatal("duplicate offset must be rejected")
	}
}

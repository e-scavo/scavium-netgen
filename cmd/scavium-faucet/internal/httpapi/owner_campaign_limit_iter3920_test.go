package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestOwnerCampaign3920StrictLimit(t *testing.T) {
	for _, tc := range []struct {
		query   string
		want    int
		invalid bool
	}{
		{"", 100, false}, {"?limit=1", 1, false}, {"?limit=100", 100, false},
		{"?limit=0", 0, true}, {"?limit=-1", 0, true}, {"?limit=bad", 0, true},
		{"?limit=", 0, true}, {"?limit=999999999999999999999", 0, true},
		{"?limit=1&limit=2", 0, true},
	} {
		req := httptest.NewRequest("GET", "/api/v1/wallet/campaigns"+tc.query, nil)
		got, err := ownerCampaignLimit3920(req)
		if (err != nil) != tc.invalid || (!tc.invalid && got != tc.want) {
			t.Errorf("%q got=%d err=%v", tc.query, got, err)
		}
	}
}

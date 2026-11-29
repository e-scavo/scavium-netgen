package admin

import "testing"

func TestOwnerCampaign4147RequestKeyPreflight(t *testing.T) {
	base := CampaignRequest{ID: "campaign4147", Name: "campaign", TokenID: "token", Scope: "public", Enabled: true, ExpectedUpdatedAt: "2026-11-28T12:00:00Z"}
	for _, tc := range []struct {
		name, key, version string
		valid              bool
	}{
		{"valid", "key-4147", base.ExpectedUpdatedAt, true},
		{"blank", "  ", base.ExpectedUpdatedAt, false},
		{"missing-version-on-create", "key-4147", "", true},
		{"too-long", string(make([]byte, 129)), base.ExpectedUpdatedAt, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := base
			req.RequestKey = tc.key
			req.ExpectedUpdatedAt = tc.version
			err := ValidateOwnerCampaignRequest3932(req)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
}

package admin

import (
	"testing"
	"time"
)

func TestOwnerCampaign4135VersionPreflight(t *testing.T) {
	req := CampaignRequest{ID: "campaign4135", Name: "campaign", TokenID: "token4135", Scope: "public", Enabled: true}
	for _, tc := range []struct {
		name, version string
		valid         bool
	}{
		{"legacy", "", true},
		{"utc", time.Now().UTC().Format(time.RFC3339Nano), true},
		{"offset", "2026-11-28T10:00:00+02:00", true},
		{"invalid", "not-a-date", false},
		{"blank-precondition", "   ", false},
		{"tab-precondition", "\t", false},
		{"invalid-month", "2026-99-28T10:00:00Z", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req.ExpectedUpdatedAt = tc.version
			err := ValidateOwnerCampaignRequest3932(req)
			if (err == nil) != tc.valid {
				t.Fatalf("version=%q err=%v", tc.version, err)
			}
		})
	}
}

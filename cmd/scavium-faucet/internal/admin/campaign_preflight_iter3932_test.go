package admin

import "testing"

func TestCampaign3932PreflightMirrorsCampaignParser(t *testing.T) {
	base := CampaignRequest{ID: "camp", Name: "Campaign", TokenID: "token", Scope: "public", BudgetWei: "100"}
	if err := ValidateOwnerCampaignRequest3932(base); err != nil {
		t.Fatalf("valid: %v", err)
	}
	for _, tc := range []struct {
		name string
		edit func(*CampaignRequest)
	}{
		{"negative budget", func(r *CampaignRequest) { r.BudgetWei = "-1" }},
		{"invalid budget", func(r *CampaignRequest) { r.BudgetWei = "abc" }},
		{"missing name", func(r *CampaignRequest) { r.Name = "" }},
		{"invalid scope", func(r *CampaignRequest) { r.Scope = "invalid" }},
		{"bad date", func(r *CampaignRequest) { r.StartsAt = "yesterday" }},
		{"inverted dates", func(r *CampaignRequest) { r.StartsAt = "2026-11-29T00:00:00Z"; r.EndsAt = "2026-11-28T00:00:00Z" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := base
			tc.edit(&r)
			if err := ValidateOwnerCampaignRequest3932(r); err == nil {
				t.Fatal("accepted invalid campaign")
			}
		})
	}
}

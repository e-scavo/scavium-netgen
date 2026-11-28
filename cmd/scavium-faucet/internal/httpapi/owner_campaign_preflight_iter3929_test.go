package httpapi

import "testing"

func TestOwnerCampaign3929UpdateIdentityPreflight(t *testing.T) {
	for _, tc := range []struct {
		path, body string
		valid      bool
	}{
		{"campaign-1", "", true}, {"campaign-1", "campaign-1", true},
		{"campaign-1", "campaign-2", false}, {"campaign-1", " campaign-1", false},
		{" campaign-1", "campaign-1", false}, {"", "", false},
	} {
		err := ownerCampaignUpdateID3929(tc.path, tc.body)
		if (err == nil) != tc.valid {
			t.Errorf("path=%q body=%q err=%v", tc.path, tc.body, err)
		}
	}
}

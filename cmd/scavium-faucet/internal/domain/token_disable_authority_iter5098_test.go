package domain

import "testing"

func TestTokenDisable5098VerifiedAuthorityPolicy(t *testing.T) {
	for _, tc := range []struct {
		status TokenRegistrationStatus
		reason string
		want   bool
	}{
		{TokenRegistrationApproved, TokenDisableVerifiedOwnerReason, true},
		{TokenRegistrationApproved, TokenDisableVerifiedRoleReason, true},
		{TokenRegistrationApproved, "legacy_import", false},
		{TokenRegistrationStatus("pending"), TokenDisableVerifiedOwnerReason, false},
		{TokenRegistrationStatus("rejected"), TokenDisableVerifiedRoleReason, false},
		{TokenRegistrationApproved, "verified_owner_onchain ", false},
	} {
		if got := TokenDisableHasVerifiedAuthority(tc.status, tc.reason); got != tc.want {
			t.Fatalf("status=%q reason=%q got=%v want=%v", tc.status, tc.reason, got, tc.want)
		}
	}
}

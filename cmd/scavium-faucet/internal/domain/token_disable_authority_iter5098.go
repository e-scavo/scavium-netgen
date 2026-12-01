package domain

// Verified token registration reasons are authority evidence, not free-form
// administrative comments. Keep the SQLite and in-memory fences aligned.
const (
	TokenDisableVerifiedOwnerReason = "verified_owner_onchain"
	TokenDisableVerifiedRoleReason  = "verified_role_onchain"
)

// TokenDisableHasVerifiedAuthority is the shared rule for an approved on-chain
// verification. Pending, rejected and legacy approvals do not establish this
// specific authority fence.
func TokenDisableHasVerifiedAuthority(status TokenRegistrationStatus, reason string) bool {
	return status == TokenRegistrationApproved && (reason == TokenDisableVerifiedOwnerReason || reason == TokenDisableVerifiedRoleReason)
}

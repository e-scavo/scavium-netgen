package config

const (
	EnvClaimAdmissionPolicy6567   = "SCAVIUM_FAUCET_CLAIM_ADMISSION_POLICY"
	ClaimAdmissionCaptcha6567     = "captcha"
	ClaimAdmissionWalletProof6567 = "captcha_or_wallet_proof"
)

// Empty remains the backwards-compatible zero value for direct constructors.
// Unknown values must never enable a new admission capability.
func ValidClaimAdmissionPolicy6567(policy string) bool {
	return policy == "" || policy == ClaimAdmissionCaptcha6567 || policy == ClaimAdmissionWalletProof6567
}

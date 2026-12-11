package faucet

import (
	"context"
	"errors"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

const ClaimAdmissionWalletProof6567 = "wallet_proof"

// Additive public configuration. This authenticates control of the recipient's
// key; it does not attest a platform, official application or human identity.
type ClaimAdmissionConfig6567 struct {
	Version                       string `json:"version"`
	Policy                        string `json:"policy"`
	DefaultMode                   string `json:"default_mode"`
	SignedAPIEnabled              bool   `json:"signed_api_enabled"`
	SignedAPIMode                 string `json:"signed_api_mode"`
	SignedAPIRequiresWalletProof  bool   `json:"signed_api_requires_wallet_proof"`
	WebCaptchaRequired            bool   `json:"web_captcha_required"`
	BrowserRequestsMustUseCaptcha bool   `json:"browser_requests_must_use_captcha"`
	PlatformAttested              bool   `json:"platform_attested"`
}

func claimAdmissionConfig6567(cfg config.Config, capable bool) ClaimAdmissionConfig6567 {
	policy := cfg.ClaimAdmissionPolicy
	if policy == "" {
		policy = config.ClaimAdmissionCaptcha6567
	}
	provider := strings.ToLower(strings.TrimSpace(cfg.CaptchaProvider))
	return ClaimAdmissionConfig6567{
		Version: "6567", Policy: policy, DefaultMode: config.ClaimAdmissionCaptcha6567,
		SignedAPIEnabled: capable && policy == config.ClaimAdmissionWalletProof6567,
		SignedAPIMode:    ClaimAdmissionWalletProof6567, SignedAPIRequiresWalletProof: true,
		WebCaptchaRequired:            provider != "" && provider != "disabled",
		BrowserRequestsMustUseCaptcha: true, PlatformAttested: false,
	}
}

func ValidClaimAdmissionMode6567(mode string) bool {
	return mode == "" || mode == config.ClaimAdmissionCaptcha6567 || mode == ClaimAdmissionWalletProof6567
}

func validateClaimAdmission6567(cfg config.Config, req ClaimRequest, capable bool) error {
	if !config.ValidClaimAdmissionPolicy6567(cfg.ClaimAdmissionPolicy) {
		return claimError(ErrFaucetUnavailable, "invalid_claim_admission_policy")
	}
	if !ValidClaimAdmissionMode6567(req.AdmissionMode) {
		return claimError(ErrClaimRejected, "invalid_claim_admission_mode")
	}
	if req.AdmissionMode != ClaimAdmissionWalletProof6567 {
		return nil
	}
	if cfg.ClaimAdmissionPolicy != config.ClaimAdmissionWalletProof6567 {
		return claimError(ErrClaimRejected, "wallet_proof_admission_disabled")
	}
	// This is an extra restriction, never a grant based on absent headers.
	// A native proxy can strip headers; genuine platform attestation is deferred.
	if req.BrowserRequest {
		return claimError(ErrClaimRejected, "captcha_required_for_browser")
	}
	if !capable {
		return claimError(ErrFaucetUnavailable, "wallet_proof_admission_unavailable")
	}
	return nil
}

func (s *PersistentReadService) signedClaimCapability6567() bool {
	_, atomic := s.claims.(atomicWalletClaimStore)
	_, proof := s.claims.(walletChallengeStore)
	return atomic && proof
}

// Only this gate may waive CAPTCHA. Preverification is deliberately read-only:
// all anti-abuse/campaign/accounting checks still run, and the final writer
// consumes the challenge atomically with the claim and reservations. The later
// proof check and transaction-time expiry/reuse checks are kept unchanged.
func (s *PersistentReadService) verifyClaimAdmission6567(ctx context.Context, req ClaimRequest) error {
	if err := validateClaimAdmission6567(s.cfg, req, s.signedClaimCapability6567()); err != nil {
		return err
	}
	if req.AdmissionMode != ClaimAdmissionWalletProof6567 {
		return s.verifyCaptcha(ctx, req)
	}
	if strings.TrimSpace(req.WalletChallengeID) == "" || strings.TrimSpace(req.WalletSignature) == "" {
		return claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	started := time.Now()
	challengeID, err := s.verifyClaimWalletProof(ctx, req)
	observeClaimStage6488(ctx, "wallet_proof", started, err)
	if err != nil {
		if errors.Is(err, ErrClaimRejected) {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return claimError(ErrFaucetUnavailable, "wallet_proof_admission_unavailable")
	}
	if challengeID == "" {
		return claimError(ErrClaimRejected, "wallet_proof_incomplete")
	}
	return nil
}

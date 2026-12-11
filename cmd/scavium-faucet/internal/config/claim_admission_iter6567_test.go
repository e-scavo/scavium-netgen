package config

import "testing"

func TestIter6567ClaimAdmissionConfig(t *testing.T) {
	for _, policy := range []string{"", "captcha", "captcha_or_wallet_proof"} {
		t.Run("accept_"+policy, func(t *testing.T) {
			cfg, err := FromEnv(func(k string) string {
				if k == EnvClaimAdmissionPolicy6567 {
					return policy
				}
				return ""
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			want := policy
			if want == "" {
				want = "captcha"
			}
			if cfg.ClaimAdmissionPolicy != want {
				t.Fatalf("policy=%q want %q", cfg.ClaimAdmissionPolicy, want)
			}
			// Opt-in never rewrites or disables the selected CAPTCHA provider.
			cfg.CaptchaProvider = "turnstile"
			cfg.CaptchaSiteKey = "fixture-public"
			cfg.CaptchaSecret = "fixture-secret"
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			if cfg.CaptchaProvider != "turnstile" {
				t.Fatal("CAPTCHA mutated")
			}
		})
	}
	for _, value := range []string{"true", "disabled", "native", "android", "wallet_proof", "CAPTCHA_OR_WALLET_PROOF", "future"} {
		t.Run("deny_"+value, func(t *testing.T) {
			cfg, err := FromEnv(func(k string) string {
				if k == EnvClaimAdmissionPolicy6567 {
					return value
				}
				return ""
			})
			if err == nil && cfg.Validate() == nil {
				t.Fatalf("unknown admission policy accepted: %q", value)
			}
		})
	}
}

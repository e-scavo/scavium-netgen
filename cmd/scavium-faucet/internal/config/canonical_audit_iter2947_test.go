package config

import "testing"

func TestCanonicalAudit2947ExplicitOptInAndBounds(t *testing.T) {
	cfg, err := FromEnv(func(string) string { return "" })
	if err != nil || cfg.CanonicalAuditEnabled || cfg.CanonicalAuditBatchSize != 20 {
		t.Fatalf("defaults: %+v %v", cfg, err)
	}
	cfg, err = FromEnv(func(k string) string {
		switch k {
		case EnvCanonicalAuditEnabled:
			return "true"
		case EnvCanonicalAuditBatchSize:
			return "37"
		case EnvDryRun:
			return "false"
		default:
			return ""
		}
	})
	if err != nil || !cfg.CanonicalAuditEnabled || cfg.CanonicalAuditBatchSize != 37 || cfg.Validate() != nil {
		t.Fatalf("opt-in: %+v %v", cfg, err)
	}
	for _, raw := range []string{"-1", "0", "1001", "broken"} {
		_, err := FromEnv(func(k string) string {
			if k == EnvCanonicalAuditBatchSize {
				return raw
			}
			return ""
		})
		if raw == "broken" && err == nil {
			t.Fatalf("accepted %q", raw)
		}
		if raw != "broken" {
			c, e := FromEnv(func(k string) string {
				if k == EnvCanonicalAuditBatchSize {
					return raw
				}
				return ""
			})
			if e == nil && c.Validate() == nil {
				t.Fatalf("accepted %q", raw)
			}
		}
	}
	cfg, err = FromEnv(func(k string) string {
		if k == EnvCanonicalAuditEnabled {
			return "true"
		}
		return ""
	})
	if err != nil || cfg.Validate() == nil {
		t.Fatalf("dry-run audit must be rejected: %v %v", cfg, err)
	}
}

package config

import (
	"strings"
	"testing"
)

func TestWorkerAuditFallback6399Configuration(t *testing.T) {
	from := func(kv map[string]string) (Config, error) { return FromEnv(func(k string) string { return kv[k] }) }
	defaultCfg, err := from(nil)
	if err != nil || defaultCfg.WorkerAuditReadFailoverEnabled {
		t.Fatalf("default flag: %v", err)
	}
	good := map[string]string{EnvDryRun: "false", EnvCanonicalAuditEnabled: "true", EnvWorkerAuditReadFailoverEnabled: "true", EnvRPCSecondaryURLs: "https://standby.example/rpc"}
	cfg, err := from(good)
	if err != nil || !cfg.WorkerAuditReadFailoverEnabled || cfg.Validate() != nil {
		t.Fatalf("valid config: %v / %v", err, cfg.Validate())
	}
	for _, tc := range []struct {
		name string
		kv   map[string]string
		want string
	}{
		{"dry-run", map[string]string{EnvCanonicalAuditEnabled: "true", EnvWorkerAuditReadFailoverEnabled: "true", EnvRPCSecondaryURLs: "https://standby.example/rpc"}, "canonical audit"},
		{"no-audit", map[string]string{EnvDryRun: "false", EnvWorkerAuditReadFailoverEnabled: "true", EnvRPCSecondaryURLs: "https://standby.example/rpc"}, "canonical audit"},
		{"no-standby", map[string]string{EnvDryRun: "false", EnvCanonicalAuditEnabled: "true", EnvWorkerAuditReadFailoverEnabled: "true"}, "secondary RPC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := from(tc.kv)
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("validation: %v", err)
			}
		})
	}
	if _, err := from(map[string]string{EnvWorkerAuditReadFailoverEnabled: "invalid"}); err == nil {
		t.Fatal("invalid flag accepted")
	}
}

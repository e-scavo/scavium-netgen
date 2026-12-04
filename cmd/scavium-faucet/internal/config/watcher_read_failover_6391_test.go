package config

import (
	"strings"
	"testing"
)

func TestWatcherReadFailover6391OptInAndConstraints(t *testing.T) {
	cfg, err := FromEnv(func(string) string { return "" })
	if err != nil || cfg.WatcherReadFailoverEnabled {
		t.Fatalf("default opt-in: %v %+v", err, cfg)
	}
	from := func(kv map[string]string) (Config, error) { return FromEnv(func(k string) string { return kv[k] }) }
	cfg, err = from(map[string]string{EnvDryRun: "false", EnvWatcherReadFailoverEnabled: "true", EnvRPCSecondaryURLs: "https://backup.example.org/rpc"})
	if err != nil || !cfg.WatcherReadFailoverEnabled || cfg.Validate() != nil {
		t.Fatalf("valid config %v / %v", err, cfg.Validate())
	}
	for _, tc := range []struct {
		name string
		kv   map[string]string
		part string
	}{
		{"dry-run", map[string]string{EnvWatcherReadFailoverEnabled: "true", EnvRPCSecondaryURLs: "https://backup.example.org/rpc"}, "live watcher"},
		{"no-standby", map[string]string{EnvDryRun: "false", EnvWatcherReadFailoverEnabled: "true"}, "secondary RPC"},
		{"disabled-watcher", map[string]string{EnvDryRun: "false", EnvWatcherEnabled: "false", EnvWatcherReadFailoverEnabled: "true", EnvRPCSecondaryURLs: "https://backup.example.org/rpc"}, "live watcher"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := from(tc.kv)
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), tc.part) {
				t.Fatalf("validation: %v", err)
			}
		})
	}
	if _, err := from(map[string]string{EnvWatcherReadFailoverEnabled: "not-bool"}); err == nil {
		t.Fatal("invalid bool accepted")
	}
}

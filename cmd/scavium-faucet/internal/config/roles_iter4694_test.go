package config

import "testing"

func TestAdmin4694RoleTokensFromEnvironment(t *testing.T) {
	env := map[string]string{EnvAdminToken: "root-4694", EnvAdminOperatorToken: " operator-4694 ", EnvAdminViewerToken: " viewer-4694 "}
	cfg, err := FromEnv(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AdminToken != "root-4694" || cfg.AdminOperatorToken != "operator-4694" || cfg.AdminViewerToken != "viewer-4694" {
		t.Fatalf("unexpected role token configuration")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

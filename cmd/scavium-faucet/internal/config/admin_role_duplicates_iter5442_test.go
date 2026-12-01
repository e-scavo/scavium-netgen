package config

import (
	"strings"
	"testing"
)

func TestAdminRoleCredentials5442RejectDuplicateAtStartup(t *testing.T) {
	for _, tc := range []struct {
		name   string
		update func(*Config)
	}{
		{"admin-operator", func(c *Config) { c.AdminToken = "shared"; c.AdminOperatorToken = "shared" }},
		{"admin-viewer", func(c *Config) { c.AdminToken = "shared"; c.AdminViewerToken = "shared" }},
		{"operator-viewer", func(c *Config) { c.AdminOperatorToken = "shared"; c.AdminViewerToken = "shared" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Defaults()
			tc.update(&c)
			err := c.Validate()
			if err == nil || !strings.Contains(err.Error(), "admin role credentials must be distinct") {
				t.Fatalf("duplicate credentials were not rejected: %v", err)
			}
		})
	}
	c := Defaults()
	c.AdminToken = "root"
	c.AdminOperatorToken = "ops"
	c.AdminViewerToken = "view"
	if err := c.Validate(); err != nil {
		t.Fatalf("three independent credentials rejected: %v", err)
	}
	c.AdminToken = ""
	if err := c.Validate(); err != nil {
		t.Fatalf("operator/viewer configuration rejected: %v", err)
	}
}

func TestAdminRoleCredentials5443FromEnvAndValidate(t *testing.T) {
	env := map[string]string{
		EnvAdminToken:         "   same-value   ",
		EnvAdminOperatorToken: "same-value",
		EnvAdminViewerToken:   "viewer-unique",
	}
	cfg, err := FromEnv(func(k string) string { return env[k] })
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	err = cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), EnvAdminToken) || !strings.Contains(err.Error(), EnvAdminOperatorToken) {
		t.Fatalf("normalized environment collision not diagnosed: %v", err)
	}
	env[EnvAdminOperatorToken] = "operator-unique"
	cfg, err = FromEnv(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid roles rejected: %v", err)
	}
}

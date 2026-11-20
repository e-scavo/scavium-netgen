package config

import "testing"

func TestExplicitEmptyTokensJSONRejected1275(t *testing.T) {
	for _, raw := range []string{"[]", "null"} {
		t.Run(raw, func(t *testing.T) {
			_, err := FromEnv(func(k string) string {
				if k == EnvTokensJSON {
					return raw
				}
				return ""
			})
			if err == nil {
				t.Fatalf("explicit %s must not silently enable legacy native token", raw)
			}
		})
	}
}

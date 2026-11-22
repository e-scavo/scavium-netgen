package config

import "testing"

// Iter1629: an RPC endpoint is an operator trust boundary. Reject URLs that
// could be interpreted differently by parsers or accidentally embed secrets.
func TestRPCURL1629RejectsAmbiguousEndpoints(t *testing.T) {
	invalid := []string{"localhost:8545", "ftp://node.example:8545", "http:///rpc", "http://user:secret@node.example", "https://node.example/rpc#fragment", "//node.example/rpc"}
	for _, endpoint := range invalid {
		t.Run(endpoint, func(t *testing.T) {
			cfg, err := FromEnv(func(k string) string {
				if k == EnvRPCURL {
					return endpoint
				}
				return ""
			})
			if err == nil {
				err = cfg.Validate()
			}
			if err == nil {
				t.Fatalf("accepted malformed primary RPC URL %q", endpoint)
			}
			cfg, err = FromEnv(func(k string) string {
				if k == EnvRPCSecondaryURLs {
					return endpoint
				}
				return ""
			})
			if err == nil {
				err = cfg.Validate()
			}
			if err == nil {
				t.Fatalf("accepted malformed secondary RPC URL %q", endpoint)
			}
		})
	}
	for _, endpoint := range []string{"http://127.0.0.1:8545", "https://node.example/rpc?key=abc"} {
		cfg, err := FromEnv(func(k string) string {
			if k == EnvRPCURL {
				return endpoint
			}
			return ""
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("rejected valid endpoint %q: %v", endpoint, err)
		}
	}
}

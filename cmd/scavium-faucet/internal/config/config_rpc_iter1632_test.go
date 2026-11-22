package config

import "testing"

// Iter1632: reject out-of-range ports for primary and fallback endpoints.
// URL parsing alone does not guarantee a dialable TCP endpoint.
func TestRPCURL1632RejectsInvalidTCPPorts(t *testing.T) {
	for _, endpoint := range []string{"http://node.example:0", "http://node.example:65536", "https://node.example:99999", "http://node.example:-1"} {
		t.Run(endpoint, func(t *testing.T) {
			if err := validateRPCURL(endpoint); err == nil {
				t.Fatalf("accepted invalid port %q", endpoint)
			}
		})
	}
	for _, endpoint := range []string{"http://node.example", "https://node.example:443", "http://[::1]:8545"} {
		if err := validateRPCURL(endpoint); err != nil {
			t.Fatalf("rejected valid endpoint %q: %v", endpoint, err)
		}
	}
}

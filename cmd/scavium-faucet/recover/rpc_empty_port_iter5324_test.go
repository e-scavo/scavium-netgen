package main

import "testing"

// A supplied but empty port is not equivalent to the transport's default.
func TestRecovery5324RejectExplicitEmptyRPCPort(t *testing.T) {
	for _, endpoint := range []string{
		"http://localhost:", "https://example.org:/rpc", "ws://[::1]:", "wss://[2001:db8::1]:/ws", "https://example.org:080/rpc", "http://localhost:+8545",
	} {
		if validRecoveryRPC5291(endpoint) {
			t.Errorf("accepted ambiguous endpoint %q", endpoint)
		}
	}
	for _, endpoint := range []string{
		"http://localhost", "https://example.org/rpc", "ws://[::1]", "wss://[2001:db8::1]:8546/ws", "http://localhost:1", "https://example.org:65535",
	} {
		if !validRecoveryRPC5291(endpoint) {
			t.Errorf("rejected valid endpoint %q", endpoint)
		}
	}
}

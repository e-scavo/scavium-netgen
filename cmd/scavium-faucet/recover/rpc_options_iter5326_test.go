package main

import (
	"strings"
	"testing"
)

// Invalid RPC targets must be rejected during option parsing, before either
// the existing SQLite file or the remote EVM endpoint is opened.
func TestRecovery5326InvalidRPCFailsBeforeExecution(t *testing.T) {
	for _, endpoint := range []string{"http://localhost:", "https://example.org:080/rpc", "http://localhost:+8545"} {
		args := []string{"--execute", "--db", "/does/not/exist.db", "--rpc", endpoint, "--owner", "operator5326", "--chain-id", "31337", "--genesis-hash", "0x" + strings.Repeat("a", 64), "--confirmations", "2", "--max-claims", "1"}
		if _, err := parseRecoveryOptions5268(args); err == nil {
			t.Errorf("invalid RPC endpoint accepted by command options: %q", endpoint)
		}
	}
}

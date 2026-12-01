package main

import (
	"strings"
	"testing"
)

func TestRecovery5328RejectsDuplicateFlagsBeforeIOMutation(t *testing.T) {
	base := validArgs5269("/tmp/faucet.sqlite", "http://127.0.0.1:8545")
	for _, extra := range [][]string{
		{"--db", "/tmp/alternate.sqlite"},
		{"-rpc=http://127.0.0.1:8546"},
		{"--execute=false"},
		{"-chain-id", "999"},
		{"--timeout=1s"},
		{"--max-claims", "999"},
	} {
		args := append(append([]string{}, base...), extra...)
		_, err := parseRecoveryOptions5268(args)
		if err == nil || !strings.Contains(err.Error(), "provided more than once") {
			t.Errorf("duplicate %q was accepted: %v", extra, err)
		}
	}
	if _, err := parseRecoveryOptions5268(base); err != nil {
		t.Fatalf("ordinary one-shot options rejected: %v", err)
	}
	equal := []string{"--execute=true", "--db=/tmp/faucet.sqlite", "--rpc=http://127.0.0.1:8545", "--owner=ops-1", "--genesis-hash=" + genesis5272.Hash().Hex(), "--chain-id=31337", "--confirmations=2", "--max-claims=3"}
	if _, err := parseRecoveryOptions5268(equal); err != nil {
		t.Fatalf("canonical equals-style options rejected: %v", err)
	}
}

// recoveryTestReplaceFlag5328 changes a scenario's option in place rather
// than relying on silently overriding duplicate command-line flags.
func recoveryTestReplaceFlag5328(t *testing.T, args []string, name, value string) []string {
	t.Helper()
	result := append([]string(nil), args...)
	for i := 0; i+1 < len(result); i++ {
		if result[i] == name {
			result[i+1] = value
			return result
		}
	}
	t.Fatalf("missing test option %s", name)
	return nil
}

package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum/rpc"
)

func TestRecoveryOwnerCanonical5290(t *testing.T) {
	for _, owner := range []string{"operator-1", "OPS_5290", "operator:eu-1", "A.b", strings.Repeat("a", 128)} {
		if !validRecoveryOwner5290(owner) {
			t.Errorf("valid owner rejected: %q", owner)
		}
	}
	for _, owner := range []string{"", ".hidden", "-operator", "_operator", " operator", "operator ", "ops\t1", "ops\n1", "ops/1", "ops\\1", "ops☃", strings.Repeat("a", 129)} {
		if validRecoveryOwner5290(owner) {
			t.Errorf("ambiguous owner accepted: %q", owner)
		}
	}
}

func TestRecoveryRPCTransport5291(t *testing.T) {
	for _, endpoint := range []string{"http://127.0.0.1:8545", "https://rpc.example.invalid/v1?key=abc", "ws://localhost:8546", "wss://rpc.example.invalid/ws"} {
		if !validRecoveryRPC5291(endpoint) {
			t.Errorf("valid RPC rejected: %q", endpoint)
		}
	}
	for _, endpoint := range []string{"", "localhost:8545", "/tmp/geth.ipc", "ipc:///tmp/geth.ipc", "file:///tmp/geth.ipc", "http://", "http:///missing-host", "http://user:password@localhost", "http://localhost/#fragment", "ftp://localhost", "http://localhost:badport"} {
		if validRecoveryRPC5291(endpoint) {
			t.Errorf("malformed RPC accepted: %q", endpoint)
		}
	}
}

func TestRecoveryOptionsRejectUnsafeOwnerAndRPC5292(t *testing.T) {
	base := validArgs5269("/tmp/faucet.sqlite", "http://127.0.0.1:8545")
	for _, tc := range []struct{ flag, value string }{
		{"--owner", " operator"}, {"--owner", "operator\n2"}, {"--owner", "óperator"},
		{"--rpc", "ipc:///tmp/geth.ipc"}, {"--rpc", "http://user:pass@localhost"}, {"--rpc", "http:///bad"},
	} {
		args := append(append([]string{}, base...), tc.flag, tc.value)
		if _, err := parseRecoveryOptions5268(args); err == nil {
			t.Errorf("unsafe %s=%q accepted", tc.flag, tc.value)
		}
	}
}

type failedRecoveryOutput5294 struct{}

func (failedRecoveryOutput5294) Write([]byte) (int, error) {
	return 0, errors.New("disconnected output")
}

func TestRecoveryNilOutput5293(t *testing.T) {
	// Must reject before touching a missing database or initiating an RPC dial.
	err := runRecovery5268(context.Background(), validArgs5269("/tmp/absent-5293.sqlite", "http://127.0.0.1:1"), nil)
	if err == nil || !strings.Contains(err.Error(), "output writer") {
		t.Fatalf("nil output: %v", err)
	}
}

func TestRecoverySuccessfulCommitButOutputFailure5294(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.sqlite")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", &recoveryChain5269{}); err != nil {
		t.Fatal(err)
	}
	endpoint := httptest.NewServer(server)
	defer endpoint.Close()
	err = runRecovery5268(context.Background(), validArgs5269(path, endpoint.URL), failedRecoveryOutput5294{})
	if err == nil || !strings.Contains(err.Error(), "recovery completed; summary output failed") || !strings.Contains(err.Error(), "disconnected output") {
		t.Fatalf("misleading result for committed recovery: %v", err)
	}
}

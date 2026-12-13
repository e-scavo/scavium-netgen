package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

type replacingRecoveryChain5282 struct {
	once    sync.Once
	swap    func() error
	swapErr error
}

func (r *replacingRecoveryChain5282) ChainId(context.Context) (string, error) { return "0x7a69", nil }
func (r *replacingRecoveryChain5282) GetBlockByNumber(_ context.Context, _ string, _ bool) (*types.Header, error) {
	r.once.Do(func() { r.swapErr = r.swap() })
	return genesis5272, r.swapErr
}
func TestRecovery5282RejectsDatabaseReplacementDuringRPC(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "faucet.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	replacement := filepath.Join(root, "replacement.sqlite")
	s, err = testfixture.Open(t, replacement)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(root, "original.sqlite")
	wire := &replacingRecoveryChain5282{swap: func() error {
		if err := os.Rename(path, backup); err != nil {
			return err
		}
		return os.Rename(replacement, path)
	}}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", wire); err != nil {
		t.Fatal(err)
	}
	endpoint := httptest.NewServer(server)
	defer endpoint.Close()
	var out bytes.Buffer
	err = runRecovery5268(context.Background(), validArgs5269(path, endpoint.URL), &out)
	if err == nil || !strings.Contains(err.Error(), "changed during RPC") {
		t.Fatalf("database swap accepted: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected success %q", out.String())
	}
	if _, err := os.Stat(backup); err != nil {
		t.Fatal(err)
	}
}

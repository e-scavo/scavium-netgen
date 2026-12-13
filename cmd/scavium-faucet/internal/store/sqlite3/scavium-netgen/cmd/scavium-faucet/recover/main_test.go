package main

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/rpc"
)

var genesis5272 = &types.Header{Number: big.NewInt(0), Difficulty: big.NewInt(0), GasLimit: 30000000}

type recoveryChain5269 struct{}

func (*recoveryChain5269) GetBlockByNumber(context.Context, string, bool) (*types.Header, error) {
	return genesis5272, nil
}

func (*recoveryChain5269) ChainId(context.Context) (string, error) { return "0x7a69", nil }

func validArgs5269(db, endpoint string) []string {
	return []string{"--execute", "--db", db, "--rpc", endpoint, "--owner", "operator-5269", "--genesis-hash", genesis5272.Hash().Hex(), "--chain-id", "31337", "--confirmations", "2", "--max-claims", "5", "--timeout", "5s"}
}

func TestRecovery5269OperatorFailClosed(t *testing.T) {
	db := filepath.Join(t.TempDir(), "not-created.sqlite")
	base := validArgs5269(db, "http://127.0.0.1:1")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"explicit execution", base[1:], "--execute"},
		{"missing database", base, "recovery database path"},
		{"wrong chain", append([]string{}, base...), "recovery database path"},
		{"extra arguments", append(append([]string{}, base...), "surprise"), "unexpected positional"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			err := runRecovery5268(context.Background(), tc.args, &output)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
			if output.Len() != 0 {
				t.Fatal("unexpected success output")
			}
		})
	}
	if _, err := os.Stat(db); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("operator unexpectedly created database: %v", err)
	}
}

func TestRecovery5270OperatorHTTPAndSQLite(t *testing.T) {
	db := filepath.Join(t.TempDir(), "faucet.sqlite")
	store, err := testfixture.Open(t, db)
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
	base := validArgs5269(db, endpoint.URL)
	var output bytes.Buffer
	if err := runRecovery5268(context.Background(), base, &output); err != nil {
		t.Fatalf("empty journal recovery: %v", err)
	}
	if !strings.Contains(output.String(), "inspected=0 resolved=0 unresolved=0") {
		t.Fatalf("unexpected result %q", output.String())
	}
	output.Reset()
	wrongGenesis := recoveryTestReplaceFlag5328(t, base, "--genesis-hash", "0x"+strings.Repeat("f", 64))
	if err := runRecovery5268(context.Background(), wrongGenesis, &output); err == nil || !strings.Contains(err.Error(), "genesis hash mismatch") {
		t.Fatalf("wrong genesis accepted: %v", err)
	}
	if output.Len() != 0 {
		t.Fatal("wrong-genesis emitted success")
	}
	wrong := recoveryTestReplaceFlag5328(t, base, "--chain-id", "1")
	if err := runRecovery5268(context.Background(), wrong, &output); err == nil || !strings.Contains(err.Error(), "chain ID") {
		t.Fatalf("different chain accepted: %v", err)
	}
	if output.Len() != 0 {
		t.Fatal("wrong-chain emitted success")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runRecovery5268(ctx, base, &output); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled call: %v", err)
	}
}

func TestRecovery5271OperatorInputs(t *testing.T) {
	db := filepath.Join(t.TempDir(), "empty.sqlite")
	if err := os.WriteFile(db, []byte("not a database"), 0600); err != nil {
		t.Fatal(err)
	}
	base := validArgs5269(db, "http://127.0.0.1:1")
	for _, tc := range []struct {
		name      string
		overrides []string
	}{
		{"zero confirmations", []string{"--confirmations", "0"}},
		{"limit too high", []string{"--max-claims", "1001"}},
		{"expired lease", []string{"--lease-ttl", "1ms"}},
		{"unbounded timeout", []string{"--timeout", "0s"}},
		{"excessive timeout", []string{"--timeout", "25h"}},
		{"missing owner", []string{"--owner", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{}, base...), tc.overrides...)
			if _, err := parseRecoveryOptions5268(args); err == nil {
				t.Fatalf("invalid options accepted: %v", args)
			}
		})
	}
}

// Iter5276: an operator must not accidentally invoke recovery through a
// symlink pointing to an unrelated database, nor use an ambiguous lease owner.
func TestRecovery5276RejectsAliasedDatabaseAndAmbiguousOwner(t *testing.T) {
	realPath := filepath.Join(t.TempDir(), "real.sqlite")
	if err := os.WriteFile(realPath, []byte("not opened"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(filepath.Dir(realPath), "alias.sqlite")
	if err := os.Symlink(realPath, alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	var out bytes.Buffer
	if err := runRecovery5268(context.Background(), validArgs5269(alias, "http://127.0.0.1:1"), &out); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("database symlink accepted: %v", err)
	}
	for _, owner := range []string{" ", "\t", strings.Repeat("a", 129)} {
		args := append(validArgs5269(realPath, "http://127.0.0.1:1"), "--owner", owner)
		if _, err := parseRecoveryOptions5268(args); err == nil {
			t.Fatalf("invalid owner accepted: %q", owner)
		}
	}
	contents, err := os.ReadFile(realPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "not opened" {
		t.Fatalf("operator changed database on rejection: %q", contents)
	}
}

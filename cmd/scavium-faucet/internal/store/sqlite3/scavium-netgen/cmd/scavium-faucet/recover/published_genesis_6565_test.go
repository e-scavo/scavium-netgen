package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rpc"
)

type recoveryPublishedGenesis6565 struct {
	hash    common.Hash
	missing bool
	outage  bool
}

func (*recoveryPublishedGenesis6565) ChainId(context.Context) (string, error) {
	return "0x7a69", nil
}

func (r *recoveryPublishedGenesis6565) GetBlockByNumber(context.Context, string, bool) (map[string]any, error) {
	if r.outage {
		return nil, errors.New("synthetic RPC outage")
	}
	encoded, err := json.Marshal(genesis5272)
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if err := json.Unmarshal(encoded, &value); err != nil {
		return nil, err
	}
	if r.missing {
		delete(value, "hash")
	} else {
		value["hash"] = r.hash.Hex()
	}
	return value, nil
}

func TestRecoveryPublishedGenesis6565(t *testing.T) {
	published := common.HexToHash("0x6565abcdef")
	if published == genesis5272.Hash() {
		t.Fatal("fixture must differ from generic header hash")
	}
	for _, tc := range []struct {
		name string
		wire recoveryPublishedGenesis6565
		ok   bool
	}{
		{"QBFT published genesis accepted", recoveryPublishedGenesis6565{hash: published}, true},
		{"incorrect published genesis refused", recoveryPublishedGenesis6565{hash: common.HexToHash("0xabcdef")}, false},
		{"missing published genesis refused", recoveryPublishedGenesis6565{missing: true}, false},
		{"zero published genesis refused", recoveryPublishedGenesis6565{}, false},
		{"RPC unavailable refused", recoveryPublishedGenesis6565{outage: true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "recovery.db")
			store, err := testfixture.Open(t, path)
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			server := rpc.NewServer()
			if err := server.RegisterName("eth", &tc.wire); err != nil {
				t.Fatal(err)
			}
			endpoint := httptest.NewServer(server)
			defer endpoint.Close()
			args := recoveryTestReplaceFlag5328(t, validArgs5269(path, endpoint.URL), "--genesis-hash", published.Hex())
			var output bytes.Buffer
			err = runRecovery5268(context.Background(), args, &output)
			if (err == nil) != tc.ok {
				t.Fatalf("recovery ok=%t: %v", tc.ok, err)
			}
			if tc.ok && !strings.Contains(output.String(), "inspected=0 resolved=0 unresolved=0") {
				t.Fatalf("missing empty journal outcome %q", output.String())
			}
			if !tc.ok && output.Len() != 0 {
				t.Fatalf("refusal emitted success: %q", output.String())
			}
		})
	}
}

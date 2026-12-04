package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type closeTrackingRPC6421 struct {
	recoveryRPC6417
	closed *int
}

func (r *closeTrackingRPC6421) Close() { *r.closed++ }

func TestRecoveryCLI6421ConfirmedReceiptNeverClearsBarrier(t *testing.T) {
	path, hash := signedRecoveryFixture6417(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("genesis")}
	header := &types.Header{Number: big.NewInt(11), Extra: []byte("canonical")}
	receipt := &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(11), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	counter := 0
	factory := func(_ context.Context, endpoint string) (readOnlyConnection6417, error) {
		if endpoint != "https://rpc1.invalid" && endpoint != "https://rpc2.invalid" {
			t.Fatalf("unexpected endpoint: %s", endpoint)
		}
		return &closeTrackingRPC6421{recoveryRPC6417: recoveryRPC6417{chainID: 31337, genesis: genesis, header: header, head: 30, receipt: receipt}, closed: &counter}, nil
	}
	var output bytes.Buffer
	err = runWithRPC6417(context.Background(), []string{"--database", path, "--chain-id", "31337", "--rpc-url", "https://rpc1.invalid", "--corroborate-rpc-url", "https://rpc2.invalid", "--min-confirmations", "12"}, &output, factory)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("approved replay: %v", err)
	}
	var report Report6410
	if err = json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "verified_pending_barrier" || report.RPC == nil || !report.RPC.Corroborated || report.RPC.Status != "canonical_receipt_observed" || counter != 2 {
		t.Fatalf("output: %+v closes=%d", report, counter)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, after) {
		t.Fatal("RPC inspection modified SQLite durable barrier")
	}
	_, err = inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("barrier unexpectedly released: %v", err)
	}
}

func TestRecoveryCLI6422CleanDatabaseDoesNotDialAndInvalidFlagsFail(t *testing.T) {
	path := createRecoveryDB6411(t)
	called := 0
	factory := func(context.Context, string) (readOnlyConnection6417, error) {
		called++
		return nil, errors.New("must not dial")
	}
	var out bytes.Buffer
	err := runWithRPC6417(context.Background(), []string{"--database", path, "--chain-id", "31337", "--rpc-url", "https://rpc.invalid"}, &out, factory)
	if err != nil || called != 0 {
		t.Fatalf("clean DB dialed RPC: %v / %d", err, called)
	}
	for _, args := range [][]string{
		{"--database", path, "--chain-id", "31337", "--corroborate-rpc-url", "https://two.invalid"},
		{"--database", path, "--chain-id", "31337", "--rpc-url", "https://same.invalid", "--corroborate-rpc-url", "https://same.invalid"},
		{"--database", path, "--chain-id", "31337", "--rpc-url", "file:///tmp/chain"},
		{"--database", path, "--chain-id", "31337", "--rpc-url", "https://user:secret@host.invalid"},
		{"--database", path, "--chain-id", "31337", "--rpc-url", "https://ok.invalid", "--min-confirmations", "0"},
	} {
		out.Reset()
		if err := runWithRPC6417(context.Background(), args, &out, factory); err == nil {
			t.Fatalf("invalid flags accepted: %v", args)
		}
	}
	if called != 0 {
		t.Fatal("invalid flags dialed RPC")
	}
}

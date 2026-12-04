package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
)

func detachedFixture6445(t *testing.T) (string, *types.Header, *types.Receipt) {
	t.Helper()
	file, hash := signedRecoveryFixture6417(t)
	db, err := sql.Open("sqlite", file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DELETE FROM broadcast_inflight`); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10), Extra: []byte("detached-canonical")}
	return file, header, &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
}

func TestDetachedJournal6445CanonicalDualEvidenceAlwaysManual(t *testing.T) {
	path, header, receipt := detachedFixture6445(t)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	base, err := inspect6410(context.Background(), path, 31337)
	if !errors.Is(err, ErrManualReview6410) || base.Status != "unresolved_signed" || !base.JournalVerified || base.MarkerPresent || base.TxHash != receipt.TxHash.Hex() {
		t.Fatalf("detached base %+v %v", base, err)
	}
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("genesis")}
	first := recoveryRPC6417{chainID: 31337, head: 25, header: header, receipt: receipt, genesis: genesis}
	second := first
	second.head = 26
	result, err := corroborateDetachedJournalRPC6445(context.Background(), path, base, first, second, 12)
	if !errors.Is(err, ErrManualReview6410) || result.RPC == nil || !result.RPC.Corroborated || !result.RPC.MeetsConfirmations || result.RPC.Confirmations != 16 {
		t.Fatalf("detached dual %+v %v", result, err)
	}
	decision := classifyOperatorDecision6429(result)
	if decision.Code != "detached_signed_receipt_manual_reconciliation" || decision.PayoutAuthorized || decision.FenceReleaseAuthorized {
		t.Fatalf("operator unexpectedly authorized: %+v", decision)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("read-only detached observation wrote to SQLite")
	}
}

func TestDetachedJournal6446MissingForkChainAndContradictoryEvidence(t *testing.T) {
	path, header, receipt := detachedFixture6445(t)
	base, _ := inspect6410(context.Background(), path, 31337)
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("genesis")}
	good := recoveryRPC6417{chainID: 31337, head: 25, header: header, receipt: receipt, genesis: genesis}
	fork := good
	fork.header = &types.Header{Number: big.NewInt(10), Extra: []byte("different fork")}
	wrongChain := good
	wrongChain.chainID = 1
	missing := good
	missing.receipt = nil
	missing.receiptErr = ethereum.NotFound
	scenarios := []struct {
		name   string
		rpc    recoveryRPC6417
		status string
	}{
		{"wrong-chain", wrongChain, "rpc_unverified"},
		{"noncanonical", fork, "noncanonical_receipt"},
		{"missing-receipt", missing, "receipt_not_found"},
	}
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			got, err := observeDetachedJournalRPC6444(context.Background(), path, base, sc.rpc, 12)
			if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || got.RPC.Status != sc.status || got.RPC.Corroborated {
				t.Fatalf("%s: %+v %v", sc.name, got, err)
			}
			if d := classifyOperatorDecision6429(got); d.Code != "detached_signed_rpc_inconclusive" || d.PayoutAuthorized || d.FenceReleaseAuthorized {
				t.Fatalf("unsafe decision %+v", d)
			}
		})
	}
	differentGenesis := good
	differentGenesis.genesis = &types.Header{Number: big.NewInt(0), Extra: []byte("another genesis")}
	divergent, err := corroborateDetachedJournalRPC6445(context.Background(), path, base, good, differentGenesis, 12)
	if !errors.Is(err, ErrManualReview6410) || divergent.RPC.Status != "rpc_disagreement" || divergent.RPC.Corroborated {
		t.Fatalf("genesis mismatch: %+v %v", divergent, err)
	}
	if r, err := inspect6410(context.Background(), path, 1); !errors.Is(err, ErrManualReview6410) || r.JournalVerified {
		t.Fatalf("wrong network accepted: %+v %v", r, err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,?,?)`, base.ClaimID, base.TxHash); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	changed, err := observeDetachedJournalRPC6444(context.Background(), path, base, good, 12)
	if !errors.Is(err, ErrManualReview6410) || changed.RPC.Status != "durable_evidence_changed" {
		t.Fatalf("marker changed while detached: %+v %v", changed, err)
	}
}

// A detached journal from another chain never triggers network calls: network
// uncertainty is not a request to connect to an arbitrary operator endpoint.
func TestDetachedJournal6449WrongNetworkSkipsRPCCalls(t *testing.T) {
	path, _, _ := detachedFixture6445(t)
	dialed := 0
	dialer := func(context.Context, string) (readOnlyConnection6417, error) {
		dialed++
		return nil, errors.New("must not dial unrelated chain")
	}
	var output bytes.Buffer
	err := runWithRPC6417(context.Background(), []string{"--database", path, "--chain-id", "1", "--rpc-url", "https://rpc.invalid"}, &output, dialer)
	if !errors.Is(err, ErrManualReview6410) || dialed != 0 {
		t.Fatalf("unexpected network access: %d / %v", dialed, err)
	}
	var report Report6410
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "unresolved_signed" || report.JournalVerified || report.RPC != nil || report.Operator.Code != "unresolved_signed_without_marker" || report.Operator.PayoutAuthorized || report.Operator.FenceReleaseAuthorized {
		t.Fatalf("wrong network accepted: %+v", report)
	}
}

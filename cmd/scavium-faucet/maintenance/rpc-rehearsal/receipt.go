package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// ReceiptReport attests only to the observations returned by the queried RPC
// endpoints. It is not a consensus or historical-finality proof.
type ReceiptReport struct {
	TransactionHash string `json:"transaction_hash"`
	BlockNumber     uint64 `json:"block_number"`
	BlockHash       string `json:"block_hash"`
	Status          string `json:"status"`
}

func receiptAt(ctx context.Context, client *http.Client, ep endpoint, hash string) (ReceiptReport, error) {
	data, err := rpcCall(ctx, client, ep, "eth_getTransactionReceipt", hash)
	if err != nil {
		return ReceiptReport{}, err
	}
	var raw struct {
		TxHash string `json:"transactionHash"`
		Block  string `json:"blockNumber"`
		Hash   string `json:"blockHash"`
		Status string `json:"status"`
	}
	if json.Unmarshal(data, &raw) != nil || !hexHash.MatchString(raw.TxHash) || !hexHash.MatchString(raw.Hash) || !strings.EqualFold(raw.TxHash, hash) {
		return ReceiptReport{}, ErrRPCInvalid
	}
	height, err := parseHexUint(raw.Block)
	if err != nil {
		return ReceiptReport{}, ErrRPCInvalid
	}
	if raw.Status != "0x1" && raw.Status != "0x0" {
		return ReceiptReport{}, ErrRPCInvalid
	}
	return ReceiptReport{TransactionHash: strings.ToLower(raw.TxHash), BlockNumber: height, BlockHash: strings.ToLower(raw.Hash), Status: raw.Status}, nil
}

// runReceiptRehearsal extends the read-only chain check by requiring a mined
// transaction to be successful, sufficiently confirmed and present in the
// sampled canonical chain at the receipt block height, on both endpoints.
func runReceiptRehearsal(ctx context.Context, client *http.Client, primary, secondary string, expectedChainID, confirmations uint64, txHash string) (Report, error) {
	report, err := runRehearsal(ctx, client, primary, secondary, expectedChainID, confirmations)
	if err != nil {
		return report, err
	}
	if txHash == "" {
		return report, nil
	}
	if !hexHash.MatchString(txHash) {
		return report, ErrRPCInvalid
	}
	endpoints := []endpoint{{label: "primary", uri: primary}}
	if secondary != "" {
		endpoints = append(endpoints, endpoint{label: "secondary", uri: secondary})
	}
	ceiling := report.ComparedHeight
	var first ReceiptReport
	for i, ep := range endpoints {
		receipt, err := receiptAt(ctx, client, ep, txHash)
		if err != nil {
			return report, err
		}
		if receipt.BlockNumber > ceiling {
			return report, ErrInsufficientHead
		}
		if receipt.Status != "0x1" {
			return report, ErrReceiptFailed
		}
		// Read twice: a reorg during inspection cannot be presented as a PASS.
		for pass := 0; pass < 2; pass++ {
			canonical, err := rpcBlock(ctx, client, ep, receipt.BlockNumber)
			if err != nil {
				return report, err
			}
			if canonical != receipt.BlockHash {
				return report, fmt.Errorf("%w: receipt block not canonical at %s", ErrCanonicalMismatch, ep.label)
			}
		}
		repeated, err := receiptAt(ctx, client, ep, txHash)
		if err != nil {
			return report, err
		}
		if repeated != receipt {
			return report, fmt.Errorf("%w: receipt changed during sampling", ErrCanonicalMismatch)
		}
		if i > 0 && receipt != first {
			return report, fmt.Errorf("%w: endpoints disagree about receipt", ErrCanonicalMismatch)
		}
		if i == 0 {
			first = receipt
		}
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	report.Receipt = &first
	report.Result = "PASS: sampled RPC chain, block and transaction receipt consistency"
	return report, nil
}

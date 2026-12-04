package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// TimelineReport captures repeated independent RPC observations. Stable samples
// only bound what was observed: they are NOT a consensus or finality proof.
type TimelineReport struct {
	Samples      []Report `json:"samples"`
	AnchorHeight uint64   `json:"anchor_height"`
	AnchorHash   string   `json:"anchor_hash"`
	CrossChecked bool     `json:"cross_checked"`
	Result       string   `json:"result"`
}

// runTimeline rechecks the SAME historical anchor on every sample, in addition
// to the moving confirmation-depth checkpoint. Comparing only the moving
// checkpoint could miss a reorganization between otherwise valid snapshots.
func runTimeline(ctx context.Context, client *http.Client, primary, secondary string, chainID, confirmations uint64, txHash string, samples int, interval time.Duration) (TimelineReport, error) {
	var out TimelineReport
	if ctx == nil || samples < 1 || samples > 100 || interval < 0 {
		return out, errors.New("RPC timeline requires a context, 1..100 samples and nonnegative interval")
	}
	for n := 0; n < samples; n++ {
		if n > 0 && interval > 0 {
			timer := time.NewTimer(interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return out, ctx.Err()
			case <-timer.C:
			}
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		report, err := runReceiptRehearsal(ctx, client, primary, secondary, chainID, confirmations, txHash)
		if err != nil {
			return out, fmt.Errorf("RPC sample %d: %w", n+1, err)
		}
		if n == 0 {
			out.AnchorHeight = report.ComparedHeight
			out.AnchorHash = report.StableHash
			out.CrossChecked = report.CrossChecked
		} else {
			// A receipt changing between two self-consistent samples is not
			// reliable evidence of a stable confirmed transaction.
			prior := out.Samples[0].Receipt
			if prior != nil && (report.Receipt == nil || *report.Receipt != *prior) {
				return out, fmt.Errorf("%w: transaction receipt changed between observations", ErrCanonicalMismatch)
			}
			if report.ComparedHeight < out.AnchorHeight {
				return out, fmt.Errorf("%w: observed confirmation checkpoint moved behind initial anchor", ErrInsufficientHead)
			}
			endpoints := []endpoint{{label: "primary", uri: primary}}
			if secondary != "" {
				endpoints = append(endpoints, endpoint{label: "secondary", uri: secondary})
			}
			for _, ep := range endpoints {
				for pass := 0; pass < 2; pass++ {
					observed, err := rpcBlock(ctx, client, ep, out.AnchorHeight)
					if err != nil {
						return out, fmt.Errorf("RPC sample %d: %w", n+1, err)
					}
					if observed != out.AnchorHash {
						return out, fmt.Errorf("%w: %s anchor changed between observations", ErrCanonicalMismatch, ep.label)
					}
				}
			}
		}
		out.Samples = append(out.Samples, report)
	}
	out.Result = "PASS: sampled temporal RPC consistency (not proof of finality)"
	return out, nil
}

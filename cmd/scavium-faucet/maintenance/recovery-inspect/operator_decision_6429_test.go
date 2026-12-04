package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestOperatorDecision6429AllDispositionBranchesStayReadOnly(t *testing.T) {
	cases := []struct {
		name, local, rpc string
		depth, dual      bool
		want             string
	}{
		{"clean", "no_broadcast_marker", "", false, false, "no_pending_broadcast_barrier"},
		{"stranded", "unresolved_signed", "", false, false, "unresolved_signed_without_marker"},
		{"conflict", "contradictory_pending_barrier", "", false, false, "durable_evidence_inconsistent"},
		{"without rpc", "verified_pending_barrier", "", false, false, "rpc_observation_required"},
		{"not found", "verified_pending_barrier", "receipt_not_found", false, false, "transaction_not_observed"},
		{"failed", "verified_pending_barrier", "failed_receipt_observed", true, false, "failed_execution_observed"},
		{"noncanonical", "verified_pending_barrier", "noncanonical_receipt", false, false, "noncanonical_receipt_observed"},
		{"shallow", "verified_pending_barrier", "canonical_receipt_observed", false, false, "canonical_receipt_below_threshold"},
		{"single rpc", "verified_pending_barrier", "canonical_receipt_observed", true, false, "canonical_receipt_needs_corroboration"},
		{"two rpc", "verified_pending_barrier", "canonical_receipt_observed", true, true, "corroborated_receipt_manual_reconciliation"},
		{"disagree", "verified_pending_barrier", "rpc_disagreement", false, false, "rpc_sources_disagree"},
		{"changed", "verified_pending_barrier", "durable_evidence_changed", false, false, "durable_evidence_changed"},
		{"unverified", "verified_pending_barrier", "rpc_unverified", false, false, "rpc_unverified"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := Report6410{Status: tc.local}
			if tc.rpc != "" {
				r.RPC = &RecoveryRPCObservation6417{Status: tc.rpc, MeetsConfirmations: tc.depth, Corroborated: tc.dual}
			}
			d := classifyOperatorDecision6429(r)
			if d.Code != tc.want || d.Summary == "" || len(d.RequiredChecks) == 0 {
				t.Fatalf("decision = %+v; want %q", d, tc.want)
			}
			if d.PayoutAuthorized || d.FenceReleaseAuthorized {
				t.Fatalf("recovery inspector authorized state change: %+v", d)
			}
		})
	}
}

func TestOperatorDecision6429CLIAlwaysIncludesExplicitDenial(t *testing.T) {
	var out bytes.Buffer
	err := run6410(context.Background(), []string{"--database", t.TempDir() + "/absent.db", "--chain-id", "31337"}, &out)
	if err == nil {
		t.Fatal("missing db unexpectedly authorized inspection")
	}
	var report Report6410
	if decErr := json.Unmarshal(out.Bytes(), &report); decErr != nil {
		t.Fatalf("output not JSON: %v / %s", decErr, out.String())
	}
	if report.Operator.PayoutAuthorized || report.Operator.FenceReleaseAuthorized || report.Operator.Code == "" {
		t.Fatalf("unsafe or absent operator decision: %+v", report.Operator)
	}
	if !strings.Contains(report.Operator.Summary, "evidence") && !errors.Is(err, ErrManualReview6410) {
		// An IO error must not be presented as an authorized recovery.
		if report.Operator.Code != "durable_evidence_inconsistent" {
			t.Fatalf("IO failure classification: %+v", report.Operator)
		}
	}
}

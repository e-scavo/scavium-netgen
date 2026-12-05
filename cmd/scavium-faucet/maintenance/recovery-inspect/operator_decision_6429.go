package main

// OperatorDecision6429 describes the next safe manual investigation step. It is
// deliberately not an instruction to transition a claim or release an RPC
// barrier. Only the normal independently verified recovery process can change
// payout state; this diagnostic has no write or broadcast dependency.
type OperatorDecision6429 struct {
	Code                   string   `json:"code"`
	Summary                string   `json:"summary"`
	RequiredChecks         []string `json:"required_checks"`
	PayoutAuthorized       bool     `json:"payout_authorized"`
	FenceReleaseAuthorized bool     `json:"fence_release_authorized"`
}

// classifyOperatorDecision6429 maps the entire read-only inspection (including
// inconclusive or contradictory RPC observations) to a conservative runbook
// branch. Do not infer safety from the absence of a receipt or a deep receipt.
func classifyOperatorDecision6429(report Report6410) OperatorDecision6429 {
	decision := OperatorDecision6429{
		Code:    "investigate_pending_evidence",
		Summary: "Keep the worker payout path blocked; inspect durable evidence manually.",
		RequiredChecks: []string{
			"Preserve a consistent SQLite copy and signed-journal evidence.",
			"Compare the original transaction hash, nonce, chain ID and destination before operator reconciliation.",
		},
	}
	if report.Status == "no_broadcast_marker" {
		decision.Code = "no_pending_broadcast_barrier"
		decision.Summary = "No durable broadcast marker or unresolved signed journal was found in this copy."
		decision.RequiredChecks = []string{"Verify this is a current consistent copy of the intended network before resuming the normal deployment procedure."}
		return decision
	}
	if report.Status == "operator_quarantine_active" {
		decision.Code = "operator_quarantine_active_no_repay"
		decision.Summary = "A prior unknown-broadcast payout is permanently quarantined; no replay or recipient payout is authorized."
		decision.RequiredChecks = []string{"Retain the original operator evidence and database backup; do not remove quarantine guards.", "Do not retry the quarantined claim or submit another claim for its recipient; investigate any late on-chain transaction independently."}
		return decision
	}
	if report.Status == "stranded_sending_without_journal" {
		decision.Code = "sending_reservation_requires_manual_recovery"
		decision.Summary = "A sending reservation exists without a broadcast marker or unresolved signed journal. Its network outcome cannot be inferred."
		decision.RequiredChecks = []string{"Preserve the sending reservation and compare it with historical signed attempts, claim lifecycle and node nonce.", "Do not requeue, send or clear reservation state based on this read-only report; follow separately authorized recovery."}
		return decision
	}
	if report.Status == "unresolved_signed" {
		decision.Code = "unresolved_signed_without_marker"
		decision.Summary = "An unresolved signed transaction exists without the broadcast marker."
		decision.RequiredChecks = []string{"Preserve the journal and investigate each signed hash and nonce with independent RPC evidence.", "Do not infer that absence of a marker permits retransmission."}
		if report.JournalVerified && report.RPC != nil {
			if report.RPC.Corroborated && report.RPC.Canonical && report.RPC.Successful && report.RPC.MeetsConfirmations {
				decision.Code = "detached_signed_receipt_manual_reconciliation"
				decision.Summary = "A detached signed journal has a corroborated canonical receipt; manual reconciliation is still mandatory."
				decision.RequiredChecks = []string{"Check the original signed transaction recipient, amount, nonce and journal against the canonical receipt.", "The absence of a marker does not authorize another payment; follow the separately authorized reconciliation procedure."}
			} else {
				decision.Code = "detached_signed_rpc_inconclusive"
				decision.Summary = "A detached signed journal has unresolved or inconclusive RPC evidence."
				decision.RequiredChecks = []string{"Investigate the exact signed hash and nonce with independent RPC sources, including reorgs and execution failures.", "Preserve the signed journal and block payout until authorized reconciliation."}
			}
		}
		return decision
	}
	if report.Status == "contradictory_pending_barrier" || report.Status == "unverified" {
		decision.Code = "durable_evidence_inconsistent"
		decision.Summary = "The local recovery evidence is incomplete or contradictory."
		decision.RequiredChecks = []string{"Stop operator reconciliation; compare the source SQLite copy with durable journal and configured chain identity.", "Escalate conflicting signed evidence without altering the marker or nonce."}
		return decision
	}
	if report.RPC == nil {
		decision.Code = "rpc_observation_required"
		decision.Summary = "Verified signed broadcast barrier; on-chain disposition remains unknown."
		decision.RequiredChecks = []string{"Collect read-only observations from the configured chain and an independently operated RPC endpoint.", "Preserve the broadcast barrier and compare receipt, canonical block and confirmations."}
		return decision
	}
	switch report.RPC.Status {
	case "receipt_not_found":
		decision.Code = "transaction_not_observed"
		decision.Summary = "The RPC did not find a receipt; this does NOT prove the transaction was never broadcast."
		decision.RequiredChecks = []string{"Check the signed hash and nonce against independent RPC nodes and the canonical chain.", "Keep the barrier in place; do not generate or rebroadcast a replacement transaction."}
	case "failed_receipt_observed":
		decision.Code = "failed_execution_observed"
		decision.Summary = "A receipt reports execution failure; the nonce may still have been consumed."
		decision.RequiredChecks = []string{"Verify canonical inclusion and receipt status with an independent RPC and confirm account nonce and balance effects.", "Do not retry a payout or clear the barrier based only on execution status."}
	case "noncanonical_receipt":
		decision.Code = "noncanonical_receipt_observed"
		decision.Summary = "An observed receipt does not agree with the canonical block evidence."
		decision.RequiredChecks = []string{"Investigate the potential reorganization or inconsistent RPC history with independent nodes.", "Maintain the marker and avoid any duplicate payment while canonical state remains uncertain."}
	case "canonical_receipt_observed":
		switch {
		case !report.RPC.MeetsConfirmations:
			decision.Code = "canonical_receipt_below_threshold"
			decision.Summary = "Canonical inclusion observed, but the diagnostic confirmation threshold is unmet."
			decision.RequiredChecks = []string{"Wait for sufficient stable canonical depth and recheck using independent endpoints.", "Do not treat confirmations as final settlement authorization."}
		case !report.RPC.Corroborated:
			decision.Code = "canonical_receipt_needs_corroboration"
			decision.Summary = "Canonical receipt observed by one source, without dual corroboration."
			decision.RequiredChecks = []string{"Compare genesis, transaction hash, block hash, execution status and depth with an independent RPC.", "Keep signed journal and broadcast marker unchanged pending authorized reconciliation."}
		default:
			decision.Code = "corroborated_receipt_manual_reconciliation"
			decision.Summary = "Two RPC observations agree; this is evidence for manual reconciliation, NOT payout approval."
			decision.RequiredChecks = []string{"Check recipient, amount, canonical transaction and nonce against signed journal and balances.", "Follow the separately authorized recovery process; this inspector never releases fences or resolves claims."}
		}
	case "rpc_disagreement":
		decision.Code = "rpc_sources_disagree"
		decision.Summary = "RPC sources disagree on chain or receipt evidence."
		decision.RequiredChecks = []string{"Verify chain ID and genesis of both sources, canonical block, hash and receipt status.", "Treat the payout as unresolved and keep all barriers active."}
	case "durable_evidence_changed":
		decision.Code = "durable_evidence_changed"
		decision.Summary = "Local durable recovery identity changed during observation."
		decision.RequiredChecks = []string{"Discard the stale observation and obtain a fresh consistent database copy.", "Investigate competing worker activity; do not act on this snapshot."}
	default:
		decision.Code = "rpc_unverified"
		decision.Summary = "RPC evidence is unavailable or not trustworthy enough for reconciliation."
		decision.RequiredChecks = []string{"Check endpoint reachability, chain ID, genesis and the signed transaction hash without sending payments.", "Re-run the read-only inspection on a consistent copy with independent RPC evidence."}
	}
	return decision
}

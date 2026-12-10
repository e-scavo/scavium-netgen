package funding

import "errors"

// depositFailure6565 carries only static diagnostic labels. Its cause remains
// available to errors.Is/As, but neither the cause's text nor client input is
// rendered in Error or the HTTP diagnostic. Public error codes remain 6564.
type depositFailure6565 struct {
	operation string
	reason    string
	cause     error
}

func (e *depositFailure6565) Error() string { return "funding deposit verification failed" }
func (e *depositFailure6565) Unwrap() error { return e.cause }

func depositFailure(operation, reason string, cause error) error {
	return &depositFailure6565{operation: operation, reason: reason, cause: cause}
}

// DepositDiagnostic6565 returns allowlisted metadata, never err.Error(). Even
// an accidentally supplied label outside this closed vocabulary is suppressed.
func DepositDiagnostic6565(err error) (operation, reason string) {
	operation, reason = "deposit.register", "unavailable"
	var failure *depositFailure6565
	if !errors.As(err, &failure) {
		return
	}
	switch failure.operation {
	case "deposit.input", "campaign.read", "policy.validate", "chain.id",
		"transaction.read", "transaction.identity", "transaction.sender",
		"receipt.read", "receipt.identity", "confirmations.read",
		"canonical.read", "transfer.verify", "receipt.recheck",
		"canonical.recheck", "confirmations.recheck", "credit.commit":
		operation = failure.operation
	}
	switch failure.reason {
	case "invalid_input", "context_done", "rpc_error", "chain_mismatch",
		"transaction_missing_or_pending", "transaction_hash_or_target",
		"transaction_chain_mismatch", "sender_mismatch", "receipt_invalid",
		"insufficient_confirmations", "header_identity", "canonical_unavailable",
		"canonical_hash_mismatch", "native_target_or_value", "token_contract_or_value",
		"erc20_calldata", "erc20_amount", "erc20_log_amount", "erc20_log_count",
		"erc20_log_removed", "receipt_changed", "campaign_unavailable",
		"token_not_eligible", "policy_unavailable", "credit_failed":
		reason = failure.reason
	}
	return
}

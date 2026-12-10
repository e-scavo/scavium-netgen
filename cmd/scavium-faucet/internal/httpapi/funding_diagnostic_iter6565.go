package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

// Only fixed labels, bounded SQLite codes and a validated opaque request ID
// may enter this log. Do not add err.Error(), headers, query/body, addresses,
// transaction/proof data, RPC URL or credentials to this diagnostic.
func fundingDepositDiagnostic6565(loggers []*observability.Logger, r *http.Request, err error, elapsed time.Duration) {
	if err == nil || r == nil || len(loggers) == 0 || loggers[0] == nil {
		return
	}
	operation, reason := funding.DepositDiagnostic6565(err)
	class := "unavailable"
	switch {
	case errors.Is(err, funding.ErrInvalidDeposit):
		class = "invalid_deposit"
	case errors.Is(err, funding.ErrNotConfirmed):
		class = "unconfirmed"
	case errors.Is(err, funding.ErrAlreadyCredited):
		class = "already_credited"
	case errors.Is(err, funding.ErrPolicyStale):
		class = "policy_stale"
	case errors.Is(err, funding.ErrNotOwner), errors.Is(err, domain.ErrNotFound):
		class = "campaign_not_found"
	case errors.Is(err, domain.ErrWalletChallengeInvalid):
		class = "invalid_wallet_proof"
	case errors.Is(err, context.Canceled):
		class = "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		class = "context_deadline"
	}
	primary, extended := 0, 0
	var coded interface{ Code() int }
	// An RPC error can also have a Code method. Only a credit/campaign-store
	// operation may classify it as SQLite; provider codes are never logged.
	if (operation == "credit.commit" || operation == "campaign.read") && errors.As(err, &coded) {
		if n := coded.Code(); n >= 0 && n <= 65535 {
			extended, primary = n, n&255
			switch primary {
			case 5:
				class = "sqlite_busy"
			case 6:
				class = "sqlite_locked"
			default:
				class = "sqlite_other"
			}
		}
	}
	ms := elapsed.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	loggers[0].Error("funding deposit diagnostic 6565", map[string]any{
		"request_id": walletSafeRequestID6560(RequestID(r)),
		"operation":  operation, "reason": reason, "error_class": class,
		"sqlite_primary": primary, "sqlite_extended": extended, "elapsed_ms": ms,
	})
}

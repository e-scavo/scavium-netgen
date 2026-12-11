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

// Do not log err.Error(), proof, hash, address, full URL or other owner data.
// A DB outage must never be logged or represented as an absent credit.
func fundingReconciliationDiagnostic6566(loggers []*observability.Logger, r *http.Request, err error, duration time.Duration) {
	if r == nil || err == nil || len(loggers) == 0 || loggers[0] == nil {
		return
	}
	class := "storage_unavailable"
	switch {
	case errors.Is(err, funding.ErrNotOwner), errors.Is(err, domain.ErrNotFound):
		class = "campaign_not_found"
	case errors.Is(err, funding.ErrDepositAttributionConflict6566):
		class = "attribution_conflict"
	case errors.Is(err, funding.ErrDepositLedgerInconsistent6566):
		class = "ledger_inconsistent"
	case errors.Is(err, funding.ErrInvalidDeposit):
		class = "invalid_request"
	case errors.Is(err, context.Canceled):
		class = "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		class = "context_deadline"
	}
	ms := duration.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	loggers[0].Error("funding deposit reconciliation diagnostic 6566", map[string]any{
		"request_id":  walletSafeRequestID6560(RequestID(r)),
		"error_class": class, "elapsed_ms": ms,
	})
}

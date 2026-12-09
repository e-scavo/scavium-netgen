package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

// The response remains opaque. Only an allowlisted stage, SQLite numeric code,
// latency and the generated request ID reach the internal journal. This must
// not log err.Error(), SQL, tokens, owner addresses, proofs or HTTP payloads.
func ownerCampaignDiagnostic6561(loggers []*observability.Logger, r *http.Request, fallback string, err error, elapsed time.Duration) {
	if len(loggers) == 0 || loggers[0] == nil || r == nil || err == nil {
		return
	}
	stage := "unknown"
	switch fallback {
	case "store.compatibility", "create.preflight", "update.preflight", "disable.preflight", "create.mutation":
		stage = fallback
	}
	var staged interface{ OwnerCampaignStage6561() string }
	if errors.As(err, &staged) {
		switch staged.OwnerCampaignStage6561() {
		case "tx.begin", "challenge.reserve", "campaign.write", "tx.commit":
			stage = staged.OwnerCampaignStage6561()
		}
	}
	class := "other"
	if errors.Is(err, context.Canceled) {
		class = "context_canceled"
	} else if errors.Is(err, context.DeadlineExceeded) {
		class = "context_deadline"
	} else if errors.Is(err, admin.ErrAtomicAuditRequired) {
		class = "adapter_unavailable"
	}
	primary, extended := 0, 0
	var coded interface{ Code() int }
	if errors.As(err, &coded) {
		n := coded.Code()
		if n >= 0 && n <= 65535 {
			extended, primary = n, n&255
			switch primary {
			case 5:
				class = "sqlite_busy"
			case 6:
				class = "sqlite_locked"
			case 19:
				class = "sqlite_constraint"
			default:
				class = "sqlite_other"
			}
		}
	}
	ms := elapsed.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	loggers[0].Error("owner campaign storage diagnostic 6561", map[string]any{
		"request_id":      walletSafeRequestID6560(RequestID(r)),
		"operation":       stage,
		"error_class":     class,
		"sqlite_primary":  primary,
		"sqlite_extended": extended,
		"elapsed_ms":      ms,
	})
}

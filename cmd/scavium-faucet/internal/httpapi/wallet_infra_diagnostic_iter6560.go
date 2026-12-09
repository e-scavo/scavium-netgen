package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

// walletInfraDiagnostic6560 only logs a strict set of metadata. In particular
// neither err.Error(), request URL/query/body, wallet challenge nor signature
// can enter the journal. Both a GET proof and POST challenge can reach SQLite
// write contention, which the ordinary HTTP request log cannot distinguish.
func walletInfraDiagnostic6560(loggers []*observability.Logger, r *http.Request, fallbackStage string, err error, elapsed time.Duration) {
	if err == nil || len(loggers) == 0 || loggers[0] == nil || r == nil {
		return
	}
	stage := "unknown"
	switch fallbackStage {
	case "challenge.create", "proof.verify", "proof.adapter_missing":
		stage = fallbackStage
	}
	var storeStage interface{ WalletStoreStage6560() string }
	if errors.As(err, &storeStage) {
		switch storeStage.WalletStoreStage6560() {
		case "challenge.create", "challenge.read", "challenge.consume":
			stage = storeStage.WalletStoreStage6560()
		}
	}
	class := "other"
	if errors.Is(err, context.Canceled) {
		class = "context_canceled"
	} else if errors.Is(err, context.DeadlineExceeded) {
		class = "context_deadline"
	}
	primary, extended := 0, 0
	var coded interface{ Code() int }
	if errors.As(err, &coded) {
		v := coded.Code()
		if v >= 0 && v <= 65535 {
			extended = v
			primary = v & 255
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
	if stage == "proof.adapter_missing" {
		class = "adapter_missing"
	}
	ms := elapsed.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	loggers[0].Error("wallet proof storage diagnostic 6560", map[string]any{
		"request_id": walletSafeRequestID6560(RequestID(r)), "operation": stage, "error_class": class,
		"sqlite_primary": primary, "sqlite_extended": extended, "elapsed_ms": ms,
	})
}

// Request headers are not inherently trustworthy. Log only generated-format
// opaque request IDs, otherwise omit them rather than allowing attacker text.
func walletSafeRequestID6560(id string) string {
	if len(id) != 32 {
		return ""
	}
	for _, b := range []byte(id) {
		if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'f')) {
			return ""
		}
	}
	return id
}

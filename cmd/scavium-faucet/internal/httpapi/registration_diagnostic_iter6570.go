package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

// Never log err.Error(), request bodies/URLs, owners, signatures or challenges.
// Stage and authority must belong to this finite vocabulary even for adapters.
func registrationDiagnostic6570(loggers []*observability.Logger, r *http.Request, trace *faucet.RegistrationTrace6570, stage string, err error, outcome string, elapsed time.Duration) {
	if len(loggers) == 0 || loggers[0] == nil || r == nil {
		return
	}
	var failure *domain.RegistrationFailure6570
	if errors.As(err, &failure) {
		stage = failure.Stage
	}
	switch stage {
	case "http.context", "http.submitter.binding", "http.submit", "http.response", "http.response.write",
		"service.start", "service.id", "service.validation", "service.catalog.read", "service.writer.binding", "service.challenge.binding", "service.challenge.read", "service.signature", "service.authority.verify", "service.writer.clock", "service.writer.verified", "service.writer.manual", "service.writer.canceled", "service.response.after_commit",
		"sqlite.manual.preflight", "sqlite.manual.begin", "sqlite.manual.registration", "sqlite.manual.audit", "sqlite.manual.readback", "sqlite.manual.commit",
		"sqlite.verified.preflight", "sqlite.verified.begin", "sqlite.verified.authority_freshness", "sqlite.verified.registration", "sqlite.verified.token", "sqlite.verified.publication", "sqlite.verified.audit", "sqlite.verified.commit",
		"http.reverify", "service.reverify.preflight", "service.reverify.read", "service.reverify.write",
		"sqlite.reverify.preflight", "sqlite.reverify.begin", "sqlite.reverify.identity", "sqlite.reverify.registration", "sqlite.reverify.token", "sqlite.reverify.publication", "sqlite.reverify.audit", "sqlite.reverify.canonical", "sqlite.reverify.commit",
		"sqlite.challenge.consume", "sqlite.challenge.reserve", "sqlite.challenge.timestamp", "sqlite.challenge.commit_validation", "sqlite.identity.check":
	default:
		stage = "unknown"
	}
	authority := "not_checked"
	persisted := false
	if trace != nil {
		switch trace.Authority {
		case "disabled", "reader_unavailable", "verification_failed", "verification_timeout", "metadata_mismatch", "verified":
			authority = trace.Authority
		}
		persisted = trace.Persisted
	}
	switch outcome {
	case "approved", "pending", "rejected", "failed", "unavailable":
	default:
		outcome = "unknown"
	}
	class := "none"
	primary, extended := 0, 0
	if err != nil {
		class = "other"
		switch {
		case errors.Is(err, context.Canceled):
			class = "context_canceled"
		case errors.Is(err, context.DeadlineExceeded):
			class = "context_deadline"
		case errors.Is(err, domain.ErrTokenRegistrationPending), errors.Is(err, domain.ErrTokenRegistrationExists6570), errors.Is(err, domain.ErrOwnerResourceConflict6569):
			class = "conflict"
		case errors.Is(err, faucet.ErrClaimRejected), errors.Is(err, domain.ErrWalletChallengeInvalid):
			class = "rejected"
		}
		var coded interface{ Code() int }
		if errors.As(err, &coded) {
			code := coded.Code()
			if code >= 0 && code <= 65535 {
				extended = code
				primary = code & 255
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
		if stage == "http.submitter.binding" || stage == "service.writer.binding" || stage == "service.challenge.binding" {
			class = "adapter_unavailable"
		}
	}
	fields := map[string]any{"request_id": walletSafeRequestID6560(RequestID(r)), "operation": stage, "authority": authority, "error_class": class, "sqlite_primary": primary, "sqlite_extended": extended, "elapsed_ms": elapsed.Milliseconds(), "outcome": outcome, "writer_returned_success": persisted}
	if trace != nil {
		fields["authority_rpc_calls"] = trace.RPCCalls6571
		fields["authority_rpc_elapsed_ms"] = trace.RPCTime6571.Milliseconds()
		methods := map[string]int64{}
		for _, name := range []string{"chain_id", "head", "header", "published_block", "code", "storage", "contract_call"} {
			if ms, ok := trace.RPCMethods6571[name]; ok && ms >= 0 {
				methods[name] = ms
			}
			if trace.RPCLastMethod6571 == name {
				fields["authority_rpc_last_method"] = name
			}
		}
		fields["authority_rpc_ms_by_method"] = methods
	}
	if err != nil {
		loggers[0].Error("token registration diagnostic 6570", fields)
	} else {
		loggers[0].Info("token registration diagnostic 6570", fields)
	}
}

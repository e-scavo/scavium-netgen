package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
)

const claimInvitationHeader6568 = "X-Claim-Invitation-Code"

type claimResultReader6568 interface {
	GetClaimResultByKey6568(context.Context, faucet.ClaimRequest) (faucet.ClaimResponse, bool, error)
}

// handleClaimResult6568 provides a GET-only recovery path. Keys and invitation
// codes stay in headers rather than access-log URLs. The original intent scope
// is checked before a result is disclosed, and absence never enters CreateClaim.
func handleClaimResult6568(service faucet.ReadService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		key, valid := publicClaimIdempotencyKey5540(r)
		if !valid || key == "" {
			WriteError(w, r, http.StatusBadRequest, "invalid_request_key", "idempotency key is required", nil)
			return
		}
		values, err := parseClaimResultQuery6568(r)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_claim_result_query", "invalid claim result query", nil)
			return
		}
		address, err := domain.ValidateAddress(values["address"])
		if err != nil || address == (common.Address{}) {
			WriteError(w, r, http.StatusBadRequest, "invalid_address", "invalid address", nil)
			return
		}
		invitations := r.Header.Values(claimInvitationHeader6568)
		invitation := ""
		if len(invitations) > 1 || (len(invitations) == 1 && (invitations[0] == "" || !canonicalLookupValue6568(invitations[0]))) {
			WriteError(w, r, http.StatusBadRequest, "invalid_claim_result_query", "invalid invitation identity", nil)
			return
		}
		if len(invitations) == 1 {
			invitation = invitations[0]
		}
		reader, ok := service.(claimResultReader6568)
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "claim_unavailable", "read-only claim result unavailable", nil)
			return
		}
		claim, found, err := reader.GetClaimResultByKey6568(r.Context(), faucet.ClaimRequest{
			Address: address, TokenID: values["token_id"], CampaignID: values["campaign_id"],
			InvitationCode: invitation, IdempotencyKey: key,
		})
		if err != nil || r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "claim_unavailable", "claim result unavailable", nil)
			return
		}
		if !found {
			WriteError(w, r, http.StatusNotFound, "claim_not_found", "claim not found", nil)
			return
		}
		WriteJSON(w, http.StatusOK, claim)
	}
}

func parseClaimResultQuery6568(r *http.Request) (map[string]string, error) {
	// URL.Query discards parse errors. ParseForm would merge a request body,
	// so parse RawQuery directly and preserve malformed rejection.
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, 3)
	for key, values := range values {
		if (key != "address" && key != "token_id" && key != "campaign_id") || len(values) != 1 ||
			!canonicalLookupValue6568(values[0]) {
			return nil, errors.New("noncanonical claim result query")
		}
		out[key] = values[0]
	}
	if out["address"] == "" {
		return nil, errors.New("claim recipient is required")
	}
	return out, nil
}

func writeClaimCommittedError6568(w http.ResponseWriter, r *http.Request, err error, logger *observability.Logger, diagnostic *claimDiagnosticTrace6488) bool {
	var committed *faucet.ClaimCommittedError6568
	if !errors.As(err, &committed) || committed == nil || !safeCommittedClaimID6568(committed.ClaimID) {
		return false
	}
	if logger != nil {
		fields := map[string]any{"request_id": walletSafeRequestID6560(RequestID(r)), "correlation_id": walletSafeRequestID6560(CorrelationID(r))}
		stage := "unknown"
		if committed.Stage == "enqueue" || committed.Stage == "readback" {
			stage = committed.Stage
		}
		fields["postcommit_stage"] = stage
		class, primary, extended := claimFailureClass6568(err)
		fields["postcommit_error_class"] = class
		fields["sqlite_primary"] = primary
		fields["sqlite_extended"] = extended
		for key, value := range diagnostic.fields() {
			fields[key] = value
		}
		fields["claim_id"] = committed.ClaimID
		fields["event"] = "claim_committed_result_unavailable"
		fields["error_code"] = "claim_unavailable"
		logger.Error("claim committed; result recovery required", fields)
	}
	WriteError(w, r, http.StatusServiceUnavailable, "claim_unavailable", "claim committed; recover its existing result", map[string]any{
		"claim_id": committed.ClaimID, "outcome": "claim_committed", "recovery_required": true,
	})
	return true
}

// claimFailureClass6568 records fixed categories and numeric SQLite codes only.
// Raw driver/error messages can contain SQL values and are never logged here.
func claimFailureClass6568(err error) (class string, primary, extended int) {
	class = "other"
	switch {
	case errors.Is(err, context.Canceled):
		class = "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		class = "context_deadline"
	case errors.Is(err, domain.ErrNotFound):
		class = "inconsistent_state"
	}
	var coded interface{ Code() int }
	if errors.As(err, &coded) {
		v := coded.Code()
		if v >= 0 && v <= 65535 {
			extended, primary = v, v&255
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
	return
}

func canonicalLookupValue6568(value string) bool {
	if len(value) > 128 {
		return false
	}
	for _, c := range []byte(value) {
		if c <= 0x20 || c >= 0x7f {
			return false
		}
	}
	return true
}

func safeCommittedClaimID6568(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for _, c := range []byte(id) {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

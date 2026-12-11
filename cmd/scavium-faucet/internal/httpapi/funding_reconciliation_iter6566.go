package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
)

// The only side effect of this owner-signed GET is consuming the existing
// one-use challenge. It never broadcasts, credits or updates funding tables.
func handleWalletFundingReconciliation6566(read faucet.ReadService, p *funding.Processor, origins []string, campaignID, hashRaw string, loggers ...*observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if p == nil {
			WriteError(w, r, http.StatusServiceUnavailable, "campaign_funding_unavailable", "campaign funding unavailable", nil)
			return
		}
		if !allowWalletOrigin(w, r, origins) {
			return
		}
		query := r.URL.Query()
		assets := query["asset"]
		if len(assets) != 1 || (assets[0] != "erc20" && assets[0] != "scv") || !strictFundingHash6566(hashRaw) || !strictFundingPath6566(campaignID) {
			WriteError(w, r, http.StatusBadRequest, "invalid_funding_reconciliation", "invalid funding reconciliation query", nil)
			return
		}
		ownerRaw, challenge, signature, err := ownerCampaignProofQuery3923(r)
		if err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_wallet_proof_query", "invalid wallet proof query", nil)
			return
		}
		owner, ok := parseHexAddress(ownerRaw)
		if !ok || owner == (common.Address{}) {
			WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
			return
		}
		if !verifyWalletOwnerProof(w, r, read, owner, challenge, signature, loggers...) {
			return
		}
		start := time.Now()
		result, err := p.ReconcileDeposit6566(r.Context(), owner, campaignID, assets[0], common.HexToHash(hashRaw))
		if err != nil {
			fundingReconciliationDiagnostic6566(loggers, r, err, time.Since(start))
			switch {
			case errors.Is(err, funding.ErrNotOwner), errors.Is(err, domain.ErrNotFound):
				WriteError(w, r, http.StatusNotFound, "campaign_not_found", "campaign not found", nil)
			case errors.Is(err, funding.ErrDepositAttributionConflict6566):
				WriteError(w, r, http.StatusConflict, "funding_deposit_attribution_conflict", "funding deposit attribution conflict", nil)
			case errors.Is(err, funding.ErrInvalidDeposit):
				WriteError(w, r, http.StatusBadRequest, "invalid_funding_reconciliation", "invalid funding reconciliation query", nil)
			default:
				WriteError(w, r, http.StatusServiceUnavailable, "campaign_funding_unavailable", "funding reconciliation temporarily unavailable", nil)
			}
			return
		}
		WriteJSON(w, http.StatusOK, result)
	}
}

func strictFundingHash6566(raw string) bool {
	if len(raw) != 66 || !strings.HasPrefix(raw, "0x") {
		return false
	}
	for _, ch := range raw[2:] {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F') {
			return false
		}
	}
	return common.HexToHash(raw) != (common.Hash{})
}

func strictFundingPath6566(id string) bool {
	if len(id) == 0 || len(id) > 128 || strings.TrimSpace(id) != id {
		return false
	}
	for _, ch := range id {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_' || ch == '.') {
			return false
		}
	}
	return true
}

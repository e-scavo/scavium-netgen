package httpapi

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
)

type walletFundingDepositRequest6562 struct {
	OwnerAddress      string `json:"owner_address"`
	WalletChallengeID string `json:"wallet_challenge_id"`
	WalletSignature   string `json:"wallet_signature"`
	TxHash            string `json:"tx_hash"`
	Asset             string `json:"asset"`
	PolicyRevision    string `json:"policy_revision,omitempty"`
	PolicyExpiresAt   string `json:"policy_expires_at,omitempty"`
}

// handleWalletFundingDispatch6562 is routed only for /funding and
// /funding/deposits. Legacy owner CRUD endpoints remain exactly unchanged.
func handleWalletFundingDispatch6562(read faucet.ReadService, p *funding.Processor, allowedOrigins []string, id string, loggers ...*observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tail := strings.TrimSuffix(r.URL.Path, "/")
		deposit := strings.HasSuffix(tail, "/funding/deposits")
		if (deposit && r.Method != http.MethodPost) || (!deposit && r.Method != http.MethodGet) {
			allow := http.MethodGet
			if deposit {
				allow = http.MethodPost
			}
			w.Header().Set("Allow", allow)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if p == nil {
			WriteError(w, r, http.StatusServiceUnavailable, "campaign_funding_unavailable", "campaign funding unavailable", nil)
			return
		}
		if !allowWalletOrigin(w, r, allowedOrigins) {
			return
		}
		if !deposit {
			ownerRaw, challenge, signature, err := ownerCampaignProofQuery3923(r)
			if err != nil {
				WriteError(w, r, http.StatusBadRequest, "invalid_wallet_proof_query", "invalid wallet proof query", nil)
				return
			}
			owner, ok := parseHexAddress(ownerRaw)
			if !ok {
				WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
				return
			}
			if !verifyWalletOwnerProof(w, r, read, owner, challenge, signature, loggers...) {
				return
			}
			snapshot, err := p.Read(r.Context(), owner, id)
			if err != nil {
				writeFundingError6562(w, r, err)
				return
			}
			writeFundingSnapshot6572(w, r, http.StatusOK, snapshot)
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		var req walletFundingDepositRequest6562
		if err := decodeJSONBody(w, r, &req); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		owner, ok := parseHexAddress(req.OwnerAddress)
		if !ok {
			WriteError(w, r, http.StatusBadRequest, "invalid_owner_address", "invalid owner address", nil)
			return
		}
		_, hashErr := hex.DecodeString(strings.TrimPrefix(req.TxHash, "0x"))
		if !common.IsHexAddress(req.OwnerAddress) || !strings.HasPrefix(req.TxHash, "0x") || len(req.TxHash) != 66 || hashErr != nil || req.Asset != "erc20" && req.Asset != "scv" {
			WriteError(w, r, http.StatusBadRequest, "invalid_funding_deposit", "invalid funding deposit", nil)
			return
		}
		// Challenge preflight stops unauthenticated callers from consuming RPC work.
		check, ok := read.(interface {
			CheckWalletProof(context.Context, common.Address, string, string) error
		})
		if !ok {
			walletInfraDiagnostic6560(loggers, r, "proof.adapter_missing", errors.New("adapter not available"), 0)
			WriteError(w, r, http.StatusServiceUnavailable, "wallet_proof_unavailable", "wallet proof unavailable", nil)
			return
		}
		started6563 := time.Now()
		if err := check.CheckWalletProof(r.Context(), owner, req.WalletChallengeID, req.WalletSignature); err != nil {
			if errors.Is(err, faucet.ErrClaimRejected) || errors.Is(err, faucet.ErrWalletChallengeInvalid) || errors.Is(err, domain.ErrWalletChallengeInvalid) {
				WriteError(w, r, http.StatusUnauthorized, "invalid_wallet_proof", "invalid wallet proof", nil)
			} else {
				walletInfraDiagnostic6560(loggers, r, "proof.verify", err, time.Since(started6563))
				WriteError(w, r, http.StatusServiceUnavailable, "wallet_proof_unavailable", "wallet proof unavailable", nil)
			}
			return
		}
		started6565 := time.Now()
		snap, err := p.RegisterWithPolicy6564(r.Context(), owner, id, req.WalletChallengeID, req.WalletSignature, common.HexToHash(req.TxHash), req.Asset, req.PolicyRevision, req.PolicyExpiresAt)
		if err != nil {
			fundingDepositDiagnostic6565(loggers, r, err, time.Since(started6565))
			writeFundingError6562(w, r, err)
			return
		}
		writeFundingSnapshot6572(w, r, http.StatusCreated, snap)
	}
}

func writeFundingError6562(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, funding.ErrPolicyStale):
		WriteError(w, r, http.StatusConflict, "funding_policy_stale", "funding policy stale; refresh signed funding view", nil)
	case errors.Is(err, funding.ErrAlreadyCredited):
		WriteError(w, r, http.StatusConflict, "funding_deposit_already_credited", "funding deposit already credited", nil)
	case errors.Is(err, funding.ErrNotOwner), errors.Is(err, domain.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "campaign_not_found", "campaign not found", nil)
	case errors.Is(err, funding.ErrInvalidDeposit):
		WriteError(w, r, http.StatusUnprocessableEntity, "funding_deposit_invalid", "funding deposit invalid", nil)
	case errors.Is(err, funding.ErrNotConfirmed):
		WriteError(w, r, http.StatusConflict, "funding_deposit_unconfirmed", "funding deposit awaiting confirmations", nil)
	case errors.Is(err, domain.ErrWalletChallengeInvalid), errors.Is(err, faucet.ErrWalletChallengeInvalid):
		WriteError(w, r, http.StatusUnauthorized, "invalid_wallet_proof", "invalid wallet proof", nil)
	default:
		WriteError(w, r, http.StatusServiceUnavailable, "campaign_funding_unavailable", "campaign funding temporarily unavailable", nil)
	}
}

func routeWalletFunding6562(read faucet.ReadService, svc admin.AdminService, trusted string, origins []string, prefix string, p *funding.Processor, loggers ...*observability.Logger) http.HandlerFunc {
	fallback := handleWalletOwnerCampaignDispatch(read, svc, trusted, origins, prefix, loggers...)
	return func(w http.ResponseWriter, r *http.Request) {
		tail := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/")
		parts := strings.Split(tail, "/")
		if len(parts) == 2 && parts[0] != "" && (parts[1] == "invitations" || parts[1] == "allowlist" || parts[1] == "claims") {
			handleOwnerCatalog6569(read, origins, parts[1], parts[0])(w, r)
			return
		}
		if len(parts) >= 2 && parts[0] != "" && parts[1] == "funding" {
			if len(parts) == 4 && parts[2] == "deposits" {
				handleWalletFundingReconciliation6566(read, p, origins, parts[0], parts[3], loggers...)(w, r)
				return
			}
			if len(parts) == 2 || len(parts) == 3 && parts[2] == "deposits" {
				handleWalletFundingDispatch6562(read, p, origins, parts[0], loggers...)(w, r)
				return
			}
			handleNotFound(w, r)
			return
		}
		if r.Method == http.MethodPut && len(parts) == 1 && parts[0] != "" && p != nil {
			if !activationFundingPreflight6562(w, r, read, p, parts[0]) {
				return
			}
		}
		fallback(w, r)
	}
}

// An owner cannot activate an unfunded Wallet ERC20 campaign or enlarge a
// funded campaign beyond confirmed token+gas deposits. This is a read-only
// preflight, not a substitute for the sender's live-balance gate.
func activationFundingPreflight6562(w http.ResponseWriter, r *http.Request, read faucet.ReadService, p *funding.Processor, id string) bool {
	if r.Body == nil {
		return true
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 65537))
	if err != nil {
		return false
	}
	r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if len(raw) > 65536 {
		return true
	} // legacy handler reports oversized/invalid body
	var body walletOwnerCampaignRequest
	if json.Unmarshal(raw, &body) != nil || !body.Enabled {
		return true
	}
	owner, ok := parseHexAddress(body.OwnerAddress)
	if !ok {
		return true
	}
	identity, err := p.Repo.FundingCampaign(r.Context(), owner, id)
	if err != nil {
		return true
	} // normal owner handler hides resource presence
	if identity.TokenSource != "wallet_registration" || identity.TokenType != "erc20" {
		return true
	}
	proof, ok := read.(interface {
		CheckWalletProof(context.Context, common.Address, string, string) error
	})
	if !ok {
		WriteError(w, r, http.StatusServiceUnavailable, "wallet_proof_unavailable", "wallet proof unavailable", nil)
		return false
	}
	if proof.CheckWalletProof(r.Context(), owner, body.WalletChallengeID, body.WalletSignature) != nil {
		return true
	} // original auth maps 401/503
	snap, err := p.Read(r.Context(), owner, id)
	if err != nil {
		writeFundingError6562(w, r, err)
		return false
	}
	budget, ok := new(big.Int).SetString(strings.TrimSpace(body.BudgetWei), 10)
	if !ok || budget.Sign() <= 0 || budget.BitLen() > 256 {
		WriteError(w, r, http.StatusConflict, "campaign_funding_required", "budget must be finite and funded", nil)
		return false
	}
	tokenCredited, ok := new(big.Int).SetString(snap.TokenCreditedWei, 10)
	if !ok {
		return false
	}
	gasCredited, ok := new(big.Int).SetString(snap.GasCreditedWei, 10)
	if !ok {
		return false
	}
	perClaim := identity.PerClaimWei
	if perClaim == nil || perClaim.Sign() <= 0 {
		return false
	}
	requiredClaims := new(big.Int).Add(budget, new(big.Int).Sub(perClaim, big.NewInt(1)))
	requiredClaims.Div(requiredClaims, perClaim)
	quote, ok := new(big.Int).SetString(snap.NextClaimGasCeilingWei, 10)
	if !ok || quote.Sign() <= 0 {
		return false
	}
	requiredGas := new(big.Int).Mul(requiredClaims, quote)
	if !snap.Solvent || tokenCredited.Cmp(budget) < 0 || gasCredited.Cmp(requiredGas) < 0 {
		WriteError(w, r, http.StatusConflict, "campaign_funding_required", "campaign requires verified token and gas funding", nil)
		return false
	}
	return true
}

func writeFundingSnapshot6572(w http.ResponseWriter, r *http.Request, status int, s funding.Snapshot) {
	if r.Context().Value(legacyFundingLifecycle6572{}) == true {
		WriteJSON(w, status, struct {
			funding.Snapshot
			OwnerLifecycle map[string]string `json:"owner_lifecycle"`
		}{s, map[string]string{"version": "6572", "mode": "legacy", "state": "legacy", "reason": "legacy_policy"}})
		return
	}
	WriteJSON(w, status, s)
}

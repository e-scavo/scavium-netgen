package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
)

type registrationReverifyHTTP6571 interface {
	ReverifyRegistration6571(context.Context, string, common.Address, string, string) (domain.FaucetTokenRegistration, error)
}

type reverifyBody6571 struct {
	OwnerAddress      string `json:"owner_address"`
	WalletChallengeID string `json:"wallet_challenge_id"`
	WalletSignature   string `json:"wallet_signature"`
}

func handleRegistrationReverify6571(read faucet.ReadService, origins []string, prefix string, logger *observability.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id, ok := reverifyRegistrationID6571(r.URL.Path, prefix)
		if !ok {
			handleNotFound(w, r)
			return
		}
		if !catalogMethod6569(w, r, "POST") || !allowWalletOrigin(w, r, origins) || !requireJSONContentType(w, r) {
			return
		}
		if r.URL.RawQuery != "" {
			ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
			return
		}
		var body reverifyBody6571
		if err := decodeCatalogJSON6569(w, r, &body); err != nil {
			WriteError(w, r, 400, "invalid_json", "invalid JSON body", nil)
			return
		}
		owner, ok := parseHexAddress(body.OwnerAddress)
		if !ok || owner == (common.Address{}) || body.WalletChallengeID == "" || body.WalletSignature == "" {
			ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
			return
		}
		start := time.Now()
		ctx, trace := faucet.WithRegistrationTrace6570(r.Context())
		diagnostic := func(stage string, err error, outcome string) {
			registrationDiagnostic6570([]*observability.Logger{logger}, r, trace, stage, err, outcome, time.Since(start))
		}
		svc, ok := read.(registrationReverifyHTTP6571)
		if !ok {
			err := errors.New("reverify adapter unavailable")
			diagnostic("http.submitter.binding", err, "failed")
			ownerCatalogError6569(w, r, err)
			return
		}
		reg, err := svc.ReverifyRegistration6571(ctx, id, owner, body.WalletChallengeID, body.WalletSignature)
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			diagnostic("http.reverify", err, "failed")
			ownerCatalogError6569(w, r, err)
			return
		}
		// Return only the owner DTO, not private challenge or transport fields.
		budget := ""
		if reg.DailyBudgetWei != nil {
			budget = reg.DailyBudgetWei.String()
		}
		if reg.ID != id || reg.OwnerAddress != owner || reg.Status != domain.TokenRegistrationApproved || reg.AmountWei == nil {
			err = errors.New("invalid reverify result")
			diagnostic("http.reverify", err, "unavailable")
			ownerCatalogError6569(w, r, err)
			return
		}
		v := domain.OwnerRegistration6569{ID: reg.ID, TokenID: reg.TokenID, Symbol: reg.Symbol, Name: reg.Name, Address: reg.Address.Hex(), TokenType: string(reg.Type), Decimals: reg.Decimals, AmountWei: reg.AmountWei.String(), DailyBudgetWei: budget, Status: string(reg.Status), Reason: reg.Reason, CreatedAt: reg.CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: reg.UpdatedAt.UTC().Format(time.RFC3339Nano)}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err = json.NewEncoder(w).Encode(v); err == nil {
			err = flushRegistrationResponse6571(w)
		}
		if err != nil {
			diagnostic("http.response.write", err, "unavailable")
			return
		}
		diagnostic("http.reverify", nil, "approved")
	}
}

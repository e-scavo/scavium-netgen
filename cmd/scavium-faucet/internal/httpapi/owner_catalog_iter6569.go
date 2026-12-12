package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type ownerCatalogHTTP6569 interface {
	DiscoveryTokens6569(context.Context, int, int) ([]domain.CatalogToken6569, error)
	DiscoveryCampaigns6569(context.Context, string, int, int, *common.Address) ([]domain.CatalogCampaign6569, error)
	OwnerTokens6569(context.Context, common.Address, int, int) ([]domain.CatalogToken6569, error)
	OwnerRegistrations6569(context.Context, common.Address, int, int) ([]domain.OwnerRegistration6569, error)
	OwnerCampaignResource6569(context.Context, common.Address, string, string, int, int) (any, error)
	OwnerMutate6569(context.Context, common.Address, string, string, domain.OwnerResourceRequest6569) (bool, error)
	ModeratePublication6569(context.Context, string, string, string, string) (domain.CatalogToken6569, error)
	PublicationByID6569(context.Context, string) (domain.CatalogToken6569, error)
}

func ownerCatalogError6569(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrOwnerResourceInvalid6569):
		WriteError(w, r, 400, "invalid_owner_resource", "invalid resource request", nil)
	case errors.Is(err, domain.ErrNotFound):
		WriteError(w, r, 404, "resource_not_found", "resource not found", nil)
	case errors.Is(err, domain.ErrOwnerResourceConflict6569):
		WriteError(w, r, 409, "resource_conflict", "resource changed or policy does not allow this operation", nil)
	case errors.Is(err, domain.ErrWalletChallengeInvalid) || errors.Is(err, faucet.ErrClaimRejected):
		WriteError(w, r, 401, "invalid_wallet_proof", "invalid wallet proof", nil)
	default:
		WriteError(w, r, 503, "owner_catalog_unavailable", "resource temporarily unavailable", nil)
	}
}
func catalogPage6569(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit, e := ownerCampaignLimit3920(r)
	if e != nil {
		ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
		return 0, 0, false
	}
	offset, e := ownerCampaignOffset3917(r)
	if e != nil || offset > 1000000 {
		ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
		return 0, 0, false
	}
	return limit, offset, true
}
func catalogQuery6569(r *http.Request, keys ...string) bool {
	q, e := url.ParseQuery(r.URL.RawQuery)
	if e != nil {
		return false
	}
	allowed := map[string]bool{}
	for _, key := range keys {
		allowed[key] = true
	}
	for key, v := range q {
		if !allowed[key] || len(v) != 1 || v[0] == "" {
			return false
		}
	}
	return true
}
func catalogMethod6569(w http.ResponseWriter, r *http.Request, allow string) bool {
	for _, m := range strings.Split(allow, ", ") {
		if r.Method == m {
			return true
		}
	}
	w.Header().Set("Allow", allow)
	WriteError(w, r, 405, "method_not_allowed", "method not allowed", nil)
	return false
}
func handleDiscovery6569(read faucet.ReadService, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !catalogMethod6569(w, r, "GET") {
			return
		}
		if kind == "tokens" && !catalogQuery6569(r, "limit", "offset") || kind == "campaigns" && !catalogQuery6569(r, "token_id", "address", "limit", "offset") {
			ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
			return
		}
		limit, offset, ok := catalogPage6569(w, r)
		if !ok {
			return
		}
		svc, ok := read.(ownerCatalogHTTP6569)
		if !ok {
			ownerCatalogError6569(w, r, errors.New("adapter unavailable"))
			return
		}
		if kind == "tokens" {
			result, err := svc.DiscoveryTokens6569(r.Context(), limit, offset)
			if err == nil {
				err = r.Context().Err()
			}
			if err != nil {
				ownerCatalogError6569(w, r, err)
				return
			}
			WriteJSON(w, 200, map[string]any{"tokens": result})
			return
		}
		token := r.URL.Query().Get("token_id")
		if !compatID6564.MatchString(token) {
			ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
			return
		}
		var address *common.Address
		if raw := r.URL.Query().Get("address"); raw != "" {
			v, ok := parseHexAddress(raw)
			if !ok || v == (common.Address{}) {
				ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
				return
			}
			address = &v
		}
		result, err := svc.DiscoveryCampaigns6569(r.Context(), token, limit, offset, address)
		if err == nil {
			err = r.Context().Err()
		}
		if err != nil {
			ownerCatalogError6569(w, r, err)
			return
		}
		WriteJSON(w, 200, map[string]any{"campaigns": result})
	}
}

type ownerResourceBody6569 struct {
	OwnerAddress      string `json:"owner_address"`
	WalletChallengeID string `json:"wallet_challenge_id"`
	WalletSignature   string `json:"wallet_signature"`
	domain.OwnerResourceRequest6569
}

func handleOwnerCatalog6569(read faucet.ReadService, origins []string, kind, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		methods := "GET"
		if kind == "token" {
			methods = "PUT"
		} else if kind == "invitations" || kind == "allowlist" {
			methods = "GET, POST"
		}
		if !catalogMethod6569(w, r, methods) {
			return
		}
		if id != "" && !compatID6564.MatchString(id) {
			handleNotFound(w, r)
			return
		}
		if !allowWalletOrigin(w, r, origins) {
			return
		}
		svc, ok := read.(ownerCatalogHTTP6569)
		if !ok {
			ownerCatalogError6569(w, r, errors.New("adapter unavailable"))
			return
		}
		if r.Method == "GET" {
			if !catalogQuery6569(r, "owner_address", "wallet_challenge_id", "wallet_signature", "limit", "offset") {
				ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
				return
			}
			ownerRaw, challenge, signature, e := ownerCampaignProofQuery3923(r)
			owner, ok := parseHexAddress(ownerRaw)
			if e != nil || !ok || owner == (common.Address{}) {
				ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
				return
			}
			limit, offset, ok := catalogPage6569(w, r)
			if !ok {
				return
			}
			if !verifyWalletOwnerProof(w, r, read, owner, challenge, signature) {
				return
			}
			var data any
			switch kind {
			case "tokens":
				data, e = svc.OwnerTokens6569(r.Context(), owner, limit, offset)
			case "registrations":
				data, e = svc.OwnerRegistrations6569(r.Context(), owner, limit, offset)
			default:
				data, e = svc.OwnerCampaignResource6569(r.Context(), owner, id, kind, limit, offset)
			}
			if e == nil {
				e = r.Context().Err()
			}
			if e != nil {
				ownerCatalogError6569(w, r, e)
				return
			}
			WriteJSON(w, 200, map[string]any{kind: data})
			return
		}
		if r.URL.RawQuery != "" {
			ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
			return
		}
		if !requireJSONContentType(w, r) {
			return
		}
		var req ownerResourceBody6569
		if e := decodeCatalogJSON6569(w, r, &req); e != nil {
			WriteError(w, r, 400, "invalid_json", "invalid JSON body", nil)
			return
		}
		owner, ok := parseHexAddress(req.OwnerAddress)
		if !ok || owner == (common.Address{}) || req.WalletChallengeID == "" || req.WalletSignature == "" {
			ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
			return
		}
		req.Kind, req.Target = kind, id
		if e := sqlite.ValidateOwnerResource6569(req.OwnerResourceRequest6569); e != nil {
			ownerCatalogError6569(w, r, e)
			return
		}
		replay, e := svc.OwnerMutate6569(r.Context(), owner, req.WalletChallengeID, req.WalletSignature, req.OwnerResourceRequest6569)
		if e == nil {
			e = r.Context().Err()
		}
		if e != nil {
			ownerCatalogError6569(w, r, e)
			return
		}
		WriteJSON(w, 200, map[string]any{"status": "ok", "replayed": replay})
	}
}
func handleOwnerTokenPath6569(read faucet.ReadService, origins []string, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, prefix)
		if !compatID6564.MatchString(id) {
			handleNotFound(w, r)
			return
		}
		handleOwnerCatalog6569(read, origins, "token", id)(w, r)
	}
}

type moderatePublicationBody6569 struct {
	TokenID           string `json:"token_id"`
	Action            string `json:"action"`
	ExpectedUpdatedAt string `json:"expected_updated_at"`
}

func handleAdminPublication6569(read faucet.ReadService, trusted string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !catalogMethod6569(w, r, "GET, PUT") {
			return
		}
		svc, ok := read.(ownerCatalogHTTP6569)
		if !ok {
			ownerCatalogError6569(w, r, errors.New("adapter unavailable"))
			return
		}
		var v domain.CatalogToken6569
		var e error
		if r.Method == "GET" {
			id := r.URL.Query().Get("token_id")
			if !catalogQuery6569(r, "token_id") || !compatID6564.MatchString(id) {
				ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
				return
			}
			v, e = svc.PublicationByID6569(r.Context(), id)
		} else {
			if r.URL.RawQuery != "" {
				ownerCatalogError6569(w, r, domain.ErrOwnerResourceInvalid6569)
				return
			}
			if !requireJSONContentType(w, r) {
				return
			}
			var req moderatePublicationBody6569
			if e := decodeCatalogJSON6569(w, r, &req); e != nil {
				WriteError(w, r, 400, "invalid_json", "invalid JSON body", nil)
				return
			}
			v, e = svc.ModeratePublication6569(r.Context(), req.TokenID, req.Action, actorFromRequest(r, trusted), req.ExpectedUpdatedAt)
		}
		if e == nil {
			e = r.Context().Err()
		}
		if e != nil {
			ownerCatalogError6569(w, r, e)
			return
		}
		WriteJSON(w, 200, v)
	}
}

func decodeCatalogJSON6569(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONRequestBodyBytes))
	d.DisallowUnknownFields()
	return decodeNoTrailingTokens(d, v)
}

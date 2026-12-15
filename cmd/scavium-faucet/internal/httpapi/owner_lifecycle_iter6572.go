package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
)

type lifecycleHTTPDiagnosticKey6572 struct{}
type lifecycleHTTPDiagnostic6572 struct {
	code              string
	primary, extended int
	flushFailed       bool
}

// Log only finite route stages, status, timing, safe SQLite codes and RPC counts.
// A flush failure is never reported as a failed business commit.
func beginLifecycleDiagnostic6572(w http.ResponseWriter, r *http.Request, log *observability.Logger, stage string) (http.ResponseWriter, *http.Request, func()) {
	if log == nil {
		return w, r, func() {}
	}
	started := time.Now()
	ctx, trace := observability.WithLifecycleRPCTrace6572(r.Context())
	d := &lifecycleHTTPDiagnostic6572{code: "none"}
	r = r.WithContext(context.WithValue(ctx, lifecycleHTTPDiagnosticKey6572{}, d))
	rec := &statusRecorder{ResponseWriter: w}
	return rec, r, func() {
		status := rec.status
		if status == 0 {
			status = 200
		}
		calls, ms := trace.Counts()
		log.Info("owner lifecycle diagnostic 6572", map[string]any{"request_id": walletSafeRequestID6560(RequestID(r)), "operation": stage, "status": status, "error_code": d.code, "sqlite_primary": d.primary, "sqlite_extended": d.extended, "elapsed_ms": time.Since(started).Milliseconds(), "rpc_calls": calls, "rpc_elapsed_ms": ms, "response_flush_failed": d.flushFailed})
	}
}
func lifecycleFlush6572(w http.ResponseWriter, r *http.Request) {
	if err := flushRegistrationResponse6571(w); err != nil {
		if d, ok := r.Context().Value(lifecycleHTTPDiagnosticKey6572{}).(*lifecycleHTTPDiagnostic6572); ok {
			d.flushFailed = true
		}
	}
}
func ownerLifecycleError6572(w http.ResponseWriter, r *http.Request, e error) {
	status, code := sqlite.OwnerLifecycleHTTPError6572(e)
	if d, ok := r.Context().Value(lifecycleHTTPDiagnosticKey6572{}).(*lifecycleHTTPDiagnostic6572); ok {
		d.code = code
		var coded interface{ Code() int }
		if errors.As(e, &coded) && coded.Code() >= 0 && coded.Code() <= 65535 {
			d.extended = coded.Code()
			d.primary = d.extended & 255
		}
	}
	WriteError(w, r, status, code, strings.ReplaceAll(code, "_", " "), nil)
}
func ownerLifecyclePath6572(p string) string {
	return strings.TrimPrefix(strings.TrimPrefix(strings.Replace(p, "/api/v1/faucet/", "/api/v1/", 1), "/api/v1/"), "wallet/")
}
func ownerLifecycleBody6572(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if !requireJSONContentType(w, r) {
		return nil, false
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 65537))
	if e != nil || len(b) > 65536 {
		WriteError(w, r, 400, "invalid_json", "invalid JSON body", nil)
		return nil, false
	}
	return b, true
}
func ownerLifecycleAddress6572(s string) (common.Address, bool) {
	if len(s) != 42 || !strings.HasPrefix(s, "0x") || !common.IsHexAddress(s) {
		return common.Address{}, false
	}
	a := common.HexToAddress(s)
	return a, a != (common.Address{})
}
func ownerLifecycleGetProof6572(w http.ResponseWriter, r *http.Request, deps Dependencies, extra ...string) (common.Address, bool) {
	keys := append([]string{"owner_address", "wallet_challenge_id", "wallet_signature"}, extra...)
	if !catalogQuery6569(r, keys...) {
		WriteError(w, r, 400, "invalid_owner_resource", "invalid query", nil)
		return common.Address{}, false
	}
	raw, ch, sig, e := ownerCampaignProofQuery3923(r)
	a, ok := ownerLifecycleAddress6572(raw)
	if e != nil || !ok {
		WriteError(w, r, 400, "invalid_owner_resource", "invalid owner", nil)
		return a, false
	}
	return a, verifyWalletOwnerProof(w, r, deps.ReadService, a, ch, sig, deps.Logger)
}
func ownerLifecycleOperationFields6572(op string) []string {
	commonFields := []string{"request_key"}
	switch op {
	case "campaign_create":
		return append(commonFields, "id", "token_id", "name", "scope", "budget_wei", "enabled", "starts_at", "ends_at", "expected_token_version")
	case "campaign_update":
		return append(ownerLifecycleOperationFields6572("campaign_create"), "expected_updated_at", "expected_version")
	case "campaign_disable", "campaign_enable_verified":
		return append(commonFields, "expected_version", "expected_token_version")
	case "token_disable":
		return append(commonFields, "expected_version")
	case "token_enable_verified":
		return append(commonFields, "expected_version", "campaign_id", "expected_campaign_version")
	case "funding_deposit":
		return append(commonFields, "asset", "tx_hash", "policy_revision", "policy_expires_at", "origin_policy_id", "policy_id")
	}
	return nil
}
func ownerLifecycleExecute6572(w http.ResponseWriter, r *http.Request, a *sqlite.OwnerLifecycle6572, op, resource string, raw []byte) {
	var fields map[string]json.RawMessage
	if ownerintent.StrictJSON(raw, &fields) != nil || len(r.URL.RawQuery) > 0 {
		WriteError(w, r, 400, "invalid_json", "invalid JSON body", nil)
		return
	}
	required := append(ownerLifecycleOperationFields6572(op), "owner_address", "wallet_challenge_id", "wallet_signature")
	if len(fields) != len(required) {
		WriteError(w, r, 400, "invalid_intent", "invalid intent fields", nil)
		return
	}
	body := map[string]string{}
	for _, k := range required {
		v, ok := fields[k]
		if !ok {
			WriteError(w, r, 400, "invalid_intent", "missing intent field", nil)
			return
		}
		if k == "enabled" {
			if string(v) == "true" {
				WriteError(w, r, 409, "verified_activation_required", "verified activation required", nil)
				return
			}
			if string(v) != "false" {
				WriteError(w, r, 400, "invalid_intent", "invalid enabled", nil)
				return
			}
			body[k] = "false"
			continue
		}
		var value string
		if json.Unmarshal(v, &value) != nil || len(v) == 0 || v[0] != '"' {
			WriteError(w, r, 400, "invalid_intent", "invalid field type", nil)
			return
		}
		body[k] = value
	}
	owner, ok := ownerLifecycleAddress6572(body["owner_address"])
	if !ok {
		WriteError(w, r, 400, "invalid_intent", "invalid owner", nil)
		return
	}
	ch, sig := body["wallet_challenge_id"], body["wallet_signature"]
	delete(body, "owner_address")
	delete(body, "wallet_challenge_id")
	delete(body, "wallet_signature")
	if !strings.HasPrefix(ch, "wch_int_") {
		WriteError(w, r, 401, "invalid_wallet_intent_proof", "invalid wallet intent proof", nil)
		return
	}
	if op == "campaign_create" {
		resource = body["id"]
	}
	if !compatID6564.MatchString(resource) {
		WriteError(w, r, 400, "invalid_intent", "invalid resource", nil)
		return
	}
	if v, ok := body["tx_hash"]; ok {
		body["tx_hash"] = strings.ToLower(v)
	}
	out, e := a.Execute(r.Context(), owner, ch, sig, op, resource, body)
	if e != nil {
		ownerLifecycleError6572(w, r, e)
		return
	}
	status := 200
	if op == "campaign_create" || op == "funding_deposit" {
		status = 201
	}
	WriteJSON(w, status, out)
	lifecycleFlush6572(w, r)
}

// All shared routes dispatch by actual durable mode, never by client proof
// choice alone. Legacy endpoints remain available on their existing contracts.
type legacyFundingLifecycle6572 struct{}

func ownerLifecycleWallet6572(deps Dependencies, legacy http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := deps.OwnerLifecycle6572
		if a == nil {
			legacy(w, r)
			return
		}
		path := ownerLifecyclePath6572(r.URL.Path)
		parts := strings.Split(path, "/")
		w.Header().Set("Cache-Control", "no-store")
		if path == "intent-challenge" {
			w, r, finish := beginLifecycleDiagnostic6572(w, r, deps.Logger, "intent_issue")
			defer finish()
			if !catalogMethod6569(w, r, "POST") || !allowWalletOrigin(w, r, deps.WalletAllowedOrigins) {
				return
			}
			raw, ok := ownerLifecycleBody6572(w, r)
			if !ok {
				return
			}
			var in struct {
				Owner  string             `json:"owner_address"`
				ID     string             `json:"wallet_challenge_id"`
				Sig    string             `json:"wallet_signature"`
				Intent ownerintent.Intent `json:"intent"`
			}
			if r.URL.RawQuery != "" || ownerintent.StrictJSON(raw, &in) != nil {
				WriteError(w, r, 400, "invalid_intent", "invalid intent", nil)
				return
			}
			owner, ok := ownerLifecycleAddress6572(in.Owner)
			if !ok {
				WriteError(w, r, 400, "invalid_intent", "invalid owner", nil)
				return
			}
			out, e := a.Issue(r.Context(), owner, in.ID, in.Sig, in.Intent)
			if e != nil {
				ownerLifecycleError6572(w, r, e)
				return
			}
			WriteJSON(w, 201, out)
			lifecycleFlush6572(w, r)
			return
		}
		if len(parts) == 2 && parts[0] == "operations" {
			w, r, finish := beginLifecycleDiagnostic6572(w, r, deps.Logger, "operation_recovery")
			defer finish()
			if !catalogMethod6569(w, r, "GET") || !allowWalletOrigin(w, r, deps.WalletAllowedOrigins) {
				return
			}
			if !ownerintent.ValidKey(parts[1]) {
				WriteError(w, r, 400, "invalid_request_key", "invalid request key", nil)
				return
			}
			owner, ok := ownerLifecycleGetProof6572(w, r, deps)
			if !ok {
				return
			}
			out, e := a.Recover(r.Context(), owner, parts[1])
			if e != nil {
				ownerLifecycleError6572(w, r, e)
				return
			}
			WriteJSON(w, 200, out)
			return
		}
		if (path == "tokens" || path == "campaigns") && r.Method == "GET" {
			if !allowWalletOrigin(w, r, deps.WalletAllowedOrigins) {
				return
			}
			limit, offset, ok := catalogPage6569(w, r)
			if !ok {
				return
			}
			owner, ok := ownerLifecycleGetProof6572(w, r, deps, "limit", "offset")
			if !ok {
				return
			}
			out, e := a.OwnerList(r.Context(), owner, path, limit, offset)
			if e != nil {
				ownerLifecycleError6572(w, r, e)
				return
			}
			WriteJSON(w, 200, map[string]any{path: out})
			return
		}
		op, resource, kind := "", "", "campaign"
		var raw []byte
		if path == "campaigns" && r.Method == "POST" {
			var ok bool
			raw, ok = ownerLifecycleBody6572(w, r)
			if !ok {
				return
			}
			var peek struct {
				Token     string `json:"token_id"`
				Challenge string `json:"wallet_challenge_id"`
			}
			if json.Unmarshal(raw, &peek) != nil {
				WriteError(w, r, 400, "invalid_json", "invalid JSON body", nil)
				return
			}
			kind = "token"
			resource = peek.Token
			op = "campaign_create"
		} else if len(parts) >= 2 && parts[0] == "campaigns" && compatID6564.MatchString(parts[1]) {
			resource = parts[1]
			switch {
			case len(parts) == 2 && r.Method == "PUT":
				op = "campaign_update"
			case len(parts) == 3 && parts[2] == "disable" && r.Method == "POST":
				op = "campaign_disable"
			case len(parts) == 3 && parts[2] == "enable-verified" && r.Method == "POST":
				op = "campaign_enable_verified"
			case len(parts) == 3 && parts[2] == "funding" && r.Method == "GET":
				op = "funding_read"
			case len(parts) == 4 && parts[2] == "funding" && parts[3] == "deposits" && r.Method == "POST":
				op = "funding_deposit"
			}
		} else if len(parts) == 3 && parts[0] == "tokens" && compatID6564.MatchString(parts[1]) && r.Method == "POST" {
			kind = "token"
			resource = parts[1]
			switch parts[2] {
			case "disable":
				op = "token_disable"
			case "enable-verified":
				op = "token_enable_verified"
			}
		}
		if op == "" {
			legacy(w, r)
			return
		}
		managed, e := a.Managed(r.Context(), kind, resource)
		if e != nil {
			ownerLifecycleError6572(w, r, e)
			return
		}
		newRoute := op == "token_enable_verified" || op == "token_disable" || op == "campaign_enable_verified"
		if !managed && !newRoute {
			if op == "funding_read" || op == "funding_deposit" {
				r = r.WithContext(context.WithValue(r.Context(), legacyFundingLifecycle6572{}, true))
			}
			if raw != nil {
				r.Body = io.NopCloser(bytes.NewReader(raw))
			}
			legacy(w, r)
			return
		}
		w, r, finish := beginLifecycleDiagnostic6572(w, r, deps.Logger, op)
		defer finish()
		if !allowWalletOrigin(w, r, deps.WalletAllowedOrigins) {
			return
		}
		if op == "funding_read" {
			owner, ok := ownerLifecycleGetProof6572(w, r, deps)
			if !ok {
				return
			}
			out, e := a.Funding(r.Context(), owner, resource)
			if e != nil {
				ownerLifecycleError6572(w, r, e)
				return
			}
			WriteJSON(w, 200, out)
			return
		}
		if raw == nil {
			var ok bool
			raw, ok = ownerLifecycleBody6572(w, r)
			if !ok {
				return
			}
		}
		ownerLifecycleExecute6572(w, r, a, op, resource, raw)
	}
}
func ownerLifecycleAdmin6572(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w, r, finish := beginLifecycleDiagnostic6572(w, r, deps.Logger, "admin_control")
		defer finish()
		w.Header().Set("Cache-Control", "no-store")
		if !catalogMethod6569(w, r, "GET, PUT") {
			return
		}
		a := deps.OwnerLifecycle6572
		if a == nil {
			WriteError(w, r, 503, "owner_lifecycle_unavailable", "owner lifecycle unavailable", nil)
			return
		}
		p := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/admin/owner-lifecycle/"), "/")
		if len(p) != 2 || (p[0] != "token" && p[0] != "campaign") || !compatID6564.MatchString(p[1]) {
			handleNotFound(w, r)
			return
		}
		if r.URL.RawQuery != "" {
			WriteError(w, r, 400, "invalid_owner_resource", "invalid query", nil)
			return
		}
		if r.Method == "GET" {
			out, e := a.AdminRead(r.Context(), p[0], p[1])
			if e != nil {
				ownerLifecycleError6572(w, r, e)
				return
			}
			WriteJSON(w, 200, out)
			return
		}
		raw, ok := ownerLifecycleBody6572(w, r)
		if !ok {
			return
		}
		var body struct {
			Action  string `json:"action"`
			Reason  string `json:"reason"`
			Key     string `json:"request_key"`
			Version string `json:"expected_version"`
		}
		if ownerintent.StrictJSON(raw, &body) != nil {
			WriteError(w, r, 400, "invalid_json", "invalid JSON", nil)
			return
		}
		out, e := a.AdminWrite(r.Context(), actorFromRequest(r, deps.TrustedProxy), p[0], p[1], body.Action, body.Reason, body.Key, body.Version)
		if e != nil {
			ownerLifecycleError6572(w, r, e)
			return
		}
		WriteJSON(w, 200, out)
		lifecycleFlush6572(w, r)
	}
}

// Only exact routes acquire the extended operation/write deadlines.
func ownerLifecycleBudget6572(method, path string) (time.Duration, time.Duration) {
	if !strings.HasPrefix(path, "/api/v1/") {
		return 0, 0
	}
	p := strings.Split(ownerLifecyclePath6572(path), "/")
	short, long := false, false
	if strings.HasPrefix(path, "/api/v1/admin/owner-lifecycle/") {
		q := strings.Split(strings.TrimPrefix(path, "/api/v1/admin/owner-lifecycle/"), "/")
		long = len(q) == 2 && (q[0] == "token" || q[0] == "campaign") && compatID6564.MatchString(q[1]) && (method == "GET" || method == "PUT")
	} else if strings.HasPrefix(path, "/api/v1/wallet/") || strings.HasPrefix(path, "/api/v1/faucet/wallet/") {
		switch {
		case len(p) == 1:
			short = p[0] == "intent-challenge" && method == "POST"
			long = p[0] == "campaigns" && method == "POST"
		case len(p) == 2 && p[0] == "operations":
			short = method == "GET" && ownerintent.ValidKey(p[1])
		case len(p) == 2 && p[0] == "campaigns" && compatID6564.MatchString(p[1]):
			long = method == "PUT"
		case len(p) == 3 && (p[0] == "tokens" || p[0] == "campaigns") && compatID6564.MatchString(p[1]):
			long = (method == "POST" && (p[2] == "disable" || p[2] == "enable-verified")) || (method == "GET" && p[0] == "campaigns" && p[2] == "funding")
		case len(p) == 4 && p[0] == "campaigns" && compatID6564.MatchString(p[1]) && p[2] == "funding" && p[3] == "deposits":
			long = method == "POST"
		case len(p) == 5 && p[0] == "campaigns" && compatID6564.MatchString(p[1]) && p[2] == "funding" && p[3] == "deposits":
			short = method == "GET" && len(p[4]) == 66 && strings.HasPrefix(p[4], "0x")
		}
	}
	if short {
		return challengeOperationBudget6571, challengeWriteBudget6571
	}
	if long {
		return registrationOperationBudget6571, registrationWriteBudget6571
	}
	return 0, 0
}

// The administrative enable-verified route cannot substitute for a managed
// owner authorization, even when the caller has the ordinary admin role.
func ownerLifecycleLegacyAdmin6572(deps Dependencies, kind string, legacy http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := deps.OwnerLifecycle6572
		p := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/admin/"+kind+"s/"), "/")
		if a != nil && r.Method == "POST" && len(p) == 2 && p[1] == "enable-verified" && compatID6564.MatchString(p[0]) {
			managed, e := a.Managed(r.Context(), kind, p[0])
			if e != nil {
				ownerLifecycleError6572(w, r, e)
				return
			}
			if managed {
				WriteError(w, r, 409, "owner_lifecycle_required", "managed owner activation required", nil)
				return
			}
		}
		legacy(w, r)
	}
}

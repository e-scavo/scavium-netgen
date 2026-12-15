package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

// OwnerLifecycle6572 is the adapter for the real store and trusted processor.
// A constructor is not itself a capability announcement. HTTP binding and
// startup fencing must be checked before announcing the contract.
type OwnerLifecycle6572 struct {
	store     *Store
	runtime   lifecycleRuntime6572
	processor *funding.Processor
}

func NewOwnerLifecycle6572(ctx context.Context, s *Store, p *funding.Processor, audience string, role common.Hash) (*OwnerLifecycle6572, error) {
	if s == nil || p == nil {
		return nil, errIntentIntegrity6572
	}
	r := lifecycleRuntime6572{audience: audience, chainID: p.ChainID, role: role, distributor: p.Distributor, confirmations: p.Confirmations, bound: true}
	if !r.valid() {
		return nil, errIntentIntegrity6572
	}
	if e := s.checkManagedProcessor6572(r, p); e != nil {
		return nil, e
	}
	rpc, ok := p.RPC.(chain.AuthorityReader)
	if !ok || invalidActivationRPC984(rpc) {
		return nil, errIntentIntegrity6572
	}
	if _, ok := p.RPC.(canonicalrpc.Reader); !ok {
		return nil, errIntentIntegrity6572
	}
	if e := s.verifyOwner6572Schema(ctx); e != nil {
		return nil, e
	}
	if e := s.bootstrapLifecycle6572(ctx); e != nil {
		return nil, e
	}
	if e := s.setLifecycleRuntime6572(ctx, &r); e != nil {
		return nil, e
	}
	return &OwnerLifecycle6572{store: s, runtime: r, processor: p}, nil
}
func (a *OwnerLifecycle6572) Capability(ctx context.Context) map[string]any {
	tx, e := a.store.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return map[string]any{"version": "6572", "enabled": false}
	}
	defer tx.Rollback()
	ok, e := a.runtime.bindingMatches(ctx, tx)
	if e != nil || !ok {
		return map[string]any{"version": "6572", "enabled": false}
	}
	return map[string]any{"version": "6572", "enabled": true, "intent_proof": "eip191-v1", "intent_encoding": "SCAVIUM-INTENT-LP1", "operation_recovery": "fenced-v1", "managed_deposit_policy": "durable-v1", "intent_audience": a.runtime.audience}
}
func (a *OwnerLifecycle6572) Issue(ctx context.Context, owner common.Address, id, sig string, i ownerintent.Intent) (ownerintent.Challenge, error) {
	return a.store.issueManagedIntent6572(ctx, a.runtime, owner, id, sig, i)
}
func (a *OwnerLifecycle6572) Recover(ctx context.Context, owner common.Address, key string) (map[string]any, error) {
	return a.store.readManagedOperation6572(ctx, a.runtime, owner, key)
}
func (a *OwnerLifecycle6572) Funding(ctx context.Context, owner common.Address, id string) (map[string]any, error) {
	return a.store.readManagedFunding6572(ctx, a.runtime, a.processor, owner, id)
}
func (a *OwnerLifecycle6572) AdminRead(ctx context.Context, kind, id string) (any, error) {
	return a.store.readManagedAdminState6572(ctx, a.runtime, kind, id)
}
func (a *OwnerLifecycle6572) AdminWrite(ctx context.Context, actor, kind, id, action, reason, key, version string) (map[string]any, error) {
	return a.store.applyManagedAdminState6572(ctx, a.runtime, actor, kind, id, lifecycleAdminRequest6572{Action: action, Reason: reason, RequestKey: key, ExpectedVersion: version})
}

// Internal mode selection never authorizes or exposes the resource; every
// subsequent operation verifies actual ownership in its authoritative writer.
func (a *OwnerLifecycle6572) Managed(ctx context.Context, kind, id string) (bool, error) {
	var n int
	q := "SELECT CASE WHEN " + lifecycleManagedSQL6572("?") + " THEN 1 ELSE 0 END"
	args := []any{id, id}
	if kind == "campaign" {
		q = "SELECT COUNT(*) FROM campaigns c WHERE c.id=? AND " + lifecycleManagedSQL6572("c.token_id")
		args = []any{id}
	}
	e := a.store.db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n != 0, e
}
func wireObject6572(v any) (map[string]any, error) {
	raw, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.UseNumber()
	var out map[string]any
	e = d.Decode(&out)
	return out, e
}
func (a *OwnerLifecycle6572) OwnerList(ctx context.Context, owner common.Address, kind string, limit, offset int) ([]map[string]any, error) {
	if owner == (common.Address{}) || !validOwnerPage6569(limit, offset) {
		return nil, ownerintent.ErrInvalidIntent
	}
	tx, e := a.store.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	out := []map[string]any{}
	var rows *sql.Rows
	switch kind {
	case "tokens":
		rows, e = tx.QueryContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE lower(t.owner_address)=lower(?) AND `+catalogBinding6569+` ORDER BY t.id LIMIT ? OFFSET ?`, owner.Hex(), limit, offset)
	case "campaigns":
		rows, e = tx.QueryContext(ctx, `SELECT `+campaignColumns6572+` FROM campaigns WHERE lower(owner_address) = lower(?) AND EXISTS (SELECT 1 FROM faucet_tokens WHERE faucet_tokens.id = campaigns.token_id AND lower(faucet_tokens.owner_address) = lower(?)) ORDER BY unixepoch(substr(created_at, 1, 19) || CASE WHEN substr(created_at, -1) = 'Z' THEN 'Z' ELSE substr(created_at, -6) END) DESC, CASE WHEN instr(created_at, '.') = 0 THEN '000000000' ELSE substr(substr(created_at, instr(created_at, '.') + 1, length(created_at) - instr(created_at, '.') - CASE WHEN substr(created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, id ASC LIMIT ? OFFSET ?`, owner.Hex(), owner.Hex(), limit, offset)
	default:
		return nil, ownerintent.ErrInvalidIntent
	}
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	// Gather first, then resolve the private projection under the same snapshot.
	ids := []string{}
	for rows.Next() {
		var raw any
		var id string
		if kind == "tokens" {
			v, e := scanCatalog6569(rows)
			if e != nil {
				return nil, e
			}
			raw = v
			id = v.ID
		} else {
			v, e := scanCampaign(rows)
			if e != nil {
				return nil, e
			}
			raw = v
			id = v.ID
		}
		m, e := wireObject6572(raw)
		if e != nil {
			return nil, e
		}
		out = append(out, m)
		ids = append(ids, id)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	rows.Close()
	for n, id := range ids {
		if kind == "tokens" {
			v, e := a.runtime.token(ctx, tx, id, owner)
			if e != nil {
				return nil, e
			}
			out[n]["owner_lifecycle"] = v.projection()
			out[n]["distribution_enabled"] = v.effective
		} else {
			v, e := a.runtime.campaign(ctx, tx, id, owner)
			if e != nil {
				return nil, e
			}
			out[n]["owner_lifecycle"] = v.projection()
		}
	}
	return out, nil
}

// Rebuild the signed intent from actual body and route plus authoritative
// identity and durable policy. No caller-supplied digest/recipient is used.
// Payload contains only the operation-specific normalized body fields.
func (a *OwnerLifecycle6572) rebuild(ctx context.Context, owner common.Address, operation, resource string, body map[string]string) (ownerintent.Intent, error) {
	tx, e := a.store.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var l lifecycleToken6572
	typ := "campaign"
	switch operation {
	case "token_enable_verified", "token_disable":
		typ = "token"
		l, e = a.runtime.token(ctx, tx, resource, owner)
	case "campaign_create":
		l, e = a.runtime.token(ctx, tx, body["token_id"], owner)
	default:
		var c lifecycleCampaign6572
		c, e = a.runtime.campaign(ctx, tx, resource, owner)
		l = c.token
	}
	if e != nil {
		return nil, e
	}
	if l.mode != "managed" {
		return nil, errLifecycleRequired6572
	}
	amt, daily, e := lifecycleMoney6572(l.token)
	if e != nil {
		return nil, e
	}
	i := ownerintent.Intent{"protocol": "scavium-faucet-owner-intent/6572", "audience": a.runtime.audience, "chain_id": a.runtime.chain(), "owner_address": strings.ToLower(owner.Hex()), "operation": operation, "resource_type": typ, "resource_id": resource, "request_key": body["request_key"], "token_id": l.token.ID, "registration_id": l.reg.ID, "token_contract": strings.ToLower(l.token.Address.Hex()), "token_type": "erc20", "decimals": strconv.Itoa(l.token.Decimals), "amount_wei": amt, "daily_budget_wei": daily}
	for k, v := range body {
		switch k {
		case "id":
			if v != resource {
				return nil, ownerintent.ErrInvalidProof
			}
		case "token_id":
			if v != l.token.ID {
				return nil, ownerintent.ErrInvalidProof
			}
		case "request_key":
		default:
			i[k] = v
		}
	}
	if operation == "funding_deposit" {
		p, e := readFundingPolicy6572(ctx, tx, i["owner_address"], i["policy_id"])
		if errors.Is(e, sql.ErrNoRows) {
			return nil, ownerintent.ErrPolicyStale
		}
		if e != nil {
			return nil, e
		}
		i["erc20_recipient"] = p.Identity.ERC20Recipient
		i["scv_recipient"] = p.Identity.SCVRecipient
		i["min_canonical_confirmations"] = strconv.FormatUint(p.Identity.Confirmations, 10)
	}
	if e = i.Validate(); e != nil {
		return nil, e
	}
	return i, nil
}
func (a *OwnerLifecycle6572) Execute(ctx context.Context, owner common.Address, id, sig, operation, resource string, body map[string]string) (map[string]any, error) {
	i, e := a.rebuild(ctx, owner, operation, resource, body)
	if e != nil {
		return nil, e
	}
	var result intentResult6572
	switch operation {
	case "token_enable_verified", "campaign_enable_verified":
		result, e = a.store.executeManagedActivation6572(ctx, a.runtime, a.processor, owner, id, sig, i)
	case "funding_deposit":
		result, e = a.store.executeManagedDeposit6572(ctx, a.runtime, a.processor, owner, id, sig, i)
	default:
		result, e = a.store.executeManagedDraft6572(ctx, a.runtime, owner, id, sig, i)
	}
	if e != nil {
		return nil, e
	}
	if operation == "funding_deposit" {
		m, e := a.Funding(ctx, owner, resource)
		if e == nil {
			return m, nil
		}
		// Preserve the historical wire shape even when the live read fails.
		// Only durable amounts are returned; no policy or guessed balance.
		snap, readErr := a.store.FundingSnapshot(ctx, owner, resource)
		if readErr != nil {
			snap = funding.Snapshot{CampaignID: resource, TokenID: i["token_id"]}
		}
		snap.Status, snap.Solvent, snap.AffordableClaims = "credited_chain_snapshot_pending", false, "0"
		m = map[string]any{}
		raw, marshalErr := json.Marshal(snap)
		if marshalErr == nil {
			d := json.NewDecoder(strings.NewReader(string(raw)))
			d.UseNumber()
			marshalErr = d.Decode(&m)
		}
		if marshalErr != nil {
			return map[string]any{"status": snap.Status, "solvent": false, "affordable_claims": "0", "campaign_id": resource, "token_id": i["token_id"]}, nil
		}
		return m, nil
	}
	// The business response is captured in the commit snapshot, not inferred
	// from a later read that may already have been superseded.
	if result.response == nil {
		return nil, errIntentIntegrity6572
	}
	return result.response, nil
}

// HTTP adapter maps only known typed errors. No raw RPC, SQL or signature
// messages cross this boundary.
func OwnerLifecycleHTTPError6572(e error) (int, string) {
	if chain.AuthorityDenied6572(e) {
		return 409, "authority_conflict"
	}
	for _, x := range []struct {
		err    error
		status int
		code   string
	}{
		{ownerintent.ErrInvalidIntent, 400, "invalid_intent"}, {domain.ErrWalletChallengeInvalid, 401, "invalid_wallet_proof"}, {ownerintent.ErrInvalidProof, 401, "invalid_wallet_intent_proof"}, {ErrNotFound, 404, "resource_not_found"}, {domain.ErrNotFound, 404, "resource_not_found"}, {errLifecycleRequired6572, 409, "owner_lifecycle_required"}, {errLifecycleVersion6572, 409, "resource_version_conflict"}, {errLifecycleState6572, 409, "resource_state_conflict"}, {errLifecycleAuthority6572, 409, "authority_conflict"}, {errLifecycleFunding6572, 409, "campaign_funding_insufficient"}, {errLifecycleInsolvent6572, 409, "shared_balance_insolvent"}, {errLifecycleActivation6572, 409, "verified_activation_required"}, {ownerintent.ErrLifecycleBlocked, 409, "owner_lifecycle_blocked"}, {errIntentKeyConflict6572, 409, "request_key_conflict"}, {errIntentInFlight6572, 409, "operation_in_flight"}, {errIntentCommitted6572, 409, "operation_already_committed"}, {errIntentSuperseded6572, 409, "operation_superseded"}, {errIntentLedgerCredited6572, 409, "funding_deposit_already_credited"}, {ownerintent.ErrPolicyStale, 409, "funding_policy_stale"}, {ownerintent.ErrOriginPolicyUnavailable, 409, "funding_origin_policy_unavailable"}, {ownerintent.ErrPolicyRecipientChanged, 409, "funding_policy_recipient_changed"}, {ownerintent.ErrAttributionConflict, 409, "funding_deposit_attribution_conflict"}, {funding.ErrAlreadyCredited, 409, "funding_deposit_already_credited"}, {funding.ErrNotConfirmed, 409, "funding_deposit_unconfirmed"}, {funding.ErrInvalidDeposit, 422, "funding_deposit_invalid"}} {
		if errors.Is(e, x.err) {
			return x.status, x.code
		}
	}
	return 503, "owner_lifecycle_unavailable"
}

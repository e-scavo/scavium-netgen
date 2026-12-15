package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
)

// This resolver is intentionally required. It must use the same writer
// reservation and the real lifecycle/identity controls, not trust the
// identity received from an HTTP client or a previous RPC observation.
type fundingPolicyState6572 func(context.Context, *sql.Tx) (ownerintent.PolicyIdentity, error)

// The caller obtains chain observations first. Positive instructions are
// returned only after durable policy evidence has committed. This private
// primitive is not yet connected to the funding HTTP handler.
func (s *Store) issueFundingPolicy6572(ctx context.Context, observed ownerintent.PolicyIdentity, live fundingPolicyState6572) (ownerintent.Policy6572, error) {
	var zero ownerintent.Policy6572
	if live == nil || observed.Validate() != nil {
		return zero, errIntentIntegrity6572
	}
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return zero, e
	}
	defer tx.Rollback()
	current, e := live(ctx, tx)
	if e != nil {
		return zero, e
	}
	if current != observed {
		return zero, ownerintent.ErrPolicyStale
	}
	record, e := ownerintent.NewPolicyRecord(current, time.Now().UTC())
	if e != nil {
		return zero, e
	}
	if e = insertManagedPolicyRecord6572(ctx, tx, record); e != nil {
		return zero, e
	}
	if e = tx.Commit(); e != nil {
		return zero, e
	}
	return record.Policy, nil
}

func readFundingPolicy6572(ctx context.Context, tx *sql.Tx, owner, id string) (ownerintent.PolicyRecord, error) {
	var r ownerintent.PolicyRecord
	var campaign, token, registration, revision, issued, expires, raw string
	e := tx.QueryRowContext(ctx, `SELECT campaign_id,token_id,registration_id,revision,issued_at,expires_at,record_json FROM owner_funding_policies_6572 WHERE policy_id=? AND owner_address=?`, id, owner).Scan(&campaign, &token, &registration, &revision, &issued, &expires, &raw)
	if e != nil {
		return r, e
	}
	if e = json.Unmarshal([]byte(raw), &r); e != nil || r.ValidatePositive() != nil {
		return r, errIntentIntegrity6572
	}
	p, w := r.Identity, r.Policy
	if p.OwnerAddress != owner || p.CampaignID != campaign || p.TokenID != token || p.RegistrationID != registration || w.PolicyID != id || w.Revision != revision || w.IssuedAt != issued || w.ExpiresAt != expires {
		return r, errIntentIntegrity6572
	}
	return r, nil
}

// Called under the same writer as intent admission/commit. No fallback to
// client-supplied recipient, expiry, or identity is possible.
func checkFundingPolicyPair6572(ctx context.Context, tx *sql.Tx, i ownerintent.Intent, live ownerintent.PolicyIdentity) (uint64, error) {
	if i.Validate() != nil || i["operation"] != "funding_deposit" {
		return 0, ownerintent.ErrInvalidIntent
	}
	origin, e := readFundingPolicy6572(ctx, tx, i["owner_address"], i["origin_policy_id"])
	if errors.Is(e, sql.ErrNoRows) {
		return 0, ownerintent.ErrOriginPolicyUnavailable
	}
	if e != nil {
		return 0, e
	}
	current, e := readFundingPolicy6572(ctx, tx, i["owner_address"], i["policy_id"])
	if errors.Is(e, sql.ErrNoRows) {
		return 0, ownerintent.ErrPolicyStale
	}
	if e != nil {
		return 0, e
	}
	return ownerintent.ValidatePolicyPair(origin, current, live, i, time.Now().UTC())
}

func insertManagedPolicyRecord6572(ctx context.Context, tx *sql.Tx, record ownerintent.PolicyRecord) error {
	if !record.Identity.Eligible {
		return nil
	}
	if e := record.ValidatePositive(); e != nil {
		return e
	}
	raw, e := json.Marshal(record)
	if e != nil {
		return e
	}
	current, w := record.Identity, record.Policy
	_, e = tx.ExecContext(ctx, `INSERT INTO owner_funding_policies_6572(policy_id,owner_address,campaign_id,token_id,registration_id,revision,issued_at,expires_at,record_json) VALUES(?,?,?,?,?,?,?,?,?)`, w.PolicyID, current.OwnerAddress, current.CampaignID, current.TokenID, current.RegistrationID, w.Revision, w.IssuedAt, w.ExpiresAt, string(raw))
	return e
}

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

func validIntentVersion6572(v string) bool {
	if len(v) != 71 || !strings.HasPrefix(v, "sha256:") {
		return false
	}
	for _, c := range v[7:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func intentAuditAction6572(op string) string {
	switch op {
	case "campaign_create", "campaign_update", "campaign_disable":
		return op
	case "token_enable_verified":
		return "owner_token_enable_verified_6572"
	case "campaign_enable_verified":
		return "owner_campaign_enable_verified_6572"
	case "token_disable":
		return "owner_token_disable_6572"
	default:
		return ""
	}
}
func checkIntentAudit6572(ctx context.Context, tx *sql.Tx, a attempt6572, id int64, committed time.Time) error {
	var actor, target, action, rawAt string
	e := tx.QueryRowContext(ctx, `SELECT actor,target,action,created_at FROM admin_audit_logs WHERE id=?`, id).Scan(&actor, &target, &action, &rawAt)
	i := a.challenge.Intent
	at, ae := parseTime(rawAt)
	admitted, be := ownerintent.ParseTime(a.admitted.String)
	if e != nil || ae != nil || be != nil || !a.admitted.Valid || at.Before(admitted) || at.After(committed) || strings.ToLower(actor) != i["owner_address"] || target != i["resource_id"] || intentAuditAction6572(i["operation"]) == "" || action != intentAuditAction6572(i["operation"]) {
		return errIntentIntegrity6572
	}
	return nil
}

// A resolver is required for business receipts. It must use this very read
// transaction, authenticate the *current* resource owner, and calculate the
// effective managed resource version. Empty + nil denotes absent/inaccessible.
// This helper cannot itself authorize a resource or stand in for that resolver.
type intentCurrentVersion6572 func(context.Context, *sql.Tx, ownerintent.Intent) (string, error)

func readCommittedIntent6572(ctx context.Context, tx *sql.Tx, a attempt6572, resolve intentCurrentVersion6572) (map[string]any, error) {
	c := a.challenge
	i := c.Intent
	var gen int64
	var at string
	var version, hash sql.NullString
	var audit sql.NullInt64
	if e := tx.QueryRowContext(ctx, `SELECT generation,committed_at,result_version,audit_id,deposit_hash FROM owner_intent_receipts_6572 WHERE owner_address=? AND request_key=?`, i["owner_address"], i["request_key"]).Scan(&gen, &at, &version, &audit, &hash); e != nil {
		return nil, e
	}
	committed, e := ownerintent.ParseTime(at)
	if e != nil || strconv.FormatInt(gen, 10) != c.Generation || a.state != "committed" || !a.terminal.Valid || at != a.terminal.String {
		return nil, errIntentIntegrity6572
	}
	out := map[string]any{"request_key": i["request_key"], "status": "committed", "operation": i["operation"], "resource_type": i["resource_type"], "resource_id": i["resource_id"], "request_sha256": c.RequestSHA256, "intent_sha256": c.IntentSHA256, "attempt_generation": c.Generation, "committed_at": at}
	if i["operation"] == "funding_deposit" {
		if audit.Valid || version.Valid || !hash.Valid || hash.String != i["tx_hash"] {
			return nil, errIntentIntegrity6572
		}
		if e = globalFundingKeyIntact6566(ctx, tx); e != nil {
			return nil, e
		}
		var n int
		if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=? COLLATE NOCASE`, hash.String).Scan(&n); e != nil || n != 1 {
			return nil, errIntentIntegrity6572
		}
		var h, campaign, token, asset, amount, source, distributor, blockHash, credited string
		var chain, block int64
		e = tx.QueryRowContext(ctx, `SELECT tx_hash,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash,credited_at FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=?`, hash.String).Scan(&h, &campaign, &token, &asset, &amount, &source, &distributor, &chain, &block, &blockHash, &credited)
		if e != nil {
			return nil, e
		}
		value, ve := positiveDecimal6562(amount)
		creditAt, ce := parseTime(credited)
		admitted, ae := ownerintent.ParseTime(a.admitted.String)
		recipient := i["erc20_recipient"]
		if i["asset"] == "scv" {
			recipient = i["scv_recipient"]
		}
		if ve != nil || value.Sign() <= 0 || ce != nil || ae != nil || creditAt.Before(admitted) || creditAt.After(committed) || h != hash.String || campaign != i["resource_id"] || token != i["token_id"] || asset != i["asset"] || !common.IsHexAddress(source) || strings.ToLower(source) != i["owner_address"] || !common.IsHexAddress(distributor) || strings.ToLower(distributor) != recipient || strconv.FormatInt(chain, 10) != i["chain_id"] || block < 0 || !isHexHash6566(blockHash) || common.HexToHash(blockHash) == (common.Hash{}) {
			return nil, errIntentIntegrity6572
		}
		out["asset"] = asset
		out["tx_hash"] = h
		out["credited_amount_wei"] = amount
		out["reconciliation_required"] = true
		return out, nil
	}
	if !audit.Valid || audit.Int64 <= 0 || !version.Valid || !validIntentVersion6572(version.String) || hash.Valid || resolve == nil {
		return nil, errIntentIntegrity6572
	}
	if e = checkIntentAudit6572(ctx, tx, a, audit.Int64, committed); e != nil {
		return nil, e
	}
	current, e := resolve(ctx, tx, i.Clone())
	if e != nil {
		return nil, e
	}
	if current != "" && !validIntentVersion6572(current) {
		return nil, errIntentIntegrity6572
	}
	out["result_version"] = version.String
	out["audit_id"] = strconv.FormatInt(audit.Int64, 10)
	out["current_matches"] = current == version.String
	if current != "" {
		out["current_version"] = current
	}
	if current != version.String {
		out["status"] = "superseded"
	}
	return out, nil
}

// Distinguish a historical credit of this owner from an unrelated hash.
// The resolver does not claim that a foreign row belongs to this user.
func existingOwnerCredit6572(ctx context.Context, tx *sql.Tx, owner, key string) error {
	if !strings.HasPrefix(key, "deposit:") {
		return nil
	}
	if e := globalFundingKeyIntact6566(ctx, tx); e != nil {
		return e
	}
	var source, ownerNow, tokenOwner string
	var matches int
	if e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=? COLLATE NOCASE`, key[8:]).Scan(&matches); e != nil {
		return e
	}
	if matches > 1 {
		return errIntentIntegrity6572
	}
	if matches == 0 {
		return nil
	}
	e := tx.QueryRowContext(ctx, `SELECT d.source_address,c.owner_address,t.owner_address FROM owner_campaign_funding_deposits_6562 d JOIN campaigns c ON c.id=d.campaign_id JOIN faucet_tokens t ON t.id=c.token_id WHERE d.tx_hash=? COLLATE NOCASE`, key[8:]).Scan(&source, &ownerNow, &tokenOwner)
	if errors.Is(e, sql.ErrNoRows) {
		return errIntentIntegrity6572
	}
	if e != nil {
		return e
	}
	if strings.ToLower(source) == owner && strings.ToLower(ownerNow) == owner && strings.ToLower(tokenOwner) == owner {
		return errIntentLedgerCredited6572
	}
	return nil
}

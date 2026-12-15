package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"
	"scavium-netgen/cmd/scavium-faucet/internal/walletproof"

	"github.com/ethereum/go-ethereum/common"
)

var errIntentInFlight6572 = errors.New("operation_in_flight")
var errIntentKeyConflict6572 = errors.New("request_key_conflict")
var errIntentCommitted6572 = errors.New("operation_already_committed")
var errIntentSuperseded6572 = errors.New("operation_superseded")
var errIntentIntegrity6572 = errors.New("owner intent evidence inconsistent")
var errIntentLedgerCredited6572 = errors.New("funding_deposit_already_credited")

type attempt6572 struct {
	challenge          ownerintent.Challenge
	state              string
	deadline           time.Time
	admitted, terminal sql.NullString
}

// A harmless singleton write is the FIRST statement, before reading any
// attempt/receipt. This is equivalent to acquiring a writer reservation in
// the existing WAL DB, not an in-memory lock or a read-to-write upgrade.
func (s *Store) beginIntentWriter6572(ctx context.Context) (*sql.Tx, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, errIntentIntegrity6572
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	res, e := tx.ExecContext(ctx, `UPDATE owner_intent_writer_6572 SET guard=1 WHERE id=1 AND guard=1`)
	if e == nil {
		var n int64
		n, e = res.RowsAffected()
		if e == nil && n != 1 {
			e = errIntentIntegrity6572
		}
	}
	if e != nil {
		_ = tx.Rollback()
		return nil, e
	}
	if e = verifyIntentGuards6572(ctx, tx); e != nil {
		_ = tx.Rollback()
		return nil, e
	}
	if e = verifyLifecycleBarriers6572(ctx, tx); e != nil {
		_ = tx.Rollback()
		return nil, e
	}
	return tx, nil
}

const attemptSelect6572 = `SELECT owner_address,request_key,generation,token_id,operation,resource_id,request_sha256,intent_sha256,challenge_id,nonce,challenge_json,state,issued_at,expires_at,deadline_at,admitted_at,terminal_at FROM owner_intent_attempts_6572`

func scanIntentAttempt6572(row interface{ Scan(...any) error }) (attempt6572, error) {
	var a attempt6572
	var owner, key, token, op, resource, r, h, id, nonce, raw, issued, expires, deadline string
	var gen int64
	if e := row.Scan(&owner, &key, &gen, &token, &op, &resource, &r, &h, &id, &nonce, &raw, &a.state, &issued, &expires, &deadline, &a.admitted, &a.terminal); e != nil {
		return a, e
	}
	c := &a.challenge
	// The persisted envelope has a message with LF, so use normal JSON here
	// and validate every redundant column and the reconstructed digest/message.
	if e := json.Unmarshal([]byte(raw), c); e != nil || c.Validate() != nil {
		return a, errIntentIntegrity6572
	}
	if c.Intent["owner_address"] != owner || c.Intent["request_key"] != key || c.Generation != strconv.FormatInt(gen, 10) || c.Intent["token_id"] != token || c.Intent["operation"] != op || c.Intent["resource_id"] != resource || c.RequestSHA256 != r || c.IntentSHA256 != h || c.ID != id || c.Nonce != nonce || c.IssuedAt != issued || c.ExpiresAt != expires {
		return a, errIntentIntegrity6572
	}
	start, _ := ownerintent.ParseTime(issued)
	end, _ := ownerintent.ParseTime(expires)
	d, e := ownerintent.ParseTime(deadline)
	if e != nil || d.After(end) || !d.After(start) {
		return a, errIntentIntegrity6572
	}
	a.deadline = d
	if a.admitted.Valid {
		t, e := ownerintent.ParseTime(a.admitted.String)
		if e != nil || t.Before(start) || !t.Before(end) || !d.Equal(minIntentTime6572(end, t.Add(ownerintent.ExecutionBudget))) {
			return a, errIntentIntegrity6572
		}
	} else if !d.Equal(end) {
		return a, errIntentIntegrity6572
	}
	if a.terminal.Valid {
		t, e := ownerintent.ParseTime(a.terminal.String)
		if e != nil || t.Before(start) || a.state == "committed" && (!t.Before(d) || !a.admitted.Valid) {
			return a, errIntentIntegrity6572
		}
	}
	switch a.state {
	case "issued":
		if a.admitted.Valid || a.terminal.Valid {
			return a, errIntentIntegrity6572
		}
	case "running":
		if !a.admitted.Valid || a.terminal.Valid {
			return a, errIntentIntegrity6572
		}
	case "committed":
		if !a.admitted.Valid || !a.terminal.Valid {
			return a, errIntentIntegrity6572
		}
	case "aborted", "fenced":
		if !a.terminal.Valid {
			return a, errIntentIntegrity6572
		}
	default:
		return a, errIntentIntegrity6572
	}
	return a, nil
}
func minIntentTime6572(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
func currentIntent6572(ctx context.Context, tx *sql.Tx, owner, key string) (attempt6572, error) {
	return scanIntentAttempt6572(tx.QueryRowContext(ctx, attemptSelect6572+` WHERE owner_address=? AND request_key=? ORDER BY generation DESC LIMIT 1`, owner, key))
}
func receiptCount6572(ctx context.Context, tx *sql.Tx, owner, key string) (int, error) {
	var n int
	e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_intent_receipts_6572 WHERE owner_address=? AND request_key=?`, owner, key).Scan(&n)
	return n, e
}
func ownerIntentReceiptParity6572(ctx context.Context, tx *sql.Tx, a attempt6572) error {
	n, e := receiptCount6572(ctx, tx, a.challenge.Intent["owner_address"], a.challenge.Intent["request_key"])
	if e != nil {
		return e
	}
	if (a.state == "committed" && n != 1) || (a.state != "committed" && n != 0) {
		return errIntentIntegrity6572
	}
	return nil
}
func checkPriorKey6572(ctx context.Context, tx *sql.Tx, owner, key string) error {
	var n int
	e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM owner_campaign_request_results WHERE lower(owner_address)=? AND request_key=? UNION ALL SELECT 1 FROM wallet_owner_resource_receipts_6569 WHERE lower(owner_address)=? AND request_key=?)`, owner, key, owner, key).Scan(&n)
	if e != nil {
		return e
	}
	if n != 0 {
		return errIntentKeyConflict6572
	}
	return nil
}
func checkDepositAbsent6572(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) error {
	if i["operation"] != "funding_deposit" {
		return nil
	}
	if e := globalFundingKeyIntact6566(ctx, tx); e != nil {
		return e
	}
	var n int
	e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=? COLLATE NOCASE`, i["tx_hash"]).Scan(&n)
	if e != nil {
		return e
	}
	if n > 1 {
		return errIntentIntegrity6572
	}
	if n != 0 {
		return errIntentLedgerCredited6572
	}
	return nil
}

// Reserve and verify a historical identity challenge within the same writer
// that will persist the intent. The intent ID never enters wallet_challenges.
func consumeGenericForIntent6572(ctx context.Context, tx *sql.Tx, owner common.Address, id, sig string) (time.Time, error) {
	var address, nonce, message, issued, expires string
	now := time.Now().UTC()
	e := tx.QueryRowContext(ctx, `UPDATE wallet_challenges SET consumed_at=? WHERE id=? AND consumed_at IS NULL AND typeof(address)='text' AND typeof(nonce)='text' AND typeof(message)='text' AND typeof(created_at)='text' AND typeof(expires_at)='text' RETURNING address,nonce,message,created_at,expires_at`, formatTime(now), id).Scan(&address, &nonce, &message, &issued, &expires)
	if errors.Is(e, sql.ErrNoRows) {
		return time.Time{}, domain.ErrWalletChallengeInvalid
	}
	if e != nil {
		return time.Time{}, e
	}
	start, se := parseTime(issued)
	end, ee := parseTime(expires)
	rec, re := walletproof.RecoverPersonalSigner(message, sig)
	if !common.IsHexAddress(address) || common.HexToAddress(address) != owner || owner == (common.Address{}) || nonce == "" || message == "" || se != nil || ee != nil || now.Before(start) || !now.Before(end) || re != nil || rec != owner {
		return time.Time{}, domain.ErrWalletChallengeInvalid
	}
	return end, nil
}
func fenceIntent6572(ctx context.Context, tx *sql.Tx, a attempt6572, now time.Time) error {
	if a.state == "committed" || a.state == "fenced" {
		return errIntentIntegrity6572
	}
	if (a.state == "issued" || a.state == "running") && now.Before(a.deadline) {
		return errIntentInFlight6572
	}
	if e := ownerIntentReceiptParity6572(ctx, tx, a); e != nil {
		return e
	}
	if e := checkDepositAbsent6572(ctx, tx, a.challenge.Intent); e != nil {
		return e
	}
	res, e := tx.ExecContext(ctx, `UPDATE owner_intent_attempts_6572 SET state='fenced',terminal_at=? WHERE challenge_id=? AND state=?`, formatTime(now), a.challenge.ID, a.state)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return errIntentIntegrity6572
	}
	return nil
}

// Business validation must be supplied by the production adapter. A proof of
// identity and a syntactically valid intent do NOT prove resource eligibility.
// This private primitive is not routed or advertised until its adapter exists.
type intentStateCheck6572 func(context.Context, *sql.Tx, ownerintent.Intent) error

func (s *Store) issueOwnerIntent6572(ctx context.Context, owner common.Address, genericID, genericSig, audience, chainID string, i ownerintent.Intent, check intentStateCheck6572, resolve ...intentCurrentVersion6572) (ownerintent.Challenge, error) {
	var zero ownerintent.Challenge
	if check == nil || i.Validate() != nil || i["owner_address"] != strings.ToLower(owner.Hex()) || i["audience"] != audience || i["chain_id"] != chainID || owner == (common.Address{}) {
		return zero, ownerintent.ErrInvalidIntent
	}
	r, _, _ := i.Digests()
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return zero, e
	}
	defer tx.Rollback()
	genericExpiry, e := consumeGenericForIntent6572(ctx, tx, owner, genericID, genericSig)
	if e != nil {
		return zero, e
	}
	ownerKey, key := i["owner_address"], i["request_key"]
	if e = checkPriorKey6572(ctx, tx, ownerKey, key); e != nil {
		return zero, e
	}
	now := time.Now().UTC()
	generation := int64(1)
	old, e := currentIntent6572(ctx, tx, ownerKey, key)
	if e == nil {
		if e = ownerIntentReceiptParity6572(ctx, tx, old); e != nil {
			return zero, e
		}
		if old.challenge.RequestSHA256 != r {
			return zero, errIntentKeyConflict6572
		}
		if old.state == "committed" {
			if i["operation"] == "funding_deposit" {
				if e = checkDepositAbsent6572(ctx, tx, i); e != nil {
					return zero, e
				}
				return zero, errIntentIntegrity6572
			}
			if len(resolve) > 0 {
				out, e := readCommittedIntent6572(ctx, tx, old, resolve[0])
				if e != nil {
					return zero, e
				}
				if out["status"] == "superseded" {
					return zero, errIntentSuperseded6572
				}
			}
			return zero, errIntentCommitted6572
		}
		g, _ := strconv.ParseInt(old.challenge.Generation, 10, 64)
		if g == math.MaxInt64 {
			return zero, errIntentIntegrity6572
		}
		generation = g + 1
		if old.state != "fenced" {
			if e = fenceIntent6572(ctx, tx, old, now); e != nil {
				return zero, e
			}
		}
	} else if !errors.Is(e, sql.ErrNoRows) {
		return zero, e
	} else if n, e := receiptCount6572(ctx, tx, ownerKey, key); e != nil || n != 0 {
		if e != nil {
			return zero, e
		}
		return zero, errIntentIntegrity6572
	}
	// All identity, version and policy checks are in this same writer.
	if e = check(ctx, tx, i.Clone()); e != nil {
		return zero, e
	}
	if e = checkDepositAbsent6572(ctx, tx, i); e != nil {
		return zero, e
	}
	// Another key cannot bypass an active cycle intention for the same token.
	if i["operation"] != "funding_deposit" {
		rows, e := tx.QueryContext(ctx, attemptSelect6572+` WHERE owner_address=? AND token_id=? AND operation<>'funding_deposit' AND state IN ('issued','running')`, ownerKey, i["token_id"])
		if e != nil {
			return zero, e
		}
		var active []attempt6572
		for rows.Next() {
			a, e := scanIntentAttempt6572(rows)
			if e != nil {
				rows.Close()
				return zero, e
			}
			active = append(active, a)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return zero, e
		}
		if len(active) > 1 {
			return zero, errIntentIntegrity6572
		}
		for _, a := range active {
			if e = fenceIntent6572(ctx, tx, a, now); e != nil {
				return zero, e
			}
		}
	}
	c, e := ownerintent.NewChallenge(i, generation, now)
	if e != nil {
		return zero, e
	}
	raw, e := json.Marshal(c)
	if e != nil {
		return zero, e
	}
	_, e = tx.ExecContext(ctx, `INSERT INTO owner_intent_attempts_6572(owner_address,request_key,generation,token_id,operation,resource_id,request_sha256,intent_sha256,challenge_id,nonce,challenge_json,state,issued_at,expires_at,deadline_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,'issued',?,?,?)`, ownerKey, key, generation, i["token_id"], i["operation"], i["resource_id"], c.RequestSHA256, c.IntentSHA256, c.ID, c.Nonce, string(raw), c.IssuedAt, c.ExpiresAt, c.ExpiresAt)
	if e != nil {
		return zero, e
	}
	if !time.Now().UTC().Before(genericExpiry) {
		return zero, domain.ErrWalletChallengeInvalid
	}
	if e = ctx.Err(); e != nil {
		return zero, e
	}
	if e = tx.Commit(); e != nil {
		return zero, e
	}
	return c, nil
}

// The caller reconstructs the intent from actual method/path/body, not from
// the stored message alone. Admission is durable and exclusive, before RPC.
func (s *Store) admitOwnerIntent6572(ctx context.Context, owner common.Address, id, sig, audience, chainID string, rebuilt ownerintent.Intent, check intentStateCheck6572) (attempt6572, error) {
	var zero attempt6572
	if check == nil {
		return zero, errIntentIntegrity6572
	}
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return zero, e
	}
	defer tx.Rollback()
	a, e := scanIntentAttempt6572(tx.QueryRowContext(ctx, attemptSelect6572+` WHERE challenge_id=? AND owner_address=?`, id, strings.ToLower(owner.Hex())))
	if errors.Is(e, sql.ErrNoRows) {
		return zero, ownerintent.ErrInvalidProof
	}
	if e != nil {
		return zero, e
	}
	if a.state != "issued" || a.challenge.VerifySignature(rebuilt, sig, audience, chainID, owner, time.Now().UTC()) != nil {
		return zero, ownerintent.ErrInvalidProof
	}
	curr, e := currentIntent6572(ctx, tx, rebuilt["owner_address"], rebuilt["request_key"])
	if e != nil {
		return zero, e
	}
	if curr.challenge.ID != id {
		return zero, ownerintent.ErrInvalidProof
	}
	if e = ownerIntentReceiptParity6572(ctx, tx, a); e != nil {
		return zero, e
	}
	if e = checkDepositAbsent6572(ctx, tx, rebuilt); e != nil {
		return zero, e
	}
	if e = check(ctx, tx, rebuilt.Clone()); e != nil {
		return zero, e
	}
	now := time.Now().UTC()
	expiry, _ := ownerintent.ParseTime(a.challenge.ExpiresAt)
	if !now.Before(expiry) {
		return zero, ownerintent.ErrInvalidProof
	}
	deadline := minIntentTime6572(expiry, now.Add(ownerintent.ExecutionBudget))
	res, e := tx.ExecContext(ctx, `UPDATE owner_intent_attempts_6572 SET state='running',admitted_at=?,deadline_at=? WHERE challenge_id=? AND state='issued'`, formatTime(now), formatTime(deadline), id)
	if e != nil {
		return zero, e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return zero, errIntentIntegrity6572
	}
	if e = tx.Commit(); e != nil {
		return zero, e
	}
	a.state = "running"
	a.deadline = deadline
	a.admitted = sql.NullString{String: formatTime(now), Valid: true}
	return a, nil
}

type intentResult6572 struct {
	auditID                        int64
	resultVersion, depositHash     string
	projection, resource, response map[string]any
}
type intentBusinessWrite6572 func(context.Context, *sql.Tx, ownerintent.Intent) (intentResult6572, error)

// The sole business commit boundary. Mutation, original audit/ledger row,
// receipt and terminal state share this writer. A failed commit remains
// uncertain until read/fence; do not mark aborted merely because Commit errs.
func (s *Store) commitOwnerIntent6572(ctx context.Context, a attempt6572, check intentStateCheck6572, write intentBusinessWrite6572, abortProven ...bool) (intentResult6572, error) {
	var zero intentResult6572
	if check == nil || write == nil || a.state != "running" || a.challenge.Validate() != nil {
		return zero, errIntentIntegrity6572
	}
	bounded, cancel := context.WithDeadline(ctx, a.deadline)
	defer cancel()
	tx, e := s.beginIntentWriter6572(bounded)
	if e != nil {
		return zero, e
	}
	commitAttempted := false
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr == nil && !commitAttempted && len(abortProven) > 0 && abortProven[0] {
			// Same request budget; if this write cannot complete the durable
			// attempt remains uncertain and only the normal fence can replace it.
			_ = s.abortOwnerIntent6572(bounded, a)
		}
	}()
	i := a.challenge.Intent
	curr, e := currentIntent6572(bounded, tx, i["owner_address"], i["request_key"])
	if e != nil {
		return zero, e
	}
	if curr.challenge.ID != a.challenge.ID || curr.challenge.IntentSHA256 != a.challenge.IntentSHA256 || curr.state != "running" || !curr.deadline.Equal(a.deadline) || !time.Now().UTC().Before(curr.deadline) {
		return zero, ownerintent.ErrInvalidProof
	}
	i = curr.challenge.Intent
	if e = ownerIntentReceiptParity6572(bounded, tx, curr); e != nil {
		return zero, e
	}
	if e = checkDepositAbsent6572(bounded, tx, i); e != nil {
		return zero, e
	}
	if e = check(bounded, tx, i.Clone()); e != nil {
		return zero, e
	}
	// Do not permit a callback to reuse a historical audit ID as the
	// evidence of this business operation.
	var auditHigh int64
	if e = tx.QueryRowContext(bounded, `SELECT COALESCE(MAX(id),0) FROM admin_audit_logs`).Scan(&auditHigh); e != nil {
		return zero, e
	}
	if e = startLifecyclePermit6572(bounded, tx, i["token_id"], i["resource_id"], i["operation"], curr.challenge.ID); e != nil {
		return zero, e
	}
	result, e := write(bounded, tx, i.Clone())
	if e != nil {
		return zero, e
	}
	if e = endLifecyclePermit6572(bounded, tx); e != nil {
		return zero, e
	}
	now := time.Now().UTC()
	if !now.Before(curr.deadline) || bounded.Err() != nil {
		return zero, ownerintent.ErrInvalidProof
	}
	var audit, version, hash any
	if i["operation"] == "funding_deposit" {
		if result.depositHash != i["tx_hash"] || result.auditID != 0 || result.resultVersion != "" {
			return zero, errIntentIntegrity6572
		}
		hash = result.depositHash
		var count int
		e = tx.QueryRowContext(bounded, `SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=? AND campaign_id=? AND token_id=? AND lower(source_address)=? AND asset=?`, hash, i["resource_id"], i["token_id"], i["owner_address"], i["asset"]).Scan(&count)
		if e != nil || count != 1 {
			return zero, errIntentIntegrity6572
		}
	} else {
		if result.auditID <= auditHigh || !validIntentVersion6572(result.resultVersion) || result.depositHash != "" {
			return zero, errIntentIntegrity6572
		}
		audit = result.auditID
		version = result.resultVersion
		if e = checkIntentAudit6572(bounded, tx, curr, result.auditID, now); e != nil {
			return zero, errIntentIntegrity6572
		}
	}
	_, e = tx.ExecContext(bounded, `INSERT INTO owner_intent_receipts_6572(owner_address,request_key,generation,committed_at,result_version,audit_id,deposit_hash) VALUES(?,?,?,?,?,?,?)`, i["owner_address"], i["request_key"], curr.challenge.Generation, formatTime(now), version, audit, hash)
	if e != nil {
		return zero, e
	}
	res, e := tx.ExecContext(bounded, `UPDATE owner_intent_attempts_6572 SET state='committed',terminal_at=? WHERE challenge_id=? AND state='running'`, formatTime(now), curr.challenge.ID)
	if e != nil {
		return zero, e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return zero, errIntentIntegrity6572
	}
	// Read back the full durable ledger evidence before releasing the
	// writer. No receipt is returned for a malformed or mismatched credit.
	if i["operation"] == "funding_deposit" {
		curr.state = "committed"
		curr.terminal = sql.NullString{String: formatTime(now), Valid: true}
		if _, e = readCommittedIntent6572(bounded, tx, curr, nil); e != nil {
			return zero, e
		}
	}
	if bounded.Err() != nil || !time.Now().UTC().Before(curr.deadline) {
		return zero, ownerintent.ErrInvalidProof
	}
	if result.projection != nil && i["operation"] != "funding_deposit" {
		receipt := map[string]any{"request_key": i["request_key"], "operation": i["operation"], "resource_type": i["resource_type"], "resource_id": i["resource_id"], "status": "committed", "applied": true, "replayed": false, "resource_version": result.resultVersion, "audit_id": strconv.FormatInt(result.auditID, 10), "committed_at": formatTime(now), "request_sha256": curr.challenge.RequestSHA256, "intent_sha256": curr.challenge.IntentSHA256, "attempt_generation": curr.challenge.Generation}
		if result.resource != nil {
			result.response = result.resource
			result.response["owner_lifecycle"] = result.projection
			result.response["operation_receipt"] = receipt
		} else {
			receipt["owner_lifecycle"] = result.projection
			result.response = receipt
		}
	}
	commitAttempted = true
	if e = tx.Commit(); e != nil {
		return zero, e
	}
	return result, nil
}

// Abort after a proven rollback, never on a possibly committed receipt. A
// stale caller cannot terminate another generation or a committed operation.
func (s *Store) abortOwnerIntent6572(ctx context.Context, a attempt6572) error {
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	i := a.challenge.Intent
	curr, e := currentIntent6572(ctx, tx, i["owner_address"], i["request_key"])
	if e != nil {
		return e
	}
	if curr.challenge.ID != a.challenge.ID || curr.state != "running" {
		return ownerintent.ErrInvalidProof
	}
	if e = ownerIntentReceiptParity6572(ctx, tx, curr); e != nil {
		return e
	}
	res, e := tx.ExecContext(ctx, `UPDATE owner_intent_attempts_6572 SET state='aborted',terminal_at=? WHERE challenge_id=? AND state='running'`, formatTime(time.Now().UTC()), curr.challenge.ID)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil || n != 1 {
		return errIntentIntegrity6572
	}
	return tx.Commit()
}

// A consistent recovery observation is not a fence. Only issueOwnerIntent6572
// may create the next generation under the SQLite writer reservation.
func (s *Store) readOwnerAttempt6572(ctx context.Context, owner common.Address, key string, resolve ...intentCurrentVersion6572) (map[string]any, error) {
	if owner == (common.Address{}) || !ownerintent.ValidKey(key) {
		return nil, ownerintent.ErrInvalidIntent
	}
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = verifyIntentGuards6572(ctx, tx); e != nil {
		return nil, e
	}
	ownerKey := strings.ToLower(owner.Hex())
	a, e := currentIntent6572(ctx, tx, ownerKey, key)
	out := map[string]any{"request_key": key, "status": "not_committed"}
	if errors.Is(e, sql.ErrNoRows) {
		if n, e := receiptCount6572(ctx, tx, ownerKey, key); e != nil || n != 0 {
			return nil, errIntentIntegrity6572
		}
		if e = existingOwnerCredit6572(ctx, tx, ownerKey, key); e != nil {
			return nil, e
		}
		out["execution_state"] = "never_issued"
		out["retry_eligible"] = true
		return out, tx.Commit()
	}
	if e != nil {
		return nil, e
	}
	if e = ownerIntentReceiptParity6572(ctx, tx, a); e != nil {
		return nil, e
	}
	if a.state == "committed" {
		var lookup intentCurrentVersion6572
		if len(resolve) == 1 {
			lookup = resolve[0]
		}
		result, err := readCommittedIntent6572(ctx, tx, a, lookup)
		if err != nil {
			return nil, err
		}
		return result, tx.Commit()
	}
	c := a.challenge
	out["operation"] = c.Intent["operation"]
	out["resource_type"] = c.Intent["resource_type"]
	out["resource_id"] = c.Intent["resource_id"]
	out["request_sha256"] = c.RequestSHA256
	out["intent_sha256"] = c.IntentSHA256
	out["attempt_generation"] = c.Generation
	out["deadline_at"] = formatTime(a.deadline)
	state := a.state
	retry := false
	if state == "aborted" || state == "fenced" {
		state = "aborted"
		retry = true
	} else if !time.Now().UTC().Before(a.deadline) {
		state = "expired"
		retry = true
	} else if state == "running" {
		state = "in_flight"
	}
	out["execution_state"] = state
	out["retry_eligible"] = retry
	return out, tx.Commit()
}

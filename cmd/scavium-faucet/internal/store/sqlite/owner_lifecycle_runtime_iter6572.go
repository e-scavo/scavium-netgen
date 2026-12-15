package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// The runtime latch is written only at application binding under the live
// database lock. Maintenance Open and schema verification never enable it.
// A changed/disabled runtime invalidates prior effective authorization without
// changing raw flags, funds or signed/reconciled historical records.
func (s *Store) setLifecycleRuntime6572(ctx context.Context, r *lifecycleRuntime6572) error {
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var active int
	var chain, role, audience, distributor, conf string
	if e = tx.QueryRowContext(ctx, `SELECT active,chain_id,role_hash,audience,distributor,confirmations FROM owner_lifecycle_runtime_6572 WHERE id=1`).Scan(&active, &chain, &role, &audience, &distributor, &conf); e != nil {
		return e
	}
	next := 0
	nc, nr, na, nd, nf := "", "", "", "", ""
	if r != nil {
		if !r.valid() {
			return errIntentIntegrity6572
		}
		next = 1
		nc = r.chain()
		nr = r.role.Hex()
		na = r.audience
		nd = strings.ToLower(r.distributor.Hex())
		nf = strconv.FormatUint(r.confirmations, 10)
	}
	if active == next && chain == nc && role == nr && audience == na && distributor == nd && conf == nf {
		return tx.Commit()
	}
	if active == 1 {
		stamp := formatTime(time.Now().UTC())
		if _, e = tx.ExecContext(ctx, `UPDATE owner_lifecycle_tokens_6572 SET generation=generation+1,state=CASE WHEN state='enabled' THEN 'resume_required' ELSE state END,updated_at=? WHERE state<>'blocked'`, stamp); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,state=CASE WHEN state='enabled' THEN 'resume_required' ELSE state END,updated_at=? WHERE state<>'blocked'`, stamp); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('owner_lifecycle_runtime_fence_6572','system','owner_lifecycle',?,?)`, fmt.Sprintf("previous_active=%d;new_active=%d", active, next), stamp); e != nil {
			return e
		}
	}
	if e = strictOne6572(tx.ExecContext(ctx, `UPDATE owner_lifecycle_runtime_6572 SET active=?,chain_id=?,role_hash=?,audience=?,distributor=?,confirmations=? WHERE id=1`, next, nc, nr, na, nd, nf)); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) DisableOwnerLifecycleRuntime6572(ctx context.Context) error {
	return s.setLifecycleRuntime6572(ctx, nil)
}

// A previously bound adapter must not issue or commit positive permissions
// after the runtime has been fenced by a different configuration.
func (r lifecycleRuntime6572) requireBound(ctx context.Context, tx *sql.Tx) error {
	ok, e := r.bindingMatches(ctx, tx)
	if e != nil {
		return e
	}
	if !ok {
		return errIntentIntegrity6572
	}
	return nil
}

func (r lifecycleRuntime6572) bindingMatches(ctx context.Context, tx *sql.Tx) (bool, error) {
	if !r.bound {
		return true, nil
	}
	var n int
	e := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_lifecycle_runtime_6572 WHERE id=1 AND active=1 AND chain_id=? AND role_hash=? AND audience=? AND distributor=? AND confirmations=?`, r.chain(), r.role.Hex(), r.audience, strings.ToLower(r.distributor.Hex()), strconv.FormatUint(r.confirmations, 10)).Scan(&n)
	if e != nil {
		return false, e
	}
	return n == 1, nil
}

// PrepareOwnerLifecycle6572 classifies disabled published approvals even if
// the current runtime is disabled, so legacy configuration cannot bypass the
// effective managed gate on first installation. No raw flags are changed.
func (s *Store) PrepareOwnerLifecycle6572(ctx context.Context) error {
	if e := s.verifyOwner6572Schema(ctx); e != nil {
		return e
	}
	return s.bootstrapLifecycle6572(ctx)
}

// CheckOwnerLifecycleStaticToken6572 rejects configured IDs or contract aliases
// of managed/blocked tokens. Run before enabling the runtime AND before
// resolving a configured claim token, because enrollment can occur after boot.
func (s *Store) CheckOwnerLifecycleStaticToken6572(ctx context.Context, id string, address common.Address) error {
	var n int
	addr := strings.ToLower(address.Hex())
	e := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens t WHERE `+lifecycleManagedSQL6572("t.id")+` AND (lower(t.id)=lower(?) OR (?<>0 AND lower(t.token_address)=?))`, id, address != (common.Address{}), addr).Scan(&n)
	if e != nil {
		return e
	}
	if n != 0 {
		return fmt.Errorf("configured faucet token conflicts with owner lifecycle 6572: %s", id)
	}
	return ctx.Err()
}

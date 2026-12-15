package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"reflect"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

const lifecycleTokenEffectiveSQL6572 = `EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 lc_l JOIN faucet_tokens lc_t ON lc_t.id=lc_l.token_id JOIN wallet_token_publication_6569 lc_p ON lc_p.token_id=lc_l.token_id JOIN token_registrations lc_r ON lc_r.id=lc_l.registration_id WHERE lc_l.token_id={TOKEN} AND lc_l.state='enabled' AND lc_l.held=0 AND EXISTS(SELECT 1 FROM owner_lifecycle_runtime_6572 rt WHERE rt.id=1 AND rt.active=1 AND rt.chain_id=lc_l.chain_id AND (lc_l.authority_mechanism='owner()' OR lc_l.authority_mechanism='access_control:'||rt.role_hash)) AND lc_t.enabled=1 AND lc_t.source='wallet_registration' AND lc_t.token_type='erc20' AND lower(lc_t.owner_address)=lc_l.owner_address AND lower(lc_t.token_address)=lc_l.token_contract AND lc_p.listed=1 AND lc_p.curation_status IN ('provisional','curated') AND lower(lc_p.owner_address)=lc_l.owner_address AND lower(lc_p.token_address)=lc_l.token_contract AND lc_r.status='approved' AND lc_r.token_id=lc_l.token_id AND lower(lc_r.owner_address)=lc_l.owner_address AND lower(lc_r.token_address)=lc_l.token_contract)`
const lifecycleCampaignEffectiveSQL6572 = `EXISTS(SELECT 1 FROM owner_lifecycle_campaigns_6572 lc_c JOIN campaigns lc_b ON lc_b.id=lc_c.campaign_id JOIN owner_lifecycle_tokens_6572 lc_l ON lc_l.token_id=lc_c.token_id WHERE lc_c.campaign_id={CAMPAIGN} AND lc_c.token_id={TOKEN} AND lc_c.state='enabled' AND lc_c.held=0 AND lc_b.enabled=1 AND lc_b.token_id=lc_c.token_id AND lower(lc_b.owner_address)=lc_c.owner_address AND lc_c.owner_address=lc_l.owner_address AND lc_c.token_authorization_generation=lc_l.generation)`

func lifecycleManagedSQL6572(token string) string {
	return "(EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=" + token + ") OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=" + token + "))"
}
func lifecycleTokenGateSQL6572(token string) string {
	return "(NOT " + lifecycleManagedSQL6572(token) + " OR " + strings.ReplaceAll(lifecycleTokenEffectiveSQL6572, "{TOKEN}", token) + ")"
}
func lifecycleCampaignGateSQL6572(token, campaign string) string {
	q := strings.NewReplacer("{TOKEN}", token, "{CAMPAIGN}", campaign).Replace(lifecycleCampaignEffectiveSQL6572)
	return "(NOT " + lifecycleManagedSQL6572(token) + " OR (" + strings.ReplaceAll(lifecycleTokenEffectiveSQL6572, "{TOKEN}", token) + " AND " + q + "))"
}
func requireLifecycleClaimGate6572(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, claim string) error {
	var n int
	if e := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests r WHERE r.id=? AND NOT "+lifecycleCampaignGateSQL6572("r.token_id", "r.campaign_id"), claim).Scan(&n); e != nil {
		return e
	}
	if n != 0 {
		return fmt.Errorf("owner_lifecycle_blocked")
	}
	return nil
}
func verifyLifecycleBarriers6572(ctx context.Context, tx *sql.Tx) error {
	data, e := fs.ReadFile(migrations.FS, "118_owner_lifecycle_barriers_6572.sql")
	if e != nil {
		return e
	}
	matches := intentDDL6572.FindAllStringSubmatch(string(data), -1)
	if len(matches) != 20 {
		return fmt.Errorf("owner lifecycle barrier count %d", len(matches))
	}
	for _, m := range matches {
		var got string
		if e = tx.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type=? AND name=?`, strings.ToLower(m[1]), m[2]).Scan(&got); e != nil {
			return e
		}
		a, e := migrationDDLTokens6132(m[0])
		if e != nil {
			return e
		}
		b, e := migrationDDLTokens6132(got)
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(a, b) {
			return fmt.Errorf("owner lifecycle barrier mismatch %s", m[2])
		}
	}
	var n int
	if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_lifecycle_write_permit_6572`).Scan(&n); e != nil {
		return e
	}
	if n != 0 {
		return errIntentIntegrity6572
	}
	if e = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_lifecycle_runtime_6572 WHERE id=1`).Scan(&n); e != nil {
		return e
	}
	if n != 1 {
		return errIntentIntegrity6572
	}
	return nil
}
func startLifecyclePermit6572(ctx context.Context, tx *sql.Tx, token, id, operation, challenge string) error {
	return strictOne6572(tx.ExecContext(ctx, `INSERT INTO owner_lifecycle_write_permit_6572(id,token_id,resource_id,operation,challenge_id) VALUES(1,?,?,?,?)`, token, id, operation, challenge))
}
func endLifecyclePermit6572(ctx context.Context, tx *sql.Tx) error {
	return strictOne6572(tx.ExecContext(ctx, `DELETE FROM owner_lifecycle_write_permit_6572 WHERE id=1`))
}
func (s *Store) verifyOwner6572Schema(ctx context.Context) error {
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = verifyIntentGuards6572(ctx, tx); e != nil {
		return e
	}
	if e = verifyLifecycleGuards6572(ctx, tx); e != nil {
		return e
	}
	return verifyLifecycleBarriers6572(ctx, tx)
}

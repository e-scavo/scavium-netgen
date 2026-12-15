package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

var ownerResourceID6569 = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$`)
var invitationNew6569 = regexp.MustCompile(`^[a-f0-9]{32,64}$`)

var catalogColumns6569 = `t.id,t.symbol,t.name,t.token_type,t.token_address,t.decimals,t.amount_wei,CASE WHEN ` + lifecycleTokenGateSQL6572("t.id") + ` THEN t.enabled ELSE 0 END,
    COALESCE(p.listed,t.enabled),COALESCE(p.curation_status,'legacy'),COALESCE(p.description,''),COALESCE(p.website,''),COALESCE(p.updated_at,t.updated_at)`

const catalogJoin6569 = ` FROM faucet_tokens t LEFT JOIN wallet_token_publication_6569 p ON p.token_id=t.id `
const catalogBinding6569 = `(p.token_id IS NULL OR (lower(p.owner_address)=lower(t.owner_address) AND lower(p.token_address)=lower(t.token_address)))`

func scanCatalog6569(row interface{ Scan(...any) error }) (domain.CatalogToken6569, error) {
	var v domain.CatalogToken6569
	var enabled, listed int
	err := row.Scan(&v.ID, &v.Symbol, &v.Name, &v.Type, &v.Address, &v.Decimals, &v.AmountWei, &enabled, &listed, &v.CurationStatus, &v.Description, &v.Website, &v.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return v, domain.ErrNotFound
	}
	if err != nil {
		return v, err
	}
	amount, ok := new(big.Int).SetString(v.AmountWei, 10)
	if !ownerResourceID6569.MatchString(v.ID) || !ok || amount.Sign() <= 0 || amount.BitLen() > 256 || amount.String() != v.AmountWei ||
		enabled < 0 || enabled > 1 || listed < 0 || listed > 1 || v.Decimals < 0 || v.Decimals > 36 ||
		(v.Type != "erc20" && v.Type != "native") || (v.Type == "erc20" && (!common.IsHexAddress(v.Address) || common.HexToAddress(v.Address) == (common.Address{}))) {
		return v, errors.New("invalid catalog state")
	}
	switch v.CurationStatus {
	case "legacy", "provisional", "curated", "suspended":
	default:
		return v, errors.New("invalid curation state")
	}
	v.DistributionEnabled = enabled == 1
	v.Published = listed == 1 && v.CurationStatus != "suspended"
	return v, nil
}

func (s *Store) ListDiscoveryTokens6569(ctx context.Context) ([]domain.CatalogToken6569, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE `+catalogBinding6569+`
        AND ((p.token_id IS NULL AND t.enabled=1) OR (p.listed=1 AND p.curation_status!='suspended')) ORDER BY t.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CatalogToken6569{}
	for rows.Next() {
		v, e := scanCatalog6569(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) ListOwnerTokens6569(ctx context.Context, owner common.Address, limit, offset int) ([]domain.CatalogToken6569, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return nil, err
	}
	if owner == (common.Address{}) || !validOwnerPage6569(limit, offset) {
		return nil, domain.ErrOwnerResourceInvalid6569
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE lower(t.owner_address)=lower(?) AND `+catalogBinding6569+` ORDER BY t.id LIMIT ? OFFSET ?`, owner.Hex(), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CatalogToken6569{}
	for rows.Next() {
		v, e := scanCatalog6569(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func validOwnerPage6569(limit, offset int) bool {
	return limit >= 1 && limit <= 500 && offset >= 0 && offset <= 1000000
}
func (s *Store) ListOwnerRegistrations6569(ctx context.Context, owner common.Address, limit, offset int) ([]domain.OwnerRegistration6569, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return nil, err
	}
	if owner == (common.Address{}) || !validOwnerPage6569(limit, offset) {
		return nil, domain.ErrOwnerResourceInvalid6569
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,token_id,symbol,name,token_address,status,reason,created_at,updated_at,token_type,decimals,amount_wei,daily_budget_wei
        FROM token_registrations WHERE lower(owner_address)=lower(?) ORDER BY id LIMIT ? OFFSET ?`, owner.Hex(), limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.OwnerRegistration6569{}
	for rows.Next() {
		var v domain.OwnerRegistration6569
		if e := rows.Scan(&v.ID, &v.TokenID, &v.Symbol, &v.Name, &v.Address, &v.Status, &v.Reason, &v.CreatedAt, &v.UpdatedAt, &v.TokenType, &v.Decimals, &v.AmountWei, &v.DailyBudgetWei); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) ListDiscoveryCampaigns6569(ctx context.Context, token string, limit, offset int) ([]domain.Campaign, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return nil, err
	}
	if !ownerResourceID6569.MatchString(token) || !validOwnerPage6569(limit, offset) {
		return nil, domain.ErrOwnerResourceInvalid6569
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,token_id,scope,budget_wei,CASE WHEN `+lifecycleCampaignGateSQL6572("c.token_id", "c.id")+` THEN c.enabled ELSE 0 END,starts_at,ends_at,owner_address,created_at,updated_at
        FROM campaigns c WHERE token_id=? AND scope='public' ORDER BY id LIMIT ? OFFSET ?`, token, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Campaign{}
	for rows.Next() {
		v, e := scanCampaign(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

const ownerCampaignWhere6569 = `c.id=? AND lower(c.owner_address)=lower(?) AND lower(t.owner_address)=lower(?)`
const ownerCampaignJoin6569 = ` FROM campaigns c JOIN faucet_tokens t ON t.id=c.token_id `

func ownerCampaignScope6569(ctx context.Context, tx *sql.Tx, owner common.Address, id string) (string, error) {
	var scope string
	err := tx.QueryRowContext(ctx, `SELECT c.scope`+ownerCampaignJoin6569+` WHERE `+ownerCampaignWhere6569, id, owner.Hex(), owner.Hex()).Scan(&scope)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return scope, err
}

// One read transaction pins ownership and page together. Never filter a
// global paginated result after the fact, and never expose a private code
// in the claim-history projection.
func (s *Store) OwnerCampaignResource6569(ctx context.Context, owner common.Address, id, kind string, limit, offset int) (any, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return nil, err
	}
	if owner == (common.Address{}) || !ownerResourceID6569.MatchString(id) || !validOwnerPage6569(limit, offset) {
		return nil, domain.ErrOwnerResourceInvalid6569
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err = ownerCampaignScope6569(ctx, tx, owner, id); err != nil {
		return nil, err
	}
	var out any
	switch kind {
	case "invitations":
		rows, e := tx.QueryContext(ctx, `SELECT code,max_uses,uses,enabled,updated_at FROM invitation_codes WHERE campaign_id=? ORDER BY code LIMIT ? OFFSET ?`, id, limit, offset)
		if e != nil {
			return nil, e
		}
		list := []domain.OwnerInvitation6569{}
		for rows.Next() {
			var v domain.OwnerInvitation6569
			if e = rows.Scan(&v.Code, &v.MaxUses, &v.Uses, &v.Enabled, &v.UpdatedAt); e != nil {
				rows.Close()
				return nil, e
			}
			list = append(list, v)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
		out = list
	case "allowlist":
		rows, e := tx.QueryContext(ctx, `SELECT address,note,created_at FROM campaign_allowlist WHERE campaign_id=? ORDER BY address LIMIT ? OFFSET ?`, id, limit, offset)
		if e != nil {
			return nil, e
		}
		list := []domain.OwnerAllowlist6569{}
		for rows.Next() {
			var v domain.OwnerAllowlist6569
			if e = rows.Scan(&v.Address, &v.Note, &v.CreatedAt); e != nil {
				rows.Close()
				return nil, e
			}
			list = append(list, v)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
		out = list
	case "claims":
		rows, e := tx.QueryContext(ctx, `
        SELECT r.id, r.address, r.token_id, r.token_symbol, r.token_type,
               r.token_address, r.token_decimals, r.amount_wei, r.status,
               r.reason, r.retry_count, r.next_attempt_at, r.campaign_id,
               r.invitation_code, r.created_at, r.updated_at,
               t.tx_hash, typeof(t.tx_hash), t.status, typeof(t.status),
               (SELECT COUNT(*) FROM transactions WHERE request_id = r.id)
        FROM requests AS r
        LEFT JOIN transactions AS t ON t.id = (
            SELECT id FROM transactions WHERE request_id = r.id
            ORDER BY id LIMIT 1
        )
        WHERE r.campaign_id = ?
        ORDER BY unixepoch(substr(r.created_at, 1, 19) || CASE WHEN substr(r.created_at, -1) = 'Z' THEN 'Z' ELSE substr(r.created_at, -6) END) DESC,
                 CASE WHEN instr(r.created_at, '.') = 0 THEN '000000000' ELSE substr(substr(r.created_at, instr(r.created_at, '.') + 1, length(r.created_at) - instr(r.created_at, '.') - CASE WHEN substr(r.created_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END DESC, r.id DESC
        LIMIT ? OFFSET ?
    `, id, limit, offset)
		if e != nil {
			return nil, e
		}
		list := []domain.OwnerClaim6569{}
		for rows.Next() {
			observed := &publicPaymentClaimScan6488_24{row: rows}
			claim, e := scanClaim(observed)
			if e == nil {
				claim, e = observed.verifiedClaim6488_27(claim)
			}
			if e != nil {
				rows.Close()
				return nil, e
			}
			v := domain.OwnerClaim6569{ID: claim.ID, CampaignID: claim.CampaignID, TokenID: claim.TokenID, Address: claim.Address.Hex(), AmountWei: claim.AmountWei.String(), Status: string(claim.Status), CreatedAt: formatTime(claim.CreatedAt), UpdatedAt: formatTime(claim.UpdatedAt)}
			if claim.Transaction != nil {
				v.TxHash = claim.Transaction.Hash.Hex()
			}
			list = append(list, v)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
		out = list
	default:
		return nil, domain.ErrOwnerResourceInvalid6569
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}
func validDescription6569(s string, max int) bool {
	if !utf8.ValidString(s) || len(s) > max {
		return false
	}
	for _, r := range s {
		if r < 32 && r != '\n' && r != '\t' || r == 127 {
			return false
		}
	}
	return true
}
func validateOwnerResource6569(r domain.OwnerResourceRequest6569) error {
	invalid := domain.ErrOwnerResourceInvalid6569
	if !ownerResourceID6569.MatchString(r.Target) || !domain.ValidTokenDisableReplayKey5086(r.RequestKey) {
		return invalid
	}
	switch r.Kind {
	case "token":
		if r.Action != "update" || r.Code != "" || r.Address != "" || r.Note != "" || r.MaxUses != 0 || (r.Description == nil && r.Website == nil && r.Published == nil) {
			return invalid
		}
		if r.Description != nil && !validDescription6569(*r.Description, 2000) {
			return invalid
		}
		if r.Website != nil && *r.Website != "" {
			u, e := url.Parse(*r.Website)
			if e != nil || len(*r.Website) > 512 || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
				return invalid
			}
		}
	case "invitations":
		if r.Description != nil || r.Website != nil || r.Published != nil || r.Address != "" || r.Note != "" || r.Code == "" || len(r.Code) > 128 || strings.TrimSpace(r.Code) != r.Code || !validDescription6569(r.Code, 128) {
			return invalid
		}
		if r.Action == "create" {
			if !invitationNew6569.MatchString(r.Code) || r.MaxUses < 1 || r.MaxUses > 1000000 {
				return invalid
			}
		} else if r.Action != "disable" || r.MaxUses != 0 {
			return invalid
		}
	case "allowlist":
		if r.Description != nil || r.Website != nil || r.Published != nil || r.Code != "" || r.MaxUses != 0 || !common.IsHexAddress(r.Address) || common.HexToAddress(r.Address) == (common.Address{}) || !validDescription6569(r.Note, 512) {
			return invalid
		}
		if r.Action != "add" && (r.Action != "remove" || r.Note != "") {
			return invalid
		}
	default:
		return invalid
	}
	return nil
}
func hashOwnerResource6569(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
func ownerTokenState6569(ctx context.Context, tx *sql.Tx, owner common.Address, id string) (domain.CatalogToken6569, error) {
	return scanCatalog6569(tx.QueryRowContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE t.id=? AND lower(t.owner_address)=lower(?) AND `+catalogBinding6569, id, owner.Hex()))
}
func ownerResourceState6569(ctx context.Context, tx *sql.Tx, owner common.Address, r domain.OwnerResourceRequest6569) (any, error) {
	switch r.Kind {
	case "token":
		return ownerTokenState6569(ctx, tx, owner, r.Target)
	case "invitations":
		var v domain.OwnerInvitation6569
		err := tx.QueryRowContext(ctx, `SELECT code,max_uses,uses,enabled,updated_at FROM invitation_codes WHERE code=? AND campaign_id=?`, r.Code, r.Target).Scan(&v.Code, &v.MaxUses, &v.Uses, &v.Enabled, &v.UpdatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return v, err
	case "allowlist":
		var v domain.OwnerAllowlist6569
		err := tx.QueryRowContext(ctx, `SELECT address,note,created_at FROM campaign_allowlist WHERE campaign_id=? AND lower(address)=lower(?)`, r.Target, r.Address).Scan(&v.Address, &v.Note, &v.CreatedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return v, err
	}
	return nil, domain.ErrOwnerResourceInvalid6569
}

// The historical non-economic operations retain generic proofs and receipts,
// but cannot change a managed resource through a hold or invalid identity.
// Read the durable runtime in the same writer as the business mutation.
func guardOwnerResourceLifecycle6572(ctx context.Context, tx *sql.Tx, owner common.Address, r domain.OwnerResourceRequest6569) error {
	var active int
	var chainID, role string
	if e := tx.QueryRowContext(ctx, `SELECT active,chain_id,role_hash FROM owner_lifecycle_runtime_6572 WHERE id=1`).Scan(&active, &chainID, &role); e != nil {
		return e
	}
	if r.Kind == "token" {
		l, e := readLifecycleToken6572(ctx, tx, r.Target, owner, chainID, common.HexToHash(role))
		if e != nil {
			return e
		}
		if l.mode == "legacy" {
			return nil
		}
		// Allow a withdrawn publication to be restored via the existing verified
		// publication path, but never a suspended, revoked or held resource.
		if l.mode != "managed" || active != 1 || l.held || (!l.eligible && !(l.reason == "publication_withdrawn" && r.Published != nil && *r.Published && !l.token.Enabled)) {
			return domain.ErrOwnerResourceConflict6569
		}
		return nil
	}
	c, e := readLifecycleCampaign6572(ctx, tx, r.Target, owner, chainID, common.HexToHash(role))
	if e != nil {
		return e
	}
	if c.token.mode != "legacy" && (active != 1 || !c.eligible) {
		return domain.ErrOwnerResourceConflict6569
	}
	return nil
}

// All mutations reserve the one-use challenge before the ownership read,
// then commit ownership, change, receipt and audit through the existing
// transaction wrapper. A replay is read-only except for its fresh proof.
func (s *Store) MutateOwnerResource6569(ctx context.Context, owner common.Address, challenge, signature string, r domain.OwnerResourceRequest6569, evidence *chain.AuthorityEvidence, rpc chain.AuthorityReader, chainID int64, depth uint64) (bool, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return false, err
	}
	if err := validateOwnerResource6569(r); err != nil {
		return false, err
	}
	if r.Kind == "allowlist" {
		r.Address = common.HexToAddress(r.Address).Hex()
	}
	replay := false
	err := s.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, func(ctx context.Context) error {
		tx, own, err := s.ownerCampaignTx5801(ctx)
		if err != nil {
			return err
		}
		defer ownerCampaignRollback5801(tx, own)
		if r.Kind != "token" {
			scope, e := ownerCampaignScope6569(ctx, tx, owner, r.Target)
			if e != nil {
				return e
			}
			// Removal/disable is permitted after a scope change. New entries
			// are meaningful only in their actual restricted campaign scope.
			if r.Action == "create" && scope != "invite" || r.Action == "add" && scope != "allowlist" {
				return domain.ErrOwnerResourceConflict6569
			}
		}
		before, err := ownerResourceState6569(ctx, tx, owner, r)
		if err != nil {
			return err
		}
		hash := hashOwnerResource6569([]any{r.Kind, r.Target, r})
		var saved, state string
		err = tx.QueryRowContext(ctx, `SELECT request_sha256,state_sha256 FROM wallet_owner_resource_receipts_6569 WHERE owner_address=? AND request_key=?`, owner.Hex(), r.RequestKey).Scan(&saved, &state)
		if err == nil {
			if saved != hash || state != hashOwnerResource6569(before) {
				return domain.ErrOwnerResourceConflict6569
			}
			replay = true
			return ownerCampaignCommit5801(ctx, tx, own)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err = guardOwnerResourceLifecycle6572(ctx, tx, owner, r); err != nil {
			return err
		}
		now := formatTime(time.Now().UTC())
		switch r.Kind {
		case "token":
			old := before.(domain.CatalogToken6569)
			if r.Published != nil && *r.Published {
				if old.CurationStatus == "suspended" || evidence == nil || rpc == nil || depth == 0 ||
					validateActivationIdentity1044(*evidence, chainID, common.HexToAddress(old.Address), owner) != nil ||
					evidence.Name != old.Name || evidence.Symbol != old.Symbol || int(evidence.Decimals) != old.Decimals ||
					validateActivationEvidence(ctx, *evidence) != nil {
					return domain.ErrOwnerResourceConflict6569
				}
				// Old disabled tokens may have been administratively revoked.
				// Only an already-issued publication or a live legacy token
				// can be republished by its owner. Admin review of legacy
				// disabled tokens remains explicit.
				var registered int
				if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM wallet_token_publication_6569 WHERE token_id=?`, r.Target).Scan(&registered); err != nil {
					return err
				}
				if (registered == 0 || old.CurationStatus == "legacy") && !old.DistributionEnabled {
					return domain.ErrOwnerResourceConflict6569
				}
			}
			listed := old.Published
			if old.CurationStatus == "suspended" {
				// Preserve the owner's stored listing intent during suspension.
				if err = tx.QueryRowContext(ctx, `SELECT listed FROM wallet_token_publication_6569 WHERE token_id=?`, r.Target).Scan(&listed); err != nil {
					return err
				}
			}
			if r.Published != nil {
				listed = *r.Published
			}
			var rawEnabled int
			if err = tx.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, r.Target).Scan(&rawEnabled); err != nil {
				return err
			}
			if rawEnabled != 0 && !listed {
				return domain.ErrOwnerResourceConflict6569
			}
			desc, site := old.Description, old.Website
			if r.Description != nil {
				desc = *r.Description
			}
			if r.Website != nil {
				site = *r.Website
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO wallet_token_publication_6569(token_id,owner_address,token_address,listed,curation_status,description,website,updated_at)
                VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(token_id) DO UPDATE SET listed=excluded.listed,description=excluded.description,website=excluded.website,updated_at=excluded.updated_at`,
				r.Target, owner.Hex(), old.Address, boolInt(listed), old.CurationStatus, desc, site, now)
		case "invitations":
			if r.Action == "create" {
				// Never reuse a code (even disabled/consumed), or disclose the
				// campaign that already owns it.
				var count int
				if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM invitation_codes WHERE code=?`, r.Code).Scan(&count); err != nil {
					return err
				}
				if count != 0 {
					return domain.ErrOwnerResourceConflict6569
				}
				_, err = tx.ExecContext(ctx, `INSERT INTO invitation_codes(code,campaign_id,max_uses,uses,enabled,created_at,updated_at) VALUES(?,?,?,0,1,?,?)`, r.Code, r.Target, r.MaxUses, now, now)
			} else {
				if before == nil {
					return domain.ErrNotFound
				}
				_, err = tx.ExecContext(ctx, `UPDATE invitation_codes SET enabled=0,updated_at=? WHERE code=? AND campaign_id=? AND enabled=1`, now, r.Code, r.Target)
			}
		case "allowlist":
			if r.Action == "add" {
				if before != nil {
					if before.(domain.OwnerAllowlist6569).Note != r.Note {
						return domain.ErrOwnerResourceConflict6569
					}
				} else {
					_, err = tx.ExecContext(ctx, `INSERT INTO campaign_allowlist(campaign_id,address,note,created_at) VALUES(?,?,?,?)`, r.Target, r.Address, r.Note, now)
				}
			} else {
				_, err = tx.ExecContext(ctx, `DELETE FROM campaign_allowlist WHERE campaign_id=? AND lower(address)=lower(?)`, r.Target, r.Address)
			}
		}
		if err != nil {
			return err
		}
		after, err := ownerResourceState6569(ctx, tx, owner, r)
		if err != nil {
			return err
		}
		// No invitation credential or metadata content is written to audit.
		if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "wallet_"+r.Kind+"_"+r.Action, owner.Hex(), r.Target, hash, now); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO wallet_owner_resource_receipts_6569(owner_address,request_key,request_sha256,state_sha256,created_at) VALUES(?,?,?,?,?)`, owner.Hex(), r.RequestKey, hash, hashOwnerResource6569(after), now); err != nil {
			return err
		}
		if r.Kind == "token" && r.Published != nil && *r.Published {
			if err = chain.RecheckAuthorityCanonicalBeforeCommit4963(ctx, rpc, *evidence, depth); err != nil {
				return err
			}
			if err = validateActivationEvidence(ctx, *evidence); err != nil {
				return err
			}
		}
		return ownerCampaignCommit5801(ctx, tx, own)
	})
	return replay, err
}

// Global moderation changes the listing only, never payout authority or
// owner financial settings. The existing verified disable path comes first.
func (s *Store) ModeratePublication6569(ctx context.Context, id, action, actor, expected string) (domain.CatalogToken6569, error) {
	var out domain.CatalogToken6569
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return out, err
	}
	if !ownerResourceID6569.MatchString(id) || strings.TrimSpace(actor) == "" || (action != "curate" && action != "suspend") || expected == "" {
		return out, domain.ErrOwnerResourceInvalid6569
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	old, err := scanCatalog6569(tx.QueryRowContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE t.id=? AND `+catalogBinding6569, id))
	if err != nil {
		return out, err
	}
	var owner string
	var rawEnabled int
	if err = tx.QueryRowContext(ctx, `SELECT owner_address,enabled FROM faucet_tokens WHERE id=?`, id).Scan(&owner, &rawEnabled); err != nil {
		return out, err
	}
	if old.UpdatedAt != expected || action == "suspend" && rawEnabled != 0 {
		return out, domain.ErrOwnerResourceConflict6569
	}
	listed := old.Published
	if old.CurationStatus == "suspended" {
		if err = tx.QueryRowContext(ctx, `SELECT listed FROM wallet_token_publication_6569 WHERE token_id=?`, id).Scan(&listed); err != nil {
			return out, err
		}
	}
	// Explicit admin curation publishes a legacy row; existing owner opt-out
	// remains respected. Suspension is reversible by a subsequent curation.
	var exists int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM wallet_token_publication_6569 WHERE token_id=?`, id).Scan(&exists); err != nil {
		return out, err
	}
	if action == "curate" && exists == 0 {
		listed = true
	}
	state := "curated"
	if action == "suspend" {
		state = "suspended"
	}
	now := formatTime(time.Now().UTC())
	_, err = tx.ExecContext(ctx, `INSERT INTO wallet_token_publication_6569(token_id,owner_address,token_address,listed,curation_status,description,website,updated_at)
       VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(token_id) DO UPDATE SET curation_status=excluded.curation_status,updated_at=excluded.updated_at`, id, owner, old.Address, boolInt(listed), state, old.Description, old.Website, now)
	if err != nil {
		return out, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "token_publication_"+action, actor, id, state, now); err != nil {
		return out, err
	}
	out, err = scanCatalog6569(tx.QueryRowContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE t.id=?`, id))
	if err != nil {
		return out, err
	}
	if err = tx.Commit(); err != nil {
		return domain.CatalogToken6569{}, err
	}
	return out, nil
}

// Expose validation to the service before expensive on-chain verification.
func ValidateOwnerResource6569(r domain.OwnerResourceRequest6569) error {
	return validateOwnerResource6569(r)
}

func (s *Store) PublicationByID6569(ctx context.Context, id string) (domain.CatalogToken6569, error) {
	if err := s.requireLifecycleWrite1043(ctx); err != nil {
		return domain.CatalogToken6569{}, err
	}
	if !ownerResourceID6569.MatchString(id) {
		return domain.CatalogToken6569{}, domain.ErrOwnerResourceInvalid6569
	}
	return scanCatalog6569(s.db.QueryRowContext(ctx, `SELECT `+catalogColumns6569+catalogJoin6569+`WHERE t.id=? AND `+catalogBinding6569, id))
}

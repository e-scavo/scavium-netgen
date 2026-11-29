package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

var ErrAllowlistRequestKeyConflict = errors.New("allowlist request key conflict")
var ErrAllowlistReplayStateConflict = errors.New("allowlist replay state conflict")

// AddCampaignAllowlistEntryWithAuditKey records the allowlist entry, its audit
// and the idempotency receipt in one transaction. Receipts are never pruned.
func (s *Store) AddCampaignAllowlistEntryWithAuditKey(ctx context.Context, entry domain.CampaignAllowlistEntry, actor, key string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	entry.CampaignID, entry.Note, actor, key = strings.TrimSpace(entry.CampaignID), strings.TrimSpace(entry.Note), strings.TrimSpace(actor), strings.TrimSpace(key)
	if entry.CampaignID == "" || entry.Address == (common.Address{}) || actor == "" || key == "" || len(key) > 128 {
		return errors.New("invalid keyed allowlist inputs")
	}
	address := entry.Address.Hex()
	payload := fmt.Sprintf("%d:%s|%d:%s|%d:%s", len(entry.CampaignID), entry.CampaignID, len(address), address, len(entry.Note), entry.Note)
	digest := sha256.Sum256([]byte(payload))
	hash := hex.EncodeToString(digest[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldHash, oldCampaign, oldAddress, oldNote, oldGeneration string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,campaign_id,address,note,state_generation FROM admin_allowlist_request_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldHash, &oldCampaign, &oldAddress, &oldNote, &oldGeneration)
	if err == nil {
		if oldHash != hash || oldCampaign != entry.CampaignID || oldAddress != address || oldNote != entry.Note {
			return ErrAllowlistRequestKeyConflict
		}
		var currentNote, currentGeneration string
		err = tx.QueryRowContext(ctx, `SELECT note,created_at FROM campaign_allowlist WHERE campaign_id=? AND address=?`, entry.CampaignID, address).Scan(&currentNote, &currentGeneration)
		if errors.Is(err, sql.ErrNoRows) || err == nil && currentNote != oldNote || oldGeneration == "" || currentGeneration != oldGeneration {
			return ErrAllowlistReplayStateConflict
		}
		return err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now := formatTime(time.Now().UTC())
	var exists int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=?`, entry.CampaignID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return domain.ErrNotFound
	}
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO campaign_allowlist(campaign_id,address,note,created_at) VALUES(?,?,?,?)`, entry.CampaignID, address, entry.Note, now)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	var persistedNote, persistedGeneration string
	if err = tx.QueryRowContext(ctx, `SELECT note,created_at FROM campaign_allowlist WHERE campaign_id=? AND address=?`, entry.CampaignID, address).Scan(&persistedNote, &persistedGeneration); err != nil {
		return err
	}
	if n == 0 && persistedNote != entry.Note {
		return ErrAllowlistReplayStateConflict
	}
	if n == 1 {
		if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "campaign_allowlist_add", actor, entry.CampaignID, "", now); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at,state_generation) VALUES(?,?,?,?,?,?,?,?)`, actor, key, hash, entry.CampaignID, address, entry.Note, now, persistedGeneration); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

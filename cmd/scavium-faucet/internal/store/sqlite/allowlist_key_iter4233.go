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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

var ErrAllowlistRequestKeyConflict = errors.New("allowlist request key conflict")
var ErrAllowlistReplayStateConflict = errors.New("allowlist replay state conflict")

// AddCampaignAllowlistEntryWithAuditKey records the allowlist entry, its audit
// and the idempotency receipt in one transaction. Receipts are never pruned.
func (s *Store) AddCampaignAllowlistEntryWithAuditKey(ctx context.Context, entry domain.CampaignAllowlistEntry, actor, key string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	entry.CampaignID, entry.Note, actor = strings.TrimSpace(entry.CampaignID), strings.TrimSpace(entry.Note), strings.TrimSpace(actor)
	if entry.CampaignID == "" || entry.Address == (common.Address{}) || actor == "" || !validAdminTokenKey4463(key) {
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
	var oldHash, oldCampaign, oldAddress, oldNote, oldGeneration, oldReceiptAt, oldReceiptKind string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,campaign_id,address,note,state_generation,created_at,receipt_kind FROM admin_allowlist_request_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldHash, &oldCampaign, &oldAddress, &oldNote, &oldGeneration, &oldReceiptAt, &oldReceiptKind)
	if err == nil {
		if oldHash != hash || oldCampaign != entry.CampaignID || oldAddress != address || oldNote != entry.Note {
			return ErrAllowlistRequestKeyConflict
		}
		var currentNote, currentGeneration string
		err = tx.QueryRowContext(ctx, `SELECT note,created_at FROM campaign_allowlist WHERE campaign_id=? AND address=?`, entry.CampaignID, address).Scan(&currentNote, &currentGeneration)
		if errors.Is(err, sql.ErrNoRows) || err == nil && currentNote != oldNote || oldGeneration == "" || currentGeneration != oldGeneration {
			return ErrAllowlistReplayStateConflict
		}
		if err != nil {
			return err
		}
		// Iter6000: new receipts distinguish an insertion from an existing-row
		// no-op. A backdated row+generation must never downgrade an inserted
		// receipt into the weaker legacy no-op evidence path.
		if oldReceiptKind != "" && oldReceiptKind != "insert" && oldReceiptKind != "noop" {
			return ErrAllowlistReplayStateConflict
		}
		if oldReceiptKind == "insert" && oldReceiptAt != oldGeneration {
			return ErrAllowlistReplayStateConflict
		}
		if oldReceiptKind == "noop" && oldReceiptAt == oldGeneration {
			return ErrAllowlistReplayStateConflict
		}
		// Iter5910: preserve historical no-op receipts, but an entry actually
		// inserted by a keyed operation requires its original unique audit.
		currentAudit, auditErr := allowlistReceiptAuditCurrent5910(ctx, tx, actor, oldCampaign, oldAddress, oldReceiptAt, oldGeneration)
		if auditErr != nil {
			return auditErr
		}
		if !currentAudit {
			return ErrAllowlistReplayStateConflict
		}
		if oldReceiptKind != "insert" && oldReceiptAt != oldGeneration {
			var actionsAtReceipt int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target=? AND created_at=?`, oldCampaign, oldReceiptAt).Scan(&actionsAtReceipt); err != nil {
				return err
			}
			if actionsAtReceipt != 0 {
				return ErrAllowlistReplayStateConflict
			}
		}
		return nil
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
	receiptKind := "noop"
	if n == 1 {
		receiptKind = "insert"
	} else {
		// New no-op receipts must carry a canonical, older entry generation.
		// Do not durably record an impossible future or unparseable lineage.
		generation, parseErr := parseTime(persistedGeneration)
		receivedAt, receiptErr := parseTime(now)
		if parseErr != nil || receiptErr != nil || formatTime(generation) != persistedGeneration || !receivedAt.After(generation) {
			return ErrAllowlistReplayStateConflict
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at,state_generation,receipt_kind) VALUES(?,?,?,?,?,?,?,?,?)`, actor, key, hash, entry.CampaignID, address, entry.Note, now, persistedGeneration, receiptKind); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

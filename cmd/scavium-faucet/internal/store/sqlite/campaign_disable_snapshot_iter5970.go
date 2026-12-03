package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// campaignDisableSnapshot5970 binds a newly disabled campaign to its entire
// persisted, normalized row. This is intentionally generated *inside* the
// transaction, after UPDATE and before inserting the durable receipt.
func campaignRowSnapshot5972(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	campaign, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at FROM campaigns WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrCampaignDisableReplayStale4431
	}
	if err != nil {
		return "", err
	}
	if campaign.ID != id {
		return "", ErrCampaignDisableReplayStale4431
	}
	payload, err := json.Marshal(campaign)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}

// A disable receipt must refer to a currently disabled row. The persisted
// enabled flag is also hashed as part of the complete row snapshot.
func campaignDisableSnapshot5970(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	var enabled int
	if err := tx.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id=?`, id).Scan(&enabled); err != nil {
		return "", err
	}
	if enabled != 0 {
		return "", ErrCampaignDisableReplayStale4431
	}
	return campaignRowSnapshot5972(ctx, tx, id)
}

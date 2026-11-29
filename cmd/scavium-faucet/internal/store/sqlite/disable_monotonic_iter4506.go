package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// monotonicCampaignDisable4507 preserves CAS version ordering in unkeyed
// administrative disables, including externally imported future timestamps.
func (s *Store) monotonicCampaignDisable4507(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	var previous string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=? AND enabled=1`, id).Scan(&previous); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	prior, err := parseTime(previous)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if !now.After(prior) {
		now = prior.Add(time.Nanosecond)
	}
	return formatTime(now), nil
}

// monotonicTokenCascadeDisable4506 computes one version newer than the token
// and all enabled dependent campaigns before any writes in the transaction.
func (s *Store) monotonicTokenCascadeDisable4506(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	var previous string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=? AND enabled=1`, id).Scan(&previous); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	prior, err := parseTime(previous)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if !now.After(prior) {
		now = prior.Add(time.Nanosecond)
	}
	rows, err := tx.QueryContext(ctx, `SELECT updated_at FROM campaigns WHERE token_id=? AND enabled=1`, id)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			break
		}
		var version time.Time
		version, err = parseTime(raw)
		if err != nil {
			break
		}
		if !now.After(version) {
			now = version.Add(time.Nanosecond)
		}
	}
	if err == nil {
		err = rows.Err()
	}
	closeErr := rows.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil && !errors.Is(closeErr, sql.ErrNoRows) {
		return "", closeErr
	}
	return formatTime(now), nil
}

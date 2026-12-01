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

// ErrTokenDisableChronologyConflict indicates that an imported token or
// dependent campaign has a noncanonical or impossible creation/version pair.
// A new revocation must not issue an audit or durable receipt for that state.
var ErrTokenDisableChronologyConflict = errors.New("token disable chronology conflict")

// monotonicTokenCascadeDisable4506 computes one version newer than the token
// and all dependent campaigns (including already-disabled rows) before any
// writes in the transaction. A disabled campaign may have a future version
// imported from another node; ignoring it makes a newly issued durable
// disable receipt immediately fail its own replay chronology check.
func (s *Store) monotonicTokenCascadeDisable4506(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	var createdText, previous string
	if err := tx.QueryRowContext(ctx, `SELECT created_at,updated_at FROM faucet_tokens WHERE id=? AND enabled=1`, id).Scan(&createdText, &previous); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	// Iter5105: a durable receipt cannot certify a token or dependent
	// campaign whose persisted creation/version chronology is malformed.
	// Validate before writing, for both keyed and ordinary disable routes.
	validate := func(createdRaw, updatedRaw string) (time.Time, error) {
		created, err := parseTime(createdRaw)
		if err != nil || formatTime(created) != createdRaw {
			return time.Time{}, ErrTokenDisableChronologyConflict
		}
		updated, err := parseTime(updatedRaw)
		if err != nil || formatTime(updated) != updatedRaw || created.After(updated) {
			return time.Time{}, ErrTokenDisableChronologyConflict
		}
		return updated, nil
	}
	prior, err := validate(createdText, previous)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if !now.After(prior) {
		now = prior.Add(time.Nanosecond)
	}
	rows, err := tx.QueryContext(ctx, `SELECT created_at,updated_at FROM campaigns WHERE token_id=?`, id)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var createdRaw, updatedRaw string
		if err = rows.Scan(&createdRaw, &updatedRaw); err != nil {
			break
		}
		var version time.Time
		version, err = validate(createdRaw, updatedRaw)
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

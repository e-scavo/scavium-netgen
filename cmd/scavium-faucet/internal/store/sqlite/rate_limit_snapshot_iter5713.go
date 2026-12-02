package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// RateLimitExceededAt provides a read-only view of the same fixed UTC bucket
// used by Allow. Wallet eligibility must not increment the attempt counter.
func (s *Store) RateLimitExceededAt(ctx context.Context, key string, limit int, window time.Duration, now time.Time) (bool, time.Time, error) {
	if s == nil || s.db == nil || ctx == nil || now.IsZero() {
		return false, time.Time{}, errors.New("rate limit snapshot requires store, context and time")
	}
	if err := ctx.Err(); err != nil {
		return false, time.Time{}, err
	}
	if key == "" || key != strings.TrimSpace(key) || limit <= 0 || window < time.Second || window%time.Second != 0 {
		return false, time.Time{}, errors.New("invalid rate limit snapshot scope")
	}
	seconds := int64(window / time.Second)
	startUnix := (now.UTC().Unix() / seconds) * seconds
	start := time.Unix(startUnix, 0).UTC()
	end := start.Add(window)
	var count int64
	var typ, createdType, updatedType, createdRaw, updatedRaw string
	err := s.db.QueryRowContext(ctx, `SELECT count,typeof(count),created_at,updated_at,typeof(created_at),typeof(updated_at)
 FROM rate_limits WHERE limit_key=? AND window_start=? AND window_seconds=?`, key, formatTime(start), seconds).
		Scan(&count, &typ, &createdRaw, &updatedRaw, &createdType, &updatedType)
	if errors.Is(err, sql.ErrNoRows) {
		return false, time.Time{}, nil
	}
	if err != nil {
		return false, time.Time{}, err
	}
	created, errCreated := parseTime(createdRaw)
	updated, errUpdated := parseTime(updatedRaw)
	// Iter5735: Allow reads its own wall clock after an eligibility service
	// captures its read snapshot. Permit at most one second of this legitimate
	// writer/read scheduling skew, but reject timestamps further in the future
	// rather than trusting corrupt durable counter evidence.
	chronologyBound := now.UTC().Add(time.Second)
	if typ != "integer" || createdType != "text" || updatedType != "text" || count < 0 || errCreated != nil || errUpdated != nil ||
		created.Before(start) || !created.Before(end) || created.After(chronologyBound) ||
		updated.Before(created) || !updated.Before(end) || updated.After(chronologyBound) {
		return false, time.Time{}, fmt.Errorf("invalid persisted rate limit bucket evidence")
	}
	if err := ctx.Err(); err != nil {
		return false, time.Time{}, err
	}
	if count >= int64(limit) {
		return true, end, nil
	}
	return false, time.Time{}, nil
}

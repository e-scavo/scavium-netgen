package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The only retry is an unsuccessful pre-write connection or BEGIN IMMEDIATE
// reservation (exact SQLITE_BUSY code 5). A successful reservation leads to
// exactly one INSERT and one COMMIT attempt. Keep the production busy_timeout
// unchanged. Never replay a possibly committed write.
func (s *Store) insertWalletChallenge6571(ctx context.Context, ch domain.WalletChallenge) error {
	bounded, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	trace := domain.ChallengeIssueTrace6571(ctx)
	started := time.Now()
	var conn *sql.Conn
	var err error
	for attempt := 0; ; attempt++ {
		trace.ReservationTime = time.Since(started)
		if err = bounded.Err(); err != nil {
			return err
		}
		trace.Attempts++
		c, acquireErr := s.db.Conn(bounded)
		err = acquireErr
		if err == nil {
			_, err = c.ExecContext(bounded, "BEGIN IMMEDIATE")
			if err == nil {
				conn = c
				break
			}
			var coded interface{ Code() int }
			if !errors.As(err, &coded) || coded.Code() != 5 {
				// Cancellation or a driver error can make reservation state
				// uncertain. Clean the pinned connection before reuse.
				rollbackImmediateConnection4951(c)
			}
			_ = c.Close()
		}
		trace.ReservationTime = time.Since(started)
		var coded interface{ Code() int }
		if !errors.As(err, &coded) || coded.Code() != 5 {
			return err
		}
		trace.PrewriteBusy++
		if attempt != 0 {
			return err
		}
		select {
		case <-bounded.Done():
			return bounded.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	trace.ReservationTime = time.Since(started)
	defer conn.Close()
	committed := false
	defer func() {
		if !committed {
			rollbackImmediateConnection4951(conn)
		}
	}()
	if err = bounded.Err(); err != nil {
		return err
	}
	if _, err = conn.ExecContext(bounded, `INSERT INTO wallet_challenges (id,address,nonce,message,expires_at,consumed_at,created_at) VALUES (?,?,?,?,?,?,?)`, ch.ID, ch.Address.Hex(), ch.Nonce, ch.Message, formatTime(ch.ExpiresAt), nullableTime(ch.ConsumedAt), formatTime(ch.CreatedAt)); err != nil {
		return err
	}
	if err = bounded.Err(); err != nil {
		return err
	}
	if _, err = conn.ExecContext(bounded, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

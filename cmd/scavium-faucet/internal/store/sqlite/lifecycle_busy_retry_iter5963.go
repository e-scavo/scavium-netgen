package sqlite

import (
	"context"
	"errors"
	"time"
)

// retryBusyLifecycle5963 is only for complete, reentrant SQLite lifecycle
// writes that either fail atomically with SQLITE_BUSY or return a committed
// success. It never retries domain conflicts, corrupt rows or exhausted codes.
// A fresh transaction on every attempt is essential for WAL snapshot safety.
func retryBusyLifecycle5963(ctx context.Context, attemptWrite func() error) error {
	if ctx == nil || attemptWrite == nil {
		return errors.New("lifecycle retry requires context and operation")
	}
	for i := 0; i < 16; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := attemptWrite()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err == nil || !isSQLiteBusyReservation(err) || i == 15 {
			return err
		}
		delay := time.Duration(i+1) * 10 * time.Millisecond
		if delay > 60*time.Millisecond {
			delay = 60 * time.Millisecond
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return errors.New("lifecycle busy retries exhausted")
}

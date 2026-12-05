package chain

import (
	"context"
	"errors"
)

// isWatcherSQLiteBusy6488_19 recognizes only SQLITE_BUSY primary/extended
// codes (5, SQLITE_BUSY_SNAPSHOT=517). In particular, constraint, corrupt,
// authority and context errors remain fatal. Do not retry by error message.
func isWatcherSQLiteBusy6488_19(err error) bool {
	var coded interface{ Code() int }
	return errors.As(err, &coded) && coded.Code()&0xff == 5
}

// deferBusyTerminal6488_19 permits at most two nonfatal polls for transient
// contention, with the third failure stopping the process for operator review.
// A deferred poll does not touch SQLite again: on the NEXT poll the watcher
// rechecks the full pending inventory, receipt, two canonical headers, head
// depth and live authority before any new terminal attempt.
func (w *Watcher) deferBusyTerminal6488_19(ctx context.Context, claimID string, storeErr error) (deferPoll bool, safetyErr error) {
	if !isWatcherSQLiteBusy6488_19(storeErr) {
		return false, nil
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := w.verifySafety612(ctx); err != nil {
		return false, err
	}
	failure := w.terminalBusyCount6488_19.Add(1)
	if failure >= 3 {
		return false, nil // retain original SQLite error; fail-stop on sustained contention
	}
	w.log.Warn("watcher: transient sqlite terminal contention; deferring until fresh canonical poll",
		"claim_id", claimID, "busy_poll", failure, "max_deferred_polls", 2)
	return true, nil
}

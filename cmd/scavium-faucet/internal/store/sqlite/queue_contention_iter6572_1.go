package sqlite

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"

	sqlitedriver "modernc.org/sqlite"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Only a linear chain ending in an actual modernc SQLite error is eligible.
// A joined error can contain a fatal cleanup or authority failure in addition
// to BUSY; errors.As alone would silently hide that second cause.
func queueBusyCode6572_1(err error) int {
	for err != nil {
		if driverErr, ok := err.(*sqlitedriver.Error); ok {
			switch driverErr.Code() {
			case 5, 261, 517, 773:
				return driverErr.Code()
			}
			return 0
		}
		if _, joined := err.(interface{ Unwrap() []error }); joined {
			return 0
		}
		err = errors.Unwrap(err)
	}
	return 0
}

func queueBeginError6572_1(stage string, err error) error {
	return domain.NewQueueContention6572_1(stage, queueBusyCode6572_1(err), err)
}

// The two callers defer this before any inventory reads. Mark BUSY recoverable
// only after a successful rollback and only before a COMMIT attempt. Despite
// the SQLite result code, a commit/cleanup failure is not proof of no mutation.
// This preserves ambiguity for the existing fail-stop recovery path.
func finishQueueTx6572_1(conn *sql.Conn, tx *sql.Tx, stage string, commitAttempted *bool, resultErr *error) {
	if *commitAttempted {
		if *resultErr != nil {
			// modernc Commit may return BUSY with an open underlying
			// transaction. database/sql marks its Tx done anyway. Do
			// not let this pinned driver connection reenter the pool.
			discardQueueConnection6572_1(conn)
		}
		return
	}
	rollbackErr := tx.Rollback()
	if rollbackErr == nil {
		if *resultErr != nil {
			*resultErr = domain.NewQueueContention6572_1(stage, queueBusyCode6572_1(*resultErr), *resultErr)
		}
		return
	}
	// database/sql may already have rolled back on cancellation. Do not mark
	// that result recoverable; preserve the caller's cancellation/error.
	discardQueueConnection6572_1(conn)
	if !errors.Is(rollbackErr, sql.ErrTxDone) {
		*resultErr = errors.Join(*resultErr, fmt.Errorf("%s rollback failed: %w", stage, rollbackErr))
	}
}

func discardQueueConnection6572_1(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

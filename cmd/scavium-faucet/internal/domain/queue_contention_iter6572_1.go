package domain

import "fmt"

// QueueContention6572_1 is an explicit store witness: the queue operation
// never attempted COMMIT and either BEGIN failed or ROLLBACK succeeded.
// It must never be constructed for an ACK, sender, fence cleanup, uncertain
// commit, or an adapter returning a claim together with an error.
type QueueContention6572_1 struct {
	stage string
	code  int
	cause error
}

const (
	QueueRecover6572_1 = "received_recovery"
	QueueReserve6572_1 = "payout_reservation"
)

func NewQueueContention6572_1(stage string, code int, cause error) error {
	if cause == nil || (stage != QueueRecover6572_1 && stage != QueueReserve6572_1) {
		return cause
	}
	switch code {
	case 5, 261, 517, 773: // SQLITE_BUSY, RECOVERY, SNAPSHOT, TIMEOUT
		return &QueueContention6572_1{stage: stage, code: code, cause: cause}
	default:
		return cause
	}
}

func (e *QueueContention6572_1) Error() string {
	return fmt.Sprintf("%s precommit SQLite contention (code %d): %v", e.stage, e.code, e.cause)
}
func (e *QueueContention6572_1) Unwrap() error { return e.cause }
func (e *QueueContention6572_1) Stage() string { return e.stage }
func (e *QueueContention6572_1) Code() int     { return e.code }

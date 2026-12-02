package domain

import (
	"fmt"
	"math"
	"time"
)

// MaxCooldownSeconds is the largest integer number of seconds that can be
// represented safely as time.Duration without wrapping negative.
const MaxCooldownSeconds = int(math.MaxInt64 / int64(time.Second))

// ClaimCooldownError is a transaction-level admission rejection. A concurrent
// claim may have committed after the API's preliminary cooldown read.
type ClaimCooldownError struct{ RetryAfterSeconds int }

func (e *ClaimCooldownError) Error() string {
	if e == nil {
		return "cooldown active"
	}
	return fmt.Sprintf("cooldown active: retry after %d seconds", e.RetryAfterSeconds)
}

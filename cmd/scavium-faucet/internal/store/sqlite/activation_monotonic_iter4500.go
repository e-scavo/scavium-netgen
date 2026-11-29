package sqlite

import "time"

// monotonicActivationVersion4500 ensures a verified grant cannot move the
// optimistic concurrency version backwards when imported data has future dates.
func monotonicActivationVersion4500(now, previous time.Time) time.Time {
	now = now.UTC()
	if !now.After(previous) {
		return previous.UTC().Add(time.Nanosecond)
	}
	return now
}

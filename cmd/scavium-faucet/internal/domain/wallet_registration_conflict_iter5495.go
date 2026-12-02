package domain

import "errors"

// ErrTokenRegistrationPending identifies a durable token registration
// conflict, distinct from transient storage faults. A failed transactional
// registration must leave its wallet challenge unconsumed for correction.
var ErrTokenRegistrationPending = errors.New("token registration already pending")

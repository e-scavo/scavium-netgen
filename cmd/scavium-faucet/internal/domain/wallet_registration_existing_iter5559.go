package domain

import "errors"

// ErrTokenRegistrationExists distinguishes an active token from a pending
// registration or an infrastructure failure. It does not expose token metadata.
var ErrTokenRegistrationExists = errors.New("token registration token already exists")

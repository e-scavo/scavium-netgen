package sqlite

import "scavium-netgen/cmd/scavium-faucet/internal/domain"

// validAdminTokenKey4463 is the common durable key boundary for all direct
// SQLite writers (including callers that bypass HTTP). Iter5287: share the
// exact validator with the admin token-disable adapter instead of maintaining
// two subtly diverging byte-by-byte policies.
func validAdminTokenKey4463(key string) bool {
	return domain.ValidTokenDisableReplayKey5086(key)
}

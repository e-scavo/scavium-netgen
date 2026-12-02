package admin

import (
	"errors"
	"strings"

	sqlite3 "modernc.org/sqlite"
	sqlite3lib "modernc.org/sqlite/lib"
)

// isOwnerCampaignDuplicate5504 distinguishes genuine UNIQUE/PRIMARY KEY
// collisions from SQLITE_CONSTRAINT_TRIGGER. The latter includes failed
// audit INSERT triggers, which are infrastructure faults rather than invalid
// owner requests. Preserve support for non-SQL adapters reporting duplicates.
func isOwnerCampaignDuplicate5504(err error) bool {
	if err == nil {
		return false
	}
	var sqliteErr *sqlite3.Error
	if errors.As(err, &sqliteErr) {
		switch sqliteErr.Code() {
		case sqlite3lib.SQLITE_CONSTRAINT_UNIQUE, sqlite3lib.SQLITE_CONSTRAINT_PRIMARYKEY:
			return true
		default:
			return false
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") || strings.Contains(msg, "duplicate")
}

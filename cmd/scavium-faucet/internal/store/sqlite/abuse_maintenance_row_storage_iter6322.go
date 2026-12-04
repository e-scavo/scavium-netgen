package sqlite

import "fmt"

// validateAbuseEvidenceStorage6322 ensures maintenance does not rewrite the
// IP of an event whose other essential evidence has incompatible SQLite
// storage. This check is intentionally lexical/physical only: legacy event
// timestamps and kinds are not reinterpreted or rewritten.
func validateAbuseEvidenceStorage6322(id int64, kind, score, created string) error {
	if kind != "text" || score != "integer" || created != "text" {
		return fmt.Errorf("legacy abuse IP row %d has incompatible event evidence storage", id)
	}
	return nil
}

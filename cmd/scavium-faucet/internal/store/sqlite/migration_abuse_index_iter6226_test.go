package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A previously applied marker 003 does not certify that the anti-abuse
// indexes still exist. Production Open must fail closed on actual drift,
// rather than restricting that check to the operator-only maintenance CLI.
func TestMigration6226ProductionOpenRejectsAbuseIndexDrift(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"missing_ip_index", `DROP INDEX idx_abuse_signals_remote_ip`},
		{"substituted_ip_index", `DROP INDEX idx_abuse_signals_remote_ip; CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(fingerprint)`},
		{"missing_kind_index", `DROP INDEX idx_abuse_signals_kind`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "schema.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, statement := range strings.Split(tc.mutation, ";") {
				if _, err := s.db.ExecContext(context.Background(), statement); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reloaded, err := Open(path)
			if err == nil {
				reloaded.Close()
				t.Fatal("production Open accepted altered anti-abuse index with applied marker 003")
			}
		})
	}
}

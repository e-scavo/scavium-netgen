package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMaintenance6204PreflightRejectsOtherLegacyLookupIndexDrift(t *testing.T) {
	for _, tc := range []struct{ name, index, replacement string }{
		{"kind_dropped", "idx_abuse_signals_kind", ""},
		{"created_at_dropped", "idx_abuse_signals_created_at", ""},
		{"fingerprint_wrong_key", "idx_abuse_signals_fingerprint", "CREATE INDEX idx_abuse_signals_fingerprint ON abuse_signals(user_agent)"},
		{"address_partial", "idx_abuse_signals_address", "CREATE INDEX idx_abuse_signals_address ON abuse_signals(address) WHERE address <> ''"},
		{"claim_id_unique", "idx_abuse_signals_claim_id", "CREATE UNIQUE INDEX idx_abuse_signals_claim_id ON abuse_signals(claim_id)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "six-indexes.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err := s.db.ExecContext(ctx, `DROP INDEX "`+tc.index+`"`); err != nil {
				t.Fatal(err)
			}
			if tc.replacement != "" {
				if _, err := s.db.ExecContext(ctx, tc.replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("preflight accepted tampered historical abuse index")
			}
		})
	}
}

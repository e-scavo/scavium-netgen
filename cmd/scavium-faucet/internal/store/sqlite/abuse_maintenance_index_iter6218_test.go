package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMaintenance6218RejectsCollationOrDescendingAbuseIndex(t *testing.T) {
	for _, tc := range []struct{ name, definition string }{
		{"nocase_ip", `CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip COLLATE NOCASE)`},
		{"descending_ip", `CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip DESC)`},
		{"rtrim_kind", `CREATE INDEX idx_abuse_signals_kind ON abuse_signals(kind COLLATE RTRIM)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "collate.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			name := "idx_abuse_signals_remote_ip"
			if tc.name == "rtrim_kind" {
				name = "idx_abuse_signals_kind"
			}
			if _, err := s.db.ExecContext(ctx, `DROP INDEX `+name); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.definition); err != nil {
				t.Fatal(err)
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatalf("accepted materially different index: %s", tc.definition)
			}
		})
	}
}

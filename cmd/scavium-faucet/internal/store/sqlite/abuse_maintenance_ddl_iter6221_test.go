package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMaintenance6221AutoincrementLexerIgnoresSpoofedCommentAndAcceptsQuotedID(t *testing.T) {
	for _, tc := range []struct {
		name, idColumn string
		wantErr        bool
	}{
		{"quoted_ID_exact", `"id" INTEGER PRIMARY KEY AUTOINCREMENT`, false},
		{"quoted_ID_with_comments", `"id" INTEGER /* legitimate */ PRIMARY KEY AUTOINCREMENT`, false},
		{"autoincrement_keyword_only_in_comment", `id INTEGER PRIMARY KEY /* AUTOINCREMENT */`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "ddl.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			commands := []string{
				`DROP TABLE abuse_signals`,
				`CREATE TABLE abuse_signals (` + tc.idColumn + `,kind TEXT NOT NULL,address TEXT NOT NULL DEFAULT '',remote_ip TEXT NOT NULL DEFAULT '',fingerprint TEXT NOT NULL DEFAULT '',user_agent TEXT NOT NULL DEFAULT '',claim_id TEXT NOT NULL DEFAULT '',reason TEXT NOT NULL DEFAULT '',score INTEGER NOT NULL DEFAULT 0,created_at TEXT NOT NULL)`,
				`CREATE INDEX idx_abuse_signals_kind ON abuse_signals(kind)`,
				`CREATE INDEX idx_abuse_signals_address ON abuse_signals(address)`,
				`CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip COLLATE BINARY ASC)`,
				`CREATE INDEX idx_abuse_signals_fingerprint ON abuse_signals(fingerprint)`,
				`CREATE INDEX idx_abuse_signals_claim_id ON abuse_signals(claim_id)`,
				`CREATE INDEX idx_abuse_signals_created_at ON abuse_signals(created_at)`,
			}
			for _, stmt := range commands {
				if _, err := s.db.ExecContext(ctx, stmt); err != nil {
					t.Fatalf("%s: %v", stmt, err)
				}
			}
			err = VerifyExistingAbuseIPMaintenanceContext(ctx, path)
			if tc.wantErr && err == nil {
				t.Fatal("accepted comment masquerading as AUTOINCREMENT")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("rejected equivalent table/index DDL: %v", err)
			}
		})
	}
}

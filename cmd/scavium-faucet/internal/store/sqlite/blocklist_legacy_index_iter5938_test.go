package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestBlocklist5938LegacyIPv6LookupUsesPartialIndex(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 320; i++ {
		k := fmt.Sprintf("192.0.%d.%d", i/256, i%256)
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip',?,'seed','2026-01-01T00:00:00Z')`, k); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip','2001:0db8:0:0:0:0:0:0001','legacy','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.QueryContext(ctx, `EXPLAIN QUERY PLAN SELECT key_value FROM admin_blocklist INDEXED BY idx_admin_blocklist_legacy_ipv6_5938 WHERE key_type='ip' AND instr(key_value, ':') > 0`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	used := false
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(detail, "idx_admin_blocklist_legacy_ipv6_5938") {
			used = true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !used {
		t.Fatal("legacy IPv6 compatibility lookup still scans non-IPv6 entries")
	}
	ok, reason, err := s.IsBlocked(ctx, abuse.KeyTypeIP, "2001:db8::1")
	if err != nil || !ok || reason != "legacy" {
		t.Fatalf("legacy match: %v %q %v", ok, reason, err)
	}
}

func TestBlocklist5939LegacyIPv6IndexUpgradePreservesRows(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgraded5939.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip','2001:0db8:0:0:0:0:0:000a','historical','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP INDEX IF EXISTS idx_admin_blocklist_legacy_ipv6_5938`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='071_admin_blocklist_legacy_ipv6_index.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	defer s.Close()
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_admin_blocklist_legacy_ipv6_5938'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("index: %d %v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_blocklist WHERE key_value='2001:0db8:0:0:0:0:0:000a'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy row lost: %d %v", count, err)
	}
	ok, reason, err := s.IsBlocked(ctx, abuse.KeyTypeIP, "2001:db8::a")
	if err != nil || !ok || reason != "historical" {
		t.Fatalf("legacy lookup: %v %q %v", ok, reason, err)
	}
}

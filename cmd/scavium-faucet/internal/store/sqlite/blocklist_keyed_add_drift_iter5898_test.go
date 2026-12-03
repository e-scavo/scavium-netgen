package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestBlocklist5898KeyedAddReplayRejectsLegacyAliasDrift(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	const addr = "2001:db8::98"
	const key = "blocklist5898"
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, addr, "original", "admin", key); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "2001:0DB8:0:0:0:0:0:0098", "original", "admin", key); err != nil {
		t.Fatalf("equivalent canonical replay rejected: %v", err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip','2001:0db8:0:0:0:0:0:0098','injected','2026-12-01T10:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, addr, "original", "admin", key); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("keyed add falsely accepted a competing alias row: %v", err)
	}
	if err := s.AdminBlocklistRemoveWithAudit(ctx, abuse.KeyTypeIP, addr, "admin"); err != nil {
		t.Fatal(err)
	}
	if blocked, _, err := s.IsBlocked(ctx, abuse.KeyTypeIP, addr); err != nil || blocked {
		t.Fatalf("audited removal did not clear both forms: blocked=%v err=%v", blocked, err)
	}
}

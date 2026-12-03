package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"testing"
)

func TestBlocklist5894SQLiteIPAddressAliases(t *testing.T) {
	ctx := context.Background()
	store := openTempStore(t)
	defer store.Close()
	for _, tc := range []struct{ stored, other string }{
		{"2001:0DB8:0:0:0:0:0:0001", "2001:db8::1"},
		{"::ffff:192.0.2.9", "192.0.2.9"},
	} {
		if err := store.AdminBlocklistAdd(ctx, abuse.KeyTypeIP, tc.stored, "denied"); err != nil {
			t.Fatal(err)
		}
		ok, _, err := store.IsBlocked(ctx, abuse.KeyTypeIP, tc.other)
		if err != nil || !ok {
			t.Errorf("blocked IP alias ignored: %q to %q blocked=%v err=%v", tc.stored, tc.other, ok, err)
		}
		if err := store.AdminBlocklistRemove(ctx, abuse.KeyTypeIP, tc.other); err != nil {
			t.Fatal(err)
		}
		ok, _, err = store.IsBlocked(ctx, abuse.KeyTypeIP, tc.stored)
		if err != nil || ok {
			t.Errorf("alias unblock failed: %q blocked=%v err=%v", tc.stored, ok, err)
		}
	}
}

func TestBlocklist5895SQLiteLegacyNoncanonicalIPRows(t *testing.T) {
	ctx := context.Background()
	store := openTempStore(t)
	defer store.Close()
	// Simulate a pre-upgrade database with a legacy textual IP key.
	_, err := store.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip','2001:0db8:0:0:0:0:0:000a','legacy','2026-12-01T10:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	ok, reason, err := store.IsBlocked(ctx, abuse.KeyTypeIP, "2001:db8::a")
	if err != nil || !ok || reason != "legacy" {
		t.Fatalf("legacy IP row bypassed: blocked=%v reason=%q err=%v", ok, reason, err)
	}
	if err := store.AdminBlocklistRemove(ctx, abuse.KeyTypeIP, "2001:db8::a"); err != nil {
		t.Fatal(err)
	}
	ok, _, err = store.IsBlocked(ctx, abuse.KeyTypeIP, "2001:db8::a")
	if err != nil || ok {
		t.Fatalf("legacy IP row survived remove: blocked=%v err=%v", ok, err)
	}
}

package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

// Audit identity is canonicalized before persistence, not merely checked for
// non-emptiness. This prevents ambiguous actor identities in privileged logs.
func TestAuthorityAudit847CanonicalActorBlocklist(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.AdminBlocklistAddWithAudit(ctx, abuse.KeyTypeIP, "1.2.3.4", "reason", "  admin-847 \t"); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistRemoveWithAudit(ctx, abuse.KeyTypeIP, "1.2.3.4", "\nadmin-847  "); err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT actor FROM admin_audit_logs WHERE action IN ('blocklist_add', 'blocklist_remove') ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var actor string
		if err := rows.Scan(&actor); err != nil {
			t.Fatal(err)
		}
		if actor != "admin-847" {
			t.Fatalf("noncanonical audit actor %q", actor)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expected 2 audit rows, got %d", n)
	}
	var remaining int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_blocklist WHERE key_value = ?`, "1.2.3.4").Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("blocklist removal did not commit: %d", remaining)
	}
}

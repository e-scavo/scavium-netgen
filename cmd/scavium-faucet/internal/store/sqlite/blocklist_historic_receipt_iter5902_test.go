package sqlite

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestBlocklist5902LegacyIPKeyedReceiptStillReplays(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	const old = "2001:0db8:0:0:0:0:0:0022"
	const normal = "2001:db8::22"
	const when = "2026-12-01T10:00:00Z"
	const actor = "operator"
	const key = "legacy5902"
	const reason = "original"
	const op = "blocklist_add"
	// These are bytes written by the previous blocklist key fingerprint format.
	preimage := fmt.Sprintf("%d:%s|%d:%s|%d:%s|%d:%s", len(op), op, len(abuse.KeyTypeIP), abuse.KeyTypeIP, len(old), old, len(reason), reason)
	sum := sha256.Sum256([]byte(preimage))
	oldHash := hex.EncodeToString(sum[:])
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES('ip',?,?,?)`, old, reason, when); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist_request_results(actor,request_key,request_hash,operation,key_type,key_value,result_reason,created_at,state_generation) VALUES(?,?,?,?,?,?,?,?,?)`, actor, key, oldHash, op, "ip", old, reason, when, when); err != nil {
		t.Fatal(err)
	}
	// A real pre-normalization keyed commit writes the audit and receipt
	// atomically. The synthetic legacy fixture must preserve that evidence.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at)
		VALUES('blocklist_add',?,?,?,?)`, actor, "blocklist", "ip", when); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, old, reason, actor, key); err != nil {
		t.Fatalf("historic receipt replay rejected: %v", err)
	}
	blocked, gotReason, err := s.IsBlocked(ctx, abuse.KeyTypeIP, normal)
	if err != nil || !blocked || gotReason != reason {
		t.Fatalf("historic IP block not enforced: %v %q %v", blocked, gotReason, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_blocklist SET reason='drift' WHERE key_type='ip' AND key_value=?`, old); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, old, reason, actor, key); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("historic receipt drift accepted: %v", err)
	}
}

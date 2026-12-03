package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func signedFenceSnapshot6106(t *testing.T, s *Store, table string) string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), "SELECT * FROM "+table+" ORDER BY 1")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for rows.Next() {
		raw := make([]sql.RawBytes, len(cols))
		dest := make([]any, len(cols))
		for i := range raw {
			dest[i] = &raw[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		for _, v := range raw {
			fmt.Fprintf(&out, "%q|", v)
		}
		out.WriteByte('\n')
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSigned6106UpgradeChild(t *testing.T) {
	path := os.Getenv("SCAVIUM_SIGNED_6106_DB")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("concurrent upgrade: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSigned6106ConcurrentUpgradeKeepsSignedAndApprovalEvidence(t *testing.T) {
	if os.Getenv("SCAVIUM_SIGNED_6106_DB") != "" {
		return
	}
	path := filepath.Join(t.TempDir(), "before096.db")
	ctx := context.Background()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version,idempotency_key) VALUES('persist6106','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1,'persist-key6106')`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('persist6106','0xpersist6106',x'0102',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES('persist6106','','public','native','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	tables := []string{"requests", "signed_transaction_attempts", "claim_approval_policy_snapshots_3300"}
	original := map[string]string{}
	for _, table := range tables {
		original[table] = signedFenceSnapshot6106(t, s, table)
	}
	migrations := []struct{ marker, trigger string }{
		{"096_signed_journal_versioned_replace_guard.sql", "trg_signed_journal_versioned_no_replace_096"},
		{"097_approval_snapshot_replace_guard.sql", "trg_approval_snapshot_no_replace_097"},
		{"098_versioned_signed_claim_replace_guard.sql", "trg_versioned_signed_claim_no_replace_098"},
		{"099_signed_journal_update_replace_collision_guard.sql", "trg_signed_journal_update_replace_collision_099"},
		{"100_versioned_claim_update_replace_collision_guard.sql", "trg_versioned_claim_update_replace_collision_100"},
		{"101_journaled_claim_identity_immutable.sql", "trg_journaled_claim_identity_immutable_101"},
	}
	for _, item := range migrations {
		if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+item.trigger); err != nil {
			t.Fatal(err)
		}
		if _, err = s.db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE name=?", item.marker); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	const count = 3
	var wg sync.WaitGroup
	failures := make(chan string, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestSigned6106UpgradeChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_SIGNED_6106_DB="+path)
			output, runErr := cmd.CombinedOutput()
			if runErr != nil {
				failures <- runErr.Error() + ": " + string(output)
			} else {
				failures <- ""
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(25 * time.Second):
		t.Fatal("concurrent migration stalled")
	}
	close(failures)
	for msg := range failures {
		if msg != "" {
			t.Error(msg)
		}
	}
	verified, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer verified.Close()
	for _, item := range migrations {
		var n int
		if err = verified.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", item.marker).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s marker count=%d err=%v", item.marker, n, err)
		}
	}
	for _, table := range tables {
		if got := signedFenceSnapshot6106(t, verified, table); got != original[table] {
			t.Fatalf("concurrent upgrade rewrote historical %s", table)
		}
	}
	if _, err = verified.db.ExecContext(ctx, `INSERT OR REPLACE INTO signed_transaction_attempts SELECT * FROM signed_transaction_attempts WHERE claim_id='persist6106'`); err == nil {
		t.Fatal("journal guard missing")
	}
	if _, err = verified.db.ExecContext(ctx, `INSERT OR REPLACE INTO claim_approval_policy_snapshots_3300 SELECT * FROM claim_approval_policy_snapshots_3300 WHERE claim_id='persist6106'`); err == nil {
		t.Fatal("snapshot guard missing")
	}
	if _, err = verified.db.ExecContext(ctx, `INSERT OR REPLACE INTO requests SELECT * FROM requests WHERE id='persist6106'`); err == nil {
		t.Fatal("claim guard missing")
	}
}

//go:build linux

package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
	_ "modernc.org/sqlite"
)

const (
	claim6488_16  = "claim_test_6488_16"
	addr6488_16   = "0xDd8889b868eDb8f11559f408AeCF923fbf78429A"
	signer6488_16 = "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4"
	chain6488_16  = "1987374788"
)

type operatorFixture6488_16 struct {
	db, backup, evidence, stamp, lockPath string
	args                                  []string
}

func setupOperator6488_16(t *testing.T) operatorFixture6488_16 {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db := filepath.Join(dir, "faucet.db")
	s, err := testfixture.Open(t, db)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Claim{ID: claim6488_16, Address: common.HexToAddress(addr6488_16), Status: domain.ClaimStatusSending,
		AmountWei: big.NewInt(1000000000000000000), CreatedAt: time.Date(2026, 12, 5, 1, 24, 47, 0, time.UTC), UpdatedAt: time.Date(2026, 12, 5, 1, 25, 9, 527330801, time.UTC)}
	if _, err = s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	// VACUUM INTO copies a consistent SQLite snapshot, not an unsafe WAL copy.
	backup := filepath.Join(dir, "incident-backup.db")
	handle, err := sql.Open("sqlite", "file:"+db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = handle.ExecContext(ctx, `VACUUM INTO '`+backup+`'`); err != nil {
		t.Fatal(err)
	}
	if err = handle.Close(); err != nil {
		t.Fatal(err)
	}
	evidence := filepath.Join(dir, "operator-review.txt")
	narrative := fmt.Sprintf("case=%s\nrecipient=%s\nsender=%s\nchain=%s\nnetwork_outcome_unknown\nExplorer zero balance; absence is not proof; do not resend.\n", claim6488_16, addr6488_16, signer6488_16, chain6488_16)
	if err = os.WriteFile(evidence, []byte(narrative), 0600); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(dir, ".scavium-faucet-sender-locks")
	if err = os.Mkdir(d, 0700); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(d, "chain-"+chain6488_16+"-"+common.HexToAddress(signer6488_16).Hex()+".lock")
	if err = os.WriteFile(lock, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(db+".sender.lock", nil, 0600); err != nil {
		t.Fatal(err)
	}
	stamp := "2026-12-05T01:25:09.527330801Z"
	args := []string{"--database", db, "--claim-id", claim6488_16, "--chain-id", chain6488_16,
		"--recipient", addr6488_16, "--sender", signer6488_16, "--expected-updated-at", stamp,
		"--backup", backup, "--evidence-file", evidence, "--operator", "ops-test",
		"--apply", "--authorize", "QUARANTINE:" + claim6488_16,
		"--ack-service-stopped", "--ack-network-outcome-unknown", "--ack-no-resend"}
	return operatorFixture6488_16{db, backup, evidence, stamp, lock, args}
}

func TestOperatorQuarantine6488_16DryRunNoMutation(t *testing.T) {
	f := setupOperator6488_16(t)
	var out bytes.Buffer
	if err := run6488_16(context.Background(), f.args[:6], &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"decision":"inspection_only"`) || !strings.Contains(out.String(), `"payout_authorized":false`) {
		t.Fatal(out.String())
	}
	s, err := sqlite.Open(f.db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.GetClaim(context.Background(), claim6488_16)
	if err != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("dry run mutated claim: %+v %v", c, err)
	}
	count, err := s.OperatorQuarantineCount6488_16(context.Background())
	if err != nil || count != 0 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}

func TestOperatorQuarantine6488_16PermanentRecipientContainment(t *testing.T) {
	f := setupOperator6488_16(t)
	ctx := context.Background()
	var out bytes.Buffer
	if err := run6488_16(ctx, f.args, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"decision":"quarantined_unknown_network_outcome"`) || !strings.Contains(out.String(), `"payout_authorized":false`) || !strings.Contains(out.String(), `"requeue_authorized":false`) {
		t.Fatal(out.String())
	}
	s, err := sqlite.Open(f.db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.GetClaim(ctx, claim6488_16)
	if err != nil || c.Status != domain.ClaimStatusPaused || !strings.Contains(c.Reason, "outcome unknown") {
		t.Fatalf("quarantine state=%+v err=%v", c, err)
	}
	count, err := s.OperatorQuarantineCount6488_16(ctx)
	if err != nil || count != 1 {
		t.Fatalf("quarantine count=%d err=%v", count, err)
	}
	db, err := sql.Open("sqlite", "file:"+f.db)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for name, query := range map[string]string{
		"retry":               `UPDATE requests SET status='queued' WHERE id='` + claim6488_16 + `'`,
		"delete":              `DELETE FROM requests WHERE id='` + claim6488_16 + `'`,
		"remove evidence":     `DELETE FROM operator_sending_quarantine_6488_16`,
		"change evidence":     `UPDATE operator_sending_quarantine_6488_16 SET operator_id='other'`,
		"duplicate recipient": `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('duplicate','` + strings.ToLower(addr6488_16) + `','1','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`,
		"signed replay":       `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('` + claim6488_16 + `','0x1234',x'01',3,'` + signer6488_16 + `',1987374788,'2026-01-01T00:00:00Z')`,
		"transaction replay":  `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES('` + claim6488_16 + `','0xabcd','` + signer6488_16 + `','` + addr6488_16 + `','1','pending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`,
		"fake receipt":        `INSERT INTO operator_sending_quarantine_6488_16(claim_id,recipient,sender_address,chain_id,original_updated_at,operator_id,evidence_sha256,backup_sha256,decision,decided_at) VALUES('forge','` + addr6488_16 + `','` + signer6488_16 + `',1,'2026-01-01T00:00:00Z','forger','` + strings.Repeat("a", 64) + `','` + strings.Repeat("b", 64) + `','quarantine_unknown_broadcast_no_journal','2026-01-01T00:00:00Z')`,
	} {
		if _, err := db.ExecContext(ctx, query); err == nil {
			t.Errorf("%s bypassed quarantine", name)
		}
	}
	// An independent unrelated claim is not blocked.
	now := time.Now().UTC()
	other := domain.Claim{ID: "other-6488-16", Address: common.HexToAddress("0x0000000000000000000000000000000000002345"), Status: domain.ClaimStatusQueued, AmountWei: big.NewInt(1), CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateClaim(ctx, other); err != nil {
		t.Fatalf("unrelated claim blocked: %v", err)
	}
	if err := run6488_16(ctx, f.args, &bytes.Buffer{}); err == nil {
		t.Fatal("replay of quarantine operation accepted")
	}
}

func TestOperatorQuarantine6488_16AcknowledgementsAndLock(t *testing.T) {
	f := setupOperator6488_16(t)
	ctx := context.Background()
	for _, trim := range []int{1, 2, 3} {
		args := f.args[:len(f.args)-trim]
		if err := run6488_16(ctx, args, &bytes.Buffer{}); err == nil {
			t.Fatalf("missing %d acknowledgements accepted", trim)
		}
	}
	lock, err := os.OpenFile(f.lockPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if err := run6488_16(ctx, f.args, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "lock held") {
		t.Fatalf("active signer lock accepted: %v", err)
	}
	syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
}

func TestOperatorQuarantine6488_16RejectsMutatedBackup(t *testing.T) {
	f := setupOperator6488_16(t)
	ctx := context.Background()
	if err := os.WriteFile(f.backup, []byte("not sqlite"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run6488_16(ctx, f.args, &bytes.Buffer{}); err == nil {
		t.Fatal("unrelated backup accepted")
	}
}

func TestOperatorQuarantine6488_16AuditFailureRollsBack(t *testing.T) {
	f := setupOperator6488_16(t)
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+f.db)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `CREATE TRIGGER forbid_operator6488_16 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='operator_sending_quarantine_6488_16' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err = run6488_16(ctx, f.args, &bytes.Buffer{}); err == nil {
		t.Fatal("audit failure committed claim quarantine")
	}
	s, err := sqlite.Open(f.db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.GetClaim(ctx, claim6488_16)
	if err != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("partial state change: %+v %v", c, err)
	}
	count, err := s.OperatorQuarantineCount6488_16(ctx)
	if err != nil || count != 0 {
		t.Fatalf("partial audit evidence %d %v", count, err)
	}
}

func TestOperatorQuarantine6488_16GuardDriftStopsOpen(t *testing.T) {
	f := setupOperator6488_16(t)
	db, err := sql.Open("sqlite", "file:"+f.db)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`DROP TRIGGER trg_operator_quarantine_address_insert_6488_16`)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if s, err := sqlite.Open(f.db); err == nil {
		_ = s.Close()
		t.Fatal("missing recipient block guard accepted")
	}
}

func TestOperatorQuarantine6488_16LiveFenceCannotBeBypassed(t *testing.T) {
	f := setupOperator6488_16(t)
	ctx := context.Background()
	s, err := sqlite.Open(f.db)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "operator-contender-6488-16", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := run6488_16(ctx, f.args, &bytes.Buffer{}); err == nil {
		t.Fatal("live reconciliation owner was bypassed")
	}
	c, err := s.GetClaim(ctx, claim6488_16)
	if err != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("fence failure mutated claim: %+v %v", c, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	s.Close()
}

func TestOperatorQuarantine6488_16SignedJournalIsNotQuarantinable(t *testing.T) {
	f := setupOperator6488_16(t)
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+f.db)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at)
 VALUES(?, '0x2222222222222222222222222222222222222222222222222222222222222222',x'01',3,?,1987374788,'2026-12-05T01:25:10Z')`, claim6488_16, signer6488_16)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err := run6488_16(ctx, f.args, &bytes.Buffer{}); err == nil {
		t.Fatal("signed evidence incorrectly treated as unknown-without-journal")
	}
	s, err := sqlite.Open(f.db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := s.GetClaim(ctx, claim6488_16)
	if err != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("signed reservation changed: %+v %v", c, err)
	}
}

func TestOperatorQuarantine6488_16HelpDoesNotTouchDatabase(t *testing.T) {
	var output bytes.Buffer
	if err := run6488_16(context.Background(), []string{"--help"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "--apply") || !strings.Contains(output.String(), "NO payout") {
		t.Fatal("missing safe operator help")
	}
}

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRecoveryInspect6488_16QuarantineNeverReportsClean(t *testing.T) {
	path := createRecoveryDB6411(t)
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const claim = "operator-quarantine-6488-16"
	const addr = "0xDd8889b868eDb8f11559f408AeCF923fbf78429A"
	_, err = db.Exec(`INSERT INTO requests(id,address,amount_wei,status,reason,created_at,updated_at)
 VALUES(?,?,'1000000000000000000','paused','operator quarantine: network outcome unknown (6488.16)','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, claim, addr)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO operator_sending_quarantine_6488_16
 (claim_id,recipient,sender_address,chain_id,original_updated_at,operator_id,evidence_sha256,backup_sha256,decision,decided_at)
 VALUES(?,?,?,?,?,?,?,?,?,?)`, claim, addr, "0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4", 31337, "2026-01-01T00:00:00Z", "human", strings.Repeat("a", 64), strings.Repeat("b", 64), "quarantine_unknown_broadcast_no_journal", "2026-01-02T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	err = run6410(context.Background(), []string{"--database", path, "--chain-id", "31337"}, &output)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("inspection erroneously clean: %v", err)
	}
	var report Report6410
	if err = json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "operator_quarantine_active" || report.OperatorQuarantines != 1 || report.Operator.Code != "operator_quarantine_active_no_repay" || report.Operator.PayoutAuthorized || report.Operator.FenceReleaseAuthorized {
		t.Fatalf("quarantine report %+v", report)
	}
}

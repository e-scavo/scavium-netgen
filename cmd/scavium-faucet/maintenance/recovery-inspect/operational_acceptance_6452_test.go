package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// 6452: a stranded sending claim without a signed journal is not a clean
// restart, even though no durable broadcast marker is present.
func TestRecovery6452StrandedSendingReadOnlyAndManual(t *testing.T) {
	path := createRecoveryDB6411(t)
	conn, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?mode=rw")
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('sending-6452','0x1111111111111111111111111111111111111111','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	err = run6410(context.Background(), []string{"--database", path, "--chain-id", "31337"}, &output)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("manual review required: %v", err)
	}
	var report Report6410
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "stranded_sending_without_journal" || report.SendingReservations != 1 ||
		report.SendingClassification != "unknown_broadcast_no_journal" || report.SendingClaimID != "sending-6452" || report.SendingUpdatedAtUTC != "2026-01-01T00:00:00Z" || report.MarkerPresent || report.UnresolvedSigned != 0 ||
		report.Operator.Code != "sending_reservation_requires_manual_recovery" || report.Operator.PayoutAuthorized || report.Operator.FenceReleaseAuthorized {
		t.Fatalf("invalid stranded reservation report: %+v", report)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("inspector modified SQLite")
	}
}

// 6453: a report can be retained as a private operator artifact, while neither
// overwriting prior evidence nor changing the mandatory manual-review result.
func TestRecovery6453ReportFileExclusiveAndIdentical(t *testing.T) {
	path := createRecoveryDB6411(t)
	reportFile := filepath.Join(t.TempDir(), "operator.json")
	args := []string{"--database", path, "--chain-id", "31337", "--report-file", reportFile}
	var output bytes.Buffer
	if err := run6410(context.Background(), args, &output); err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(reportFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(onDisk, output.Bytes()) {
		t.Fatal("persisted evidence differs from CLI output")
	}
	stat, err := os.Stat(reportFile)
	if err != nil {
		t.Fatal(err)
	}
	if stat.Mode().Perm() != 0600 {
		t.Fatalf("operator report permissions: %o", stat.Mode().Perm())
	}
	output.Reset()
	err = run6410(context.Background(), args, &output)
	if !errors.Is(err, os.ErrExist) || output.Len() != 0 {
		t.Fatalf("existing evidence overwritten or output printed: %v %q", err, output.String())
	}
	retained, err := os.ReadFile(reportFile)
	if err != nil || !bytes.Equal(retained, onDisk) {
		t.Fatal("existing report changed")
	}
	// The manual review status must also be written, without turning PASS.
	conn, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?mode=rw")
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('manual-6453','0x1111111111111111111111111111111111111111','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	another := filepath.Join(t.TempDir(), "manual.json")
	output.Reset()
	err = run6410(context.Background(), append(args[:len(args)-1:len(args)-1], another), &output)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatalf("manual review status lost: %v", err)
	}
	persisted, err := os.ReadFile(another)
	if err != nil || !bytes.Equal(persisted, output.Bytes()) || !strings.Contains(string(persisted), "sending_reservation_requires_manual_recovery") {
		t.Fatalf("manual evidence inconsistent: %v", err)
	}
}

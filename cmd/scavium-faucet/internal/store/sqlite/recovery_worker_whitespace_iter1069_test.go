package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestWorkerPreflight1069RejectsHiddenSendingStateAcrossHandles(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('sending1069','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id='sending1069'`, "sending\n"); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	cb := other.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "whitespace-1069", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil || !strings.Contains(err.Error(), "ambiguous sending reservation") {
		t.Fatalf("worker accepted hidden reservation: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatalf("worker broadcasted %d transaction(s)", rpc.sends)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='sending1069'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending\n" {
		t.Fatalf("worker modified corrupt state: %q", status)
	}
}

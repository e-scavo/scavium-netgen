package app

import (
	"context"
	"database/sql"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// A reconciliation callback can return nil while another writer reserves a
// sending claim. The worker must not use that callback's success as permission
// to reserve a second nonce or silently clear the durable evidence.
func TestWorker3414SendingReservationCreatedDuringCallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	calls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, &recoveredRPC3411{}, func(context.Context) error {
		calls++
		_, e := db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('reservation-3414','0x0000000000000000000000000000000000000001','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
		return e
	})
	if err := gate(context.Background()); err == nil {
		t.Fatal("sending reservation authorized new work")
	}
	if calls != 1 {
		t.Fatalf("callbacks=%d", calls)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM requests WHERE id='reservation-3414' AND status='sending'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("reservation lost n=%d err=%v", n, err)
	}
}

// An unrelated durable sending reservation must block the next poll before
// its callback executes, and remain available for operator reconciliation.
func TestWorker3415SendingReservationBetweenCycles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	calls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, &recoveredRPC3411{}, func(context.Context) error { calls++; return nil })
	if err := gate(context.Background()); err != nil {
		t.Fatalf("clean cycle: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('reservation-3415','0x0000000000000000000000000000000000000001','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := gate(context.Background()); err == nil {
		t.Fatal("existing sending reservation authorized callback")
	}
	if calls != 1 {
		t.Fatalf("callbacks=%d", calls)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM requests WHERE id='reservation-3415' AND status='sending'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("reservation lost n=%d err=%v", n, err)
	}
}

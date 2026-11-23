package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1964: exercise the recovery inventory from a distinct SQLite connection
// after a committed corruption and after repair, as a minimal multi-handle
// integration check. This is not a substitute for process-kill E2E testing.
func TestStuckSending1964CrossHandleCommittedTimestampCorruption(t *testing.T) {
	writer := openTempStore(t)
	defer writer.Close()
	ctx := context.Background()
	address := common.HexToAddress("0x1234").Hex()
	if _, err := writer.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('recovery1964',?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, address); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := writer.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	tx, err := writer.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET updated_at='2026-01-01T21:00:00-03:00' WHERE id='recovery1964'`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	claims, err := reader.ListStuckSending(ctx, time.Hour, 1)
	if err == nil || !strings.Contains(err.Error(), "noncanonical unsigned sending reservation timestamps") || claims != nil {
		t.Fatalf("cross-handle corruption accepted: claims=%v err=%v", claims, err)
	}
	if _, err := writer.db.ExecContext(ctx, `UPDATE requests SET updated_at='2026-01-02T00:00:00Z' WHERE id='recovery1964'`); err != nil {
		t.Fatal(err)
	}
	claims, err = reader.ListStuckSending(ctx, time.Hour, 1)
	if err != nil || len(claims) != 1 || claims[0].ID != "recovery1964" {
		t.Fatalf("cross-handle repaired inventory: claims=%v err=%v", claims, err)
	}
}

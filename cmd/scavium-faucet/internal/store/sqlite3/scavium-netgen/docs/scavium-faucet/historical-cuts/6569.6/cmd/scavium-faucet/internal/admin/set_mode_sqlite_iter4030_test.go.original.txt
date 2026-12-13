package admin

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestAdmin4030SetModeSQLiteConcurrentAudit(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(db)
	const n = 24
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mode := "paused"
			if i%2 == 0 {
				mode = "active"
			}
			errs <- svc.SetMode(context.Background(), mode, "operator")
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent mode: %v", err)
		}
	}
	audits, err := db.ListAdminAudit(context.Background(), n+10)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "set_mode" {
			count++
		}
	}
	if count != n {
		t.Fatalf("durable audits=%d want %d", count, n)
	}
	if len(svc.fallback.auditLog.Recent(n+10)) != n {
		t.Fatal("memory audit count differs")
	}
}

package admin

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"testing"
	"time"
)

func TestAdmin4049DurableModeCASRejectsStaleVersion(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "mode-cas.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v, err := db.LatestAuditedFaucetModeVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "paused", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	ok, err := db.AppendFaucetModeIfVersion(ctx, v, entry)
	if err != nil || !ok {
		t.Fatalf("initial CAS: %v %v", ok, err)
	}
	entry.Detail = "maintenance"
	ok, err = db.AppendFaucetModeIfVersion(ctx, v, entry)
	if err != nil || ok {
		t.Fatalf("stale CAS: %v %v", ok, err)
	}
	mode, found, err := db.LatestAuditedFaucetMode(ctx)
	if err != nil || !found || mode != "paused" {
		t.Fatalf("mode after stale CAS: %q %v %v", mode, found, err)
	}
	next, err := db.LatestAuditedFaucetModeVersion(ctx)
	if err != nil || next <= v {
		t.Fatalf("version: %d -> %d %v", v, next, err)
	}
	ok, err = db.AppendFaucetModeIfVersion(ctx, next, entry)
	if err != nil || !ok {
		t.Fatalf("fresh CAS: %v %v", ok, err)
	}
	mode, found, err = db.LatestAuditedFaucetMode(ctx)
	if err != nil || !found || mode != "maintenance" {
		t.Fatalf("mode after fresh CAS: %q %v %v", mode, found, err)
	}
}

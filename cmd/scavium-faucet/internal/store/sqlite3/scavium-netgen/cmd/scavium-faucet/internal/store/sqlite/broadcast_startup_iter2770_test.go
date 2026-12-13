package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestBroadcast2770StartupDetectsOrphanWithoutClearing(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "barrier.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	has, err := first.HasDurableBroadcastBarrier2770(ctx)
	if err != nil || has {
		t.Fatalf("empty barrier: %v %v", has, err)
	}
	hash, raw, sender := signedFixture93(t, 2770)
	if _, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (? ,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "startup-2770", sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = first.PrepareSignedTransaction(ctx, "startup-2770", hash, raw, 2770, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = first.BeginSignedBroadcast(ctx, "startup-2770", hash); err != nil {
		t.Fatal(err)
	}
	first.broadcastLockMu.Lock()
	unlockBroadcastFile(first.broadcastLock)
	first.broadcastLock = nil
	first.broadcastLockMu.Unlock()
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	for i := 0; i < 3; i++ {
		has, err = restarted.HasDurableBroadcastBarrier2770(ctx)
		if err != nil || !has {
			t.Fatalf("pass %d lost barrier: %v %v", i, has, err)
		}
	}
	ev, err := restarted.InspectBroadcastRecovery(ctx)
	if err != nil || !ev.JournalVerified || ev.Hash != hash {
		t.Fatalf("durable evidence: %+v %v", ev, err)
	}
	if err = restarted.BeginSignedBroadcast(ctx, "startup-2770", hash); err == nil {
		t.Fatal("startup inspection permitted rebroadcast")
	}
}

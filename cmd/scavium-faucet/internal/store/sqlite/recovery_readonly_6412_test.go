package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRecoveryReadOnly6412PreservesPendingSignedEvidence(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "signed-db")
	writer, err := openFreshDurableTestStore6569_6(t, file)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 18)
	id := "recovery-6412"
	if _, err = writer.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = writer.PrepareSignedTransaction(ctx, id, hash, raw, 18, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = writer.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	observer, err := OpenBroadcastRecoveryReadOnly6410(ctx, file)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close()
	ev, err := observer.InspectBroadcastRecovery(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ev.ClaimID != id || ev.Hash != hash || !ev.JournalPending || !ev.ClaimSending || !ev.JournalVerified || ev.JournalChainID != 31337 {
		t.Fatalf("missing durable signed evidence: %+v", ev)
	}
	present, err := observer.HasDurableBroadcastBarrier2770(ctx)
	if err != nil || !present {
		t.Fatalf("inspection removed marker: %v, %v", present, err)
	}
}

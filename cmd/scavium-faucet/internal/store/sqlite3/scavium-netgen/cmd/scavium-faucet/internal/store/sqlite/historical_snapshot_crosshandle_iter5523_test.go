package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// PX1.3: corruption of one historical payout must not contaminate another
// request's evidence, nor be silently repaired from the current configuration.
// A different SQLite handle must observe the same fail-closed classification.
func TestHistorical5523SnapshotIntegrityAcrossHandlesAndRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "historic-crosshandle.db")
	writer, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	for _, row := range []struct{ id, tokenType string }{
		{"legacy-known-5523", "native"},
		{"legacy-unknown-5523", ""},
	} {
		if _, err := writer.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, '0x1234567890123456789012345678901234567890','123',?,'queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, row.id, row.tokenType); err != nil {
			t.Fatal(err)
		}
	}
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	const known, unknown = "legacy-known-5523", "legacy-unknown-5523"
	check := func(id string, wantBad bool) {
		t.Helper()
		ev, err := reader.InspectHistoricalPolicyEvidence3297(ctx, id)
		if wantBad {
			if err == nil {
				t.Fatalf("corrupt historical %s accepted: %+v", id, ev)
			}
			return
		}
		if err != nil || ev.PolicyProvenanceAvailable || ev.AmountWei != "123" {
			t.Fatalf("historical %s: %+v %v", id, ev, err)
		}
		if id == unknown && ev.TokenType != "" {
			t.Fatalf("inferred missing legacy token type: %+v", ev)
		}
	}
	check(known, false)
	check(unknown, false)
	for _, tc := range []struct{ column, value string }{
		{"amount_wei", "invalid"},
		{"address", "not-an-address"},
		{"token_type", "unrecognized"},
	} {
		if _, err := writer.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id=?`, tc.value, known); err != nil {
			t.Fatal(err)
		}
		check(known, true)
		check(unknown, false)
		original := map[string]string{"amount_wei": "123", "address": "0x1234567890123456789012345678901234567890", "token_type": "native"}[tc.column]
		if _, err := writer.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id=?`, original, known); err != nil {
			t.Fatal(err)
		}
		check(known, false)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	check(known, false)
	check(unknown, false)
}

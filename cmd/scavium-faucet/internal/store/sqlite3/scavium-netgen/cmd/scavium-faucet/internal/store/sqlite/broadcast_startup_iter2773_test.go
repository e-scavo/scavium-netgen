package sqlite

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"path/filepath"
	"strings"
	"testing"
)

func TestBroadcast2773StartupRejectsCorruptMarkerBeforeRPC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "barrier.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cases := []struct{ name, claim, hash string }{
		{"empty claim", "", "0x" + strings.Repeat("1", 64)},
		{"space claim", " bad ", "0x" + strings.Repeat("1", 64)},
		{"invalid hash", "claim", "0x123"},
		{"zero hash", "claim", "0x" + strings.Repeat("0", 64)},
		{"uppercase hash", "claim", "0x" + strings.Repeat("A", 64)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := db.Exec(`DELETE FROM broadcast_inflight`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,?,?)`, tc.claim, tc.hash); err != nil {
				t.Fatal(err)
			}
			found, err := s.HasDurableBroadcastBarrier2770(context.Background())
			if err == nil || found {
				t.Fatalf("corrupt marker accepted: %v %v", found, err)
			}
		})
	}
	if _, err := db.Exec(`DELETE FROM broadcast_inflight`); err != nil {
		t.Fatal(err)
	}
	found, err := s.HasDurableBroadcastBarrier2770(context.Background())
	if err != nil || found {
		t.Fatalf("empty marker: %v %v", found, err)
	}
	if _, err := db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'claim',?)`, "0x"+strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	found, err = s.HasDurableBroadcastBarrier2770(context.Background())
	if err != nil || !found {
		t.Fatalf("valid marker: %v %v", found, err)
	}
}

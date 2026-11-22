package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1701: a terminal transition has exactly one chronology reference
// instant. The immutable-evidence check must not sample a later wall clock,
// since doing so could admit an initially future creation timestamp.
func TestTerminal1701ImmutableEvidenceUsesCapturedInstant(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const id = "terminal-1701-clock"
	makeSentClaim624(t, s, id)
	reference := time.Now().UTC().Add(-10 * time.Minute)
	futureAtReference := reference.Add(5 * time.Minute)
	if _, err := s.db.Exec(`UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, formatTime(futureAtReference), formatTime(futureAtReference), id); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	err = validateTerminalEvidence637(context.Background(), tx, id, reference)
	if err == nil || !strings.Contains(err.Error(), "invalid terminal claim evidence") {
		t.Fatalf("future-at-reference evidence accepted: %v", err)
	}
}

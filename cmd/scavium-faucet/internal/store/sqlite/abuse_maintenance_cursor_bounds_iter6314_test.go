package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A supplied high-water cannot precede the resume cursor. Direct APIs must
// not report such a contradictory range as a completed maintenance job.
func TestMaintenance6314DirectPagingRejectsInvertedHighWater(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "cursor.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if p, e := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 9, 10, 3); e == nil {
		t.Errorf("preview certified inverted range %+v", p)
	}
	if p, e := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 9, 10, 3); e == nil {
		t.Errorf("backfill certified inverted range %+v", p)
	}
	if p, e := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 3, 10, 3); e != nil || !p.Complete {
		t.Fatalf("empty valid closed range %+v %v", p, e)
	}
}

package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func expectMaintenanceInputError6254(t *testing.T, fn func() error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("maintenance API panicked instead of returning input error: %v", r)
		}
	}()
	if err := fn(); err == nil {
		t.Error("maintenance API silently accepted invalid store/context")
	}
}

func TestMaintenance6254InvalidContextsAndStoresFailClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "safe.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var nilStore *Store
	for _, tc := range []struct {
		name string
		fn   func() error
	}{
		{"write_nil_context", func() error { _, e := s.NormalizeLegacyAbuseSignalIPsThrough(nil, 0, 10, 100); return e }},
		{"write_nil_store", func() error { _, e := nilStore.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 10, 100); return e }},
		{"preview_nil_context", func() error { _, e := s.PreviewLegacyAbuseSignalIPsThrough(nil, 0, 10, 100); return e }},
		{"preview_nil_store", func() error { _, e := nilStore.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 10, 100); return e }},
		{"highwater_nil_context", func() error { _, e := s.LegacyAbuseSignalIPHighWater6207(nil); return e }},
		{"highwater_nil_store", func() error { _, e := nilStore.LegacyAbuseSignalIPHighWater6207(ctx); return e }},
		{"preflight_nil_context", func() error { return VerifyExistingAbuseIPMaintenanceContext(nil, "/nonexistent") }},
	} {
		t.Run(tc.name, func(t *testing.T) { expectMaintenanceInputError6254(t, tc.fn) })
	}
}

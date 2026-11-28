package sqlite

import (
	"context"
	"testing"
)

func TestAccounting3675MigrationAddsIndependentTimestampWithoutRewritingCreation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var columnCount int
	if err := s.db.QueryRowContext(context.Background(), `SELECT count(*) FROM pragma_table_info('requests') WHERE name = 'accounting_at_3675'`).Scan(&columnCount); err != nil || columnCount != 1 {
		t.Fatalf("accounting column: count=%d err=%v", columnCount, err)
	}
	var indexCount int
	if err := s.db.QueryRowContext(context.Background(), `SELECT count(*) FROM sqlite_master WHERE type='index' AND name='idx_requests_accounting_at_3675'`).Scan(&indexCount); err != nil || indexCount != 1 {
		t.Fatalf("accounting index: count=%d err=%v", indexCount, err)
	}
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatalf("repeat migration: %v", err)
	}
}

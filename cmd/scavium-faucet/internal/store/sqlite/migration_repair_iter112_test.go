package sqlite

import (
	"context"
	"testing"
)

func TestMigrationParserPreservesStatementAfterLeadingComments112(t *testing.T) {
	statements := splitMigrationStatements("-- explanation\n-- another comment\nCREATE UNIQUE INDEX idx_sample ON requests(id);\n")
	if len(statements) != 1 || statements[0] != "CREATE UNIQUE INDEX idx_sample ON requests(id)" {
		t.Fatalf("migration statement discarded or malformed: %#v", statements)
	}
}

func TestMigrationRepairCreatesUnresolvedIndex112(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if !indexExists(t, s.db, "idx_signed_attempts_single_unresolved") {
		t.Fatal("missing unique unresolved signed attempt index")
	}
	if !migrationRecorded(t, s.db, "013_repair_single_unresolved_signed_attempt.sql") {
		t.Fatal("repair migration not recorded")
	}
	// Simulate a database that previously recorded 012 without creating the
	// index. The repair migration must recreate the invariant on Migrate.
	if _, err := s.db.ExecContext(context.Background(), `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(context.Background(), `DELETE FROM schema_migrations WHERE name = '013_repair_single_unresolved_signed_attempt.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !indexExists(t, s.db, "idx_signed_attempts_single_unresolved") {
		t.Fatal("repair migration did not recreate unique index")
	}
}

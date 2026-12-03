package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A semicolon inside a SQL string is not a DDL boundary. Partial parsing can
// record an applied migration while leaving its schema/data uninstalled.
func TestMigration6113QuotedSemicolonsSurvive(t *testing.T) {
	sqlText := `CREATE TABLE parser_6113 (id INTEGER PRIMARY KEY, message TEXT NOT NULL);
INSERT INTO parser_6113(id,message) VALUES (1,'alpha;beta');
INSERT INTO parser_6113(id,message) VALUES (2,'literal ''quoted''; tail');`
	parts := splitMigrationStatements(sqlText)
	if len(parts) != 3 || !strings.Contains(parts[1], "'alpha;beta'") || !strings.Contains(parts[2], "''quoted''; tail") {
		t.Fatalf("quoted semicolons split into incorrect SQL statements: %#v", parts)
	}
	s, err := Open(filepath.Join(t.TempDir(), "quoted.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.applyMigration(context.Background(), "fixture_6113_quoted.sql", sqlText); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := s.db.QueryRow(`SELECT message FROM parser_6113 WHERE id=2`).Scan(&got); err != nil || got != "literal 'quoted'; tail" {
		t.Fatalf("quoted data not installed: %q, err=%v", got, err)
	}
}

// Comments are SQL tokens, not text patterns; a line beginning with -- may be
// literal data inside a multi-line string and must not disappear.
func TestMigration6114MultilineLiteralAndInlineComment(t *testing.T) {
	sqlText := "CREATE TABLE parser_6114 (id INTEGER PRIMARY KEY, message TEXT);\n" +
		"INSERT INTO parser_6114 VALUES (1, 'first line\n-- NOT a comment; preserve this line\nlast line'); -- real comment ; ignore\n" +
		"INSERT INTO parser_6114 VALUES (2, 'second');"
	parts := splitMigrationStatements(sqlText)
	if len(parts) != 3 || !strings.Contains(parts[1], "-- NOT a comment; preserve this line") || !strings.Contains(parts[2], "'second'") {
		t.Fatalf("unexpected tokenization: %#v", parts)
	}
	s, err := Open(filepath.Join(t.TempDir(), "multiline.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.applyMigration(context.Background(), "fixture_6114_multiline.sql", sqlText); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := s.db.QueryRow(`SELECT message FROM parser_6114 WHERE id=1`).Scan(&got); err != nil || got != "first line\n-- NOT a comment; preserve this line\nlast line" {
		t.Fatalf("multiline literal damaged: %q, err=%v", got, err)
	}
}

func TestMigration6115DirectiveOnlyInStandaloneHeaderComment(t *testing.T) {
	nonDirective := `CREATE TABLE parser_6115(id INTEGER PRIMARY KEY, v TEXT);
INSERT INTO parser_6115 VALUES(1, '-- migration:single-statement');`
	if migrationSingleStatement6115(nonDirective) {
		t.Fatal("SQL data spoofed single statement migration directive")
	}
	if !migrationSingleStatement6115("-- migration:single-statement\nCREATE TRIGGER sample AFTER INSERT ON t BEGIN SELECT 1; END;") {
		t.Fatal("standalone migration directive was missed")
	}
	if migrationSingleStatement6115("-- explanatory comment\nINSERT INTO t VALUES('-- migration:single-statement');") {
		t.Fatal("embedded quoted marker changed migration execution")
	}
}

func TestMigration6125QuotedIdentifiersAndBlockComments(t *testing.T) {
	sqlText := `CREATE TABLE "name;with;delimiters" ("key;id" INTEGER); /* between; statements */
 INSERT INTO "name;with;delimiters"("key;id") VALUES(3); -- after; comment
 SELECT "key;id" FROM "name;with;delimiters";`
	parts, err := splitMigrationStatementsChecked6117(sqlText)
	if err != nil || len(parts) != 3 {
		t.Fatalf("quoted identifiers were split: %#v %v", parts, err)
	}
	if migrationSingleStatement6115("SELECT '-- migration:single-statement\n-- still data';") {
		t.Fatal("multiline quoted SQL spoofed a trigger directive")
	}
	s, err := Open(filepath.Join(t.TempDir(), "identifiers.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.applyMigration(context.Background(), "fixture_6125_quoted_identifiers.sql", sqlText); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.db.QueryRow(`SELECT "key;id" FROM "name;with;delimiters"`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("quoted identifier execution failed n=%d err=%v", n, err)
	}
}

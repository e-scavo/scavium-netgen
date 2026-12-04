package sqlite

import "testing"

// The legacy guard extractor must not see a trigger name in quoted SQL or
// terminate the body at END belonging to a CASE expression.
func TestMigration6155ExtractTriggerDDLWithCASEAndQuotedFakeTrigger(t *testing.T) {
	source := `CREATE TABLE fixture (id TEXT DEFAULT 'CREATE TRIGGER fake BEFORE INSERT ON fixture BEGIN SELECT 1; END;');
      -- CREATE TRIGGER comment_only BEFORE INSERT ON fixture BEGIN SELECT 1; END;
      CREATE TRIGGER IF NOT EXISTS genuine_guard BEFORE UPDATE ON fixture
      BEGIN UPDATE fixture SET id=CASE WHEN NEW.id='END;' THEN 'a' ELSE 'b' END;
      SELECT RAISE(ABORT,'protected'); END;`
	got, err := embeddedTriggers6154(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("fake/comment triggers were parsed: %#v", got)
	}
	actual, ok := got["GENUINE_GUARD"]
	if !ok {
		t.Fatalf("real guard absent: %#v", got)
	}
	if len(actual) < 10 || actual[len(actual)-1] != "END" {
		t.Fatalf("trigger truncated at CASE END: %#v", actual)
	}
	for _, malformed := range []string{
		`CREATE TRIGGER IF NOT EXISTS no_body BEFORE UPDATE ON fixture BEGIN UPDATE fixture SET id='x';`,
		`CREATE TRIGGER IF NOT EXISTS bad_quoted BEFORE INSERT ON fixture BEGIN SELECT 'broken; END;`,
	} {
		if _, err := embeddedTriggers6154(malformed); err == nil {
			t.Errorf("malformed trigger accepted: %s", malformed)
		}
	}
}

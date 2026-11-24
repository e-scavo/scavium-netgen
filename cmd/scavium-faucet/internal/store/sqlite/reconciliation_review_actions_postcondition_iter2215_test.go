package sqlite

import (
	"context"
	"testing"
)

func TestReviewAction2213RejectsAbsentInputs(t *testing.T) {
	var missing *Store
	if err := missing.RecordManualReviewAction(context.Background(), 1, "acknowledged", "operator", "", ReconciliationFence{}); err == nil {
		t.Fatal("nil store accepted")
	}
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	if err := s.RecordManualReviewAction(nil, rid, "acknowledged", "operator", "", f); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err == nil {
		t.Fatal("cancelled context accepted")
	}
}

func TestReviewAction2214RejectsMissingOrAlteredAudit(t *testing.T) {
	cases := map[string]string{
		"before-ignore":    `CREATE TRIGGER action2214 BEFORE INSERT ON reconciliation_review_actions BEGIN SELECT RAISE(IGNORE); END`,
		"after-delete":     `CREATE TRIGGER action2214 AFTER INSERT ON reconciliation_review_actions BEGIN DELETE FROM reconciliation_review_actions WHERE id=NEW.id; END`,
		"after-action":     `CREATE TRIGGER action2214 AFTER INSERT ON reconciliation_review_actions BEGIN UPDATE reconciliation_review_actions SET action='escalated' WHERE id=NEW.id; END`,
		"after-actor":      `CREATE TRIGGER action2214 AFTER INSERT ON reconciliation_review_actions BEGIN UPDATE reconciliation_review_actions SET actor='intruder' WHERE id=NEW.id; END`,
		"after-note":       `CREATE TRIGGER action2214 AFTER INSERT ON reconciliation_review_actions BEGIN UPDATE reconciliation_review_actions SET note='altered' WHERE id=NEW.id; END`,
		"after-generation": `CREATE TRIGGER action2214 AFTER INSERT ON reconciliation_review_actions BEGIN UPDATE reconciliation_review_actions SET fence_generation=999999 WHERE id=NEW.id; END`,
		"after-time":       `CREATE TRIGGER action2214 AFTER INSERT ON reconciliation_review_actions BEGIN UPDATE reconciliation_review_actions SET recorded_at='2020-01-01T00:00:00Z' WHERE id=NEW.id; END`,
	}
	for name, ddl := range cases {
		t.Run(name, func(t *testing.T) {
			s, id, rid, f := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, ddl); err != nil {
				t.Fatal(err)
			}
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "investigate", f); err == nil {
				t.Fatal("silently altered action accepted")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("partial audit %d: %v", n, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout mutated %q: %v", status, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER action2214`); err != nil {
				t.Fatal(err)
			}
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "investigate", f); err != nil {
				t.Fatalf("retry: %v", err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("retry count %d: %v", n, err)
			}
		})
	}
}

func TestReviewAction2215RejectsMissingReadInputs(t *testing.T) {
	var missing *Store
	if _, err := missing.ListManualReviews(context.Background(), 0, 1); err == nil {
		t.Fatal("nil inventory store")
	}
	if _, err := missing.ListManualReviewActions(context.Background(), 1, 0, 1); err == nil {
		t.Fatal("nil action store")
	}
	s, _, rid, _ := setupManualReviewAction291(t)
	defer s.Close()
	if _, err := s.ListManualReviews(nil, 0, 1); err == nil {
		t.Fatal("nil inventory context")
	}
	if _, err := s.ListManualReviewActions(nil, rid, 0, 1); err == nil {
		t.Fatal("nil action context")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.ListManualReviews(ctx, 0, 1); err == nil {
		t.Fatal("cancelled inventory context")
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 1); err == nil {
		t.Fatal("cancelled action context")
	}
}

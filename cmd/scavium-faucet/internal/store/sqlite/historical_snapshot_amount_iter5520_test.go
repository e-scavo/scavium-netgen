package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// PX1.3: an old request without an approval-policy snapshot still carries
// an economic amount. Corrupt historical bytes must not be presented as an
// authentic amount merely because policy provenance is unavailable.
func TestHistorical5520LegacyAmountEvidenceFailsClosed(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-evidence.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "historical-5520"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, '0x1234567890123456789012345678901234567890','123','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id); err != nil {
		t.Fatal(err)
	}
	if out, err := s.InspectHistoricalPolicyEvidence3297(ctx, id); err != nil || out.AmountWei != "123" || out.PolicyProvenanceAvailable {
		t.Fatalf("valid legacy evidence %+v: %v", out, err)
	}
	for _, amount := range []string{"-1", "0", "001", "12.5", "not-wei", ""} {
		t.Run(amount, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=? WHERE id=?`, amount, id); err != nil {
				t.Fatalf("fixture mutation: %v", err)
			}
			if out, err := s.InspectHistoricalPolicyEvidence3297(ctx, id); err == nil {
				t.Fatalf("corrupt historical amount %q accepted: %+v", amount, out)
			}
		})
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='123' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if out, err := s.InspectHistoricalPolicyEvidence3297(ctx, id); err != nil || out.AmountWei != "123" || out.PolicyProvenanceAvailable {
		t.Fatalf("reopened legacy evidence %+v: %v", out, err)
	}
}

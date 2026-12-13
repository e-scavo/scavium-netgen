package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestHistorical3297EvidenceNeverUsesMutatedCampaign(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "evidence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_type,token_address,campaign_id,status,created_at,updated_at,signed_payout_reservation_version) VALUES('h3297','0x1234567890123456789012345678901234567890','123','old','erc20','0x9876543210987654321098765432109876543210','campaign-3297','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,budget_wei,created_at,updated_at) VALUES('campaign-3297','original','old','public','1000','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, "h3297")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET token_id='new',budget_wei='999999' WHERE id='campaign-3297'`)
	if err != nil {
		t.Fatal(err)
	}
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, "h3297")
	if err != nil {
		t.Fatal(err)
	}
	if after != before || after.PolicyProvenanceAvailable || after.AmountWei != "123" || after.TokenID != "old" {
		t.Fatalf("historical evidence repriced or policy provenance invented: before=%+v after=%+v", before, after)
	}
	if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, "missing"); err == nil {
		t.Fatal("missing claim accepted")
	}
}

// Iter3298: a new process connection must not silently reconstruct policy
// provenance from a changed or removed campaign record.
func TestHistorical3298EvidenceSurvivesRestartWithoutCampaign(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_type,token_address,campaign_id,status,created_at,updated_at,signed_payout_reservation_version) VALUES('h3298','0x1234567890123456789012345678901234567890','200','legacy','native','','historical-removed','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`)
	if err != nil {
		t.Fatal(err)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, "h3298")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, "h3298")
	if err != nil {
		t.Fatal(err)
	}
	if before != after || after.PolicyProvenanceAvailable {
		t.Fatalf("restart fabricated policy provenance: before=%+v after=%+v", before, after)
	}
}

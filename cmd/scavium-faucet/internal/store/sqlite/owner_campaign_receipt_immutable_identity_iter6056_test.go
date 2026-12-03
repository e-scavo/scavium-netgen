package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A sealed receipt cannot be removed to reopen its already consumed
// owner/key namespace. Historical unsealed receipts are not retroactively
// assigned a new integrity contract.
func TestOwnerCampaign6056SealedReceiptCannotBeDeletedAndKeyReused(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, c := ownerCampaignSeed6025(t, s, "6056")
	const key = "create-6056"
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", key); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", key); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("precondition: shared create/disable key should conflict: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), key); err == nil {
		if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", key); !errors.Is(err, ErrCampaignRequestKeyConflict) {
			t.Fatalf("RED: deleted create receipt allowed reuse by disable: %v", err)
		}
		t.Fatal("sealed receipt DELETE erased the original idempotency key")
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", key); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("key reuse after rejected deletion: %v", err)
	}
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", key); err != nil {
		t.Fatalf("intact replay after attempted deletion: %v", err)
	}
}

// Relocating a sealed receipt to another owner/key is equivalent to deleting
// it from its original namespace, despite the digest detecting later replays.
func TestOwnerCampaign6057SealedReceiptIdentityCannotMove(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, c := ownerCampaignSeed6025(t, s, "6057")
	const key = "create-6057"
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", key); err != nil {
		t.Fatal(err)
	}
	for _, sqlText := range []string{
		`UPDATE owner_campaign_request_results SET request_key='moved-6057' WHERE request_key='create-6057'`,
		`UPDATE owner_campaign_request_results SET owner_address='0x0000000000000000000000000000000000000001' WHERE request_key='create-6057'`,
	} {
		if _, err := s.db.ExecContext(ctx, sqlText); err == nil {
			t.Fatalf("sealed receipt identity could be moved: %s", sqlText)
		}
		if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", key); err != nil {
			t.Fatalf("valid replay after attempted identity edit: %v", err)
		}
	}
}

// SQLite REPLACE can internally delete a conflicting row without invoking
// DELETE triggers when recursive_triggers is OFF. An INSERT gate must protect
// a sealed owner/key even when the caller uses a replacement statement.
func TestOwnerCampaign6059SealedReceiptCannotBeReplaced(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, c := ownerCampaignSeed6025(t, s, "6059")
	const key = "create-6059"
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", key); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO owner_campaign_request_results
        (owner_address,request_key,request_hash,result_json,created_at,receipt_kind,receipt_sha256)
        SELECT owner_address,request_key,'forged',result_json,created_at,'',''
        FROM owner_campaign_request_results WHERE owner_address=? AND request_key=?`, owner.Hex(), key); err == nil {
		t.Fatal("sealed receipt replaced by an unsealed forged receipt")
	}
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", key); err != nil {
		t.Fatalf("replay after blocked REPLACE: %v", err)
	}
}

// A pre-075 unsealed row must not acquire invented deletion restrictions
// during the additive 077-079 upgrades. This synthetic row deliberately
// does not assert replay authenticity; only backward schema behavior.
func TestOwnerCampaign6061UnsealedLegacyReceiptsRemainUnsealed(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	owner, c := ownerCampaignSeed6025(t, s, "6061")
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "sealed-6061"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO owner_campaign_request_results
        (owner_address,request_key,request_hash,result_json,created_at,receipt_kind,receipt_sha256)
        SELECT owner_address,'legacy-6061',request_hash,result_json,created_at,'',''
        FROM owner_campaign_request_results WHERE owner_address=? AND request_key='sealed-6061'`, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET request_key='legacy-moved-6061' WHERE owner_address=? AND request_key='legacy-6061'`, owner.Hex()); err != nil {
		t.Fatalf("legacy receipt identity edit unexpectedly blocked: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM owner_campaign_request_results WHERE owner_address=? AND request_key='legacy-moved-6061'`, owner.Hex()); err != nil {
		t.Fatalf("legacy receipt deletion unexpectedly blocked: %v", err)
	}
	if _, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "sealed-6061"); err != nil {
		t.Fatalf("sealed receipt affected by legacy simulation: %v", err)
	}
}

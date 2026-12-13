package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable replay must not return success after its matching audit evidence
// has been deleted, forged or duplicated. An unchanged update is different:
// it has a receipt but deliberately did not create an audit or mutate the row.
func TestIter5869OwnerCampaignReceiptsRequireOriginalAudit(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005869")
	for _, op := range []string{"create", "update", "disable"} {
		for _, corruption := range []string{"missing", "detail", "duplicate"} {
			t.Run(op+"/"+corruption, func(t *testing.T) {
				s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "audit5869.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
					ID: "token5869", Symbol: "AUD", Name: "Audit", Type: domain.TokenTypeERC20,
					Address:  common.HexToAddress("0x0000000000000000000000000000000000005861"),
					Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
					Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
				})
				if err != nil {
					t.Fatal(err)
				}
				campaign := domain.Campaign{ID: "campaign5869", Name: "Original", TokenID: "token5869", Scope: domain.CampaignScopePublic, Enabled: true}
				key := "audit-5869"
				action := "campaign_" + op
				replay := func() error { return nil }
				switch op {
				case "create":
					replay = func() error {
						_, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, campaign, "owner5869", key)
						return err
					}
				case "update":
					created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, "owner5869")
					if err != nil {
						t.Fatal(err)
					}
					campaign.Name = "Updated"
					version := formatTime(created.UpdatedAt)
					replay = func() error {
						_, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, campaign, "owner5869", version, key)
						return err
					}
				case "disable":
					if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, "owner5869"); err != nil {
						t.Fatal(err)
					}
					replay = func() error { return s.DisableOwnerCampaignWithAuditKey(ctx, owner, campaign.ID, "owner5869", key) }
				}
				if err := replay(); err != nil {
					t.Fatalf("first commit: %v", err)
				}
				if err := replay(); err != nil {
					t.Fatalf("intact receipt: %v", err)
				}
				var receiptAt string
				if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&receiptAt); err != nil {
					t.Fatal(err)
				}
				var original int
				if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action=? AND actor=? AND created_at=? AND detail='owner_authorized'`, campaign.ID, action, "owner5869", receiptAt).Scan(&original); err != nil {
					t.Fatal(err)
				}
				if original != 1 {
					t.Fatalf("fixture expected exactly one original audit; got %d", original)
				}
				switch corruption {
				case "missing":
					_, err = s.db.ExecContext(ctx, `DELETE FROM admin_audit_logs WHERE target=? AND action=? AND created_at=?`, campaign.ID, action, receiptAt)
				case "detail":
					_, err = s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='tampered' WHERE target=? AND action=? AND created_at=?`, campaign.ID, action, receiptAt)
				case "duplicate":
					_, err = s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE target=? AND action=? AND created_at=?`, campaign.ID, action, receiptAt)
				}
				if err != nil {
					t.Fatal(err)
				}
				err = replay()
				expected := ErrCampaignVersionConflict
				if op == "disable" {
					expected = ErrCampaignDisableReplayStale4431
				}
				if !errors.Is(err, expected) {
					t.Fatalf("%s replay with %s audit evidence: %v, want %v", op, corruption, err, expected)
				}
				var receipts int
				if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&receipts); err != nil {
					t.Fatal(err)
				}
				if receipts != 1 {
					t.Fatalf("replay inserted unexpected receipts: %d", receipts)
				}
			})
		}
	}
}

func TestIter5870UnchangedOwnerUpdateReceiptNeedsNoPhantomAudit(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005870")
	s, err := Open(filepath.Join(t.TempDir(), "noop5870.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5870", Symbol: "AUD", Name: "Audit", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005871"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign5870", Name: "Same", TokenID: "token5870", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner5870")
	if err != nil {
		t.Fatal(err)
	}
	replay := func() error {
		_, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner5870", formatTime(created.UpdatedAt), "noop5870")
		return err
	}
	if err := replay(); err != nil {
		t.Fatal(err)
	}
	if err := replay(); err != nil {
		t.Fatalf("unchanged replay rejected: %v", err)
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action='campaign_update' AND target=?`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 0 {
		t.Fatalf("noop unexpectedly created %d update audits", audits)
	}
}

// A forged receipt time must not turn a committed update whose audit was
// deleted into a purported no-op update receipt.
func TestIter5873MutatedUpdateReceiptDateCannotBypassAudit(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005873")
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "audit5873.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5873", Symbol: "A", Name: "Audit", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005873"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign5873", Name: "Original", TokenID: "token5873", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner5873")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "New"
	replay := func() error {
		_, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner5873", formatTime(created.UpdatedAt), "key5873")
		return err
	}
	if err := replay(); err != nil {
		t.Fatal(err)
	}
	var receiptAt string
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM owner_campaign_request_results WHERE request_key='key5873'`).Scan(&receiptAt); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM admin_audit_logs WHERE target=? AND action='campaign_update' AND created_at=?`, c.ID, receiptAt); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET created_at='2099-01-01T00:00:00Z' WHERE request_key='key5873'`); err != nil {
		t.Fatal(err)
	}
	if err := replay(); !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("forged no-op provenance accepted: %v", err)
	}
}

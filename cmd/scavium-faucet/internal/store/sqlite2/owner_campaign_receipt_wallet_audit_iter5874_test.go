package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5874WalletAuditedReceiptRepairPreservesSignedProof(t *testing.T) {
	ctx := context.Background()
	for _, op := range []string{"create", "update", "disable"} {
		t.Run(op, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "wallet5874.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = s.Close() }()
			private, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			owner := crypto.PubkeyToAddress(private.PublicKey)
			_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
				ID: "token5874", Symbol: "AUD", Name: "Audit", Type: domain.TokenTypeERC20,
				Address:  common.HexToAddress("0x0000000000000000000000000000000000005874"),
				Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
				Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
			})
			if err != nil {
				t.Fatal(err)
			}
			c := domain.Campaign{ID: "campaign5874", Name: "Old", TokenID: "token5874", Scope: domain.CampaignScopePublic, Enabled: true}
			var version string
			if op != "create" {
				old, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex())
				if err != nil {
					t.Fatal(err)
				}
				version = formatTime(old.UpdatedAt)
			}
			if op == "update" {
				c.Name = "Changed"
			}
			key := "wallet-receipt-5874"
			writer := func(txCtx context.Context) error {
				switch op {
				case "create":
					_, err := s.CreateOwnerCampaignWithAuditKey(txCtx, owner, c, owner.Hex(), key)
					return err
				case "update":
					_, err := s.UpdateOwnerCampaignWithAuditCASKey(txCtx, owner, c, owner.Hex(), version, key)
					return err
				default:
					return s.DisableOwnerCampaignWithAuditKey(txCtx, owner, c.ID, owner.Hex(), key)
				}
			}
			signed := func(id string) string {
				t.Helper()
				now := time.Now().UTC()
				message := "Audit proof " + id
				_, err := s.CreateWalletChallenge(ctx, domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: message, CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(time.Minute)})
				if err != nil {
					t.Fatal(err)
				}
				signature, err := crypto.Sign(accounts.TextHash([]byte(message)), private)
				if err != nil {
					t.Fatal(err)
				}
				return "0x" + common.Bytes2Hex(signature)
			}
			sig1 := signed("first-5874")
			if err := s.RunOwnerCampaignWalletMutation(ctx, owner, "first-5874", sig1, writer); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			var receiptAt string
			if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&receiptAt); err != nil {
				t.Fatal(err)
			}
			// Corrupt audit evidence after commit, as during a damaged migration
			// or manual restore; campaign and request receipt remain unchanged.
			action := "campaign_" + op
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='broken' WHERE action=? AND target=? AND created_at=?`, action, c.ID, receiptAt); err != nil {
				t.Fatal(err)
			}
			sig2 := signed("retry-5874")
			err = s.RunOwnerCampaignWalletMutation(ctx, owner, "retry-5874", sig2, writer)
			expected := ErrCampaignVersionConflict
			if op == "disable" {
				expected = ErrCampaignDisableReplayStale4431
			}
			if !errors.Is(err, expected) {
				t.Fatalf("tampered audit replay result=%v, expected=%v", err, expected)
			}
			if _, err := s.GetWalletChallenge(ctx, "retry-5874", owner, time.Now()); err != nil {
				t.Fatalf("rollback did not restore challenge: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='owner_authorized' WHERE action=? AND target=? AND created_at=?`, action, c.ID, receiptAt); err != nil {
				t.Fatal(err)
			}
			if err := s.RunOwnerCampaignWalletMutation(ctx, owner, "retry-5874", sig2, writer); err != nil {
				t.Fatalf("signed retry after evidence repair: %v", err)
			}
			if _, err := s.GetWalletChallenge(ctx, "retry-5874", owner, time.Now()); err == nil {
				t.Fatal("committed retry left challenge available")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM owner_campaign_request_results WHERE request_key=?`, key).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 1 {
				t.Fatalf("receipt replay inserted extra entries: %d", n)
			}
		})
	}
}

func TestIter5875NoopReceiptRequiresOriginalStateAudit(t *testing.T) {
	ctx := context.Background()
	for _, prior := range []string{"create", "update"} {
		t.Run(prior, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "noop5875.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			owner := common.HexToAddress("0x0000000000000000000000000000000000005875")
			_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5875", Symbol: "AUD", Name: "Audit", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005875"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
			if err != nil {
				t.Fatal(err)
			}
			c := domain.Campaign{ID: "campaign5875", Name: "Old", TokenID: "token5875", Scope: domain.CampaignScopePublic, Enabled: true}
			persisted, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "actor5875")
			if err != nil {
				t.Fatal(err)
			}
			if prior == "update" {
				c.Name = "New"
				persisted, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "actor5875", formatTime(persisted.UpdatedAt))
				if err != nil {
					t.Fatal(err)
				}
			}
			replay := func() error {
				_, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "actor5875", formatTime(persisted.UpdatedAt), "noop5875")
				return err
			}
			if err := replay(); err != nil {
				t.Fatal(err)
			}
			if err := replay(); err != nil {
				t.Fatalf("intact noop replay: %v", err)
			}
			var receiptAt string
			if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM owner_campaign_request_results WHERE request_key='noop5875'`).Scan(&receiptAt); err != nil {
				t.Fatal(err)
			}
			if receiptAt == formatTime(persisted.UpdatedAt) {
				t.Fatal("invalid noop fixture: identical timestamps")
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='tampered' WHERE target=? AND created_at=?`, c.ID, formatTime(persisted.UpdatedAt)); err != nil {
				t.Fatal(err)
			}
			if err := replay(); !errors.Is(err, ErrCampaignVersionConflict) {
				t.Fatalf("noop still accepted with broken original audit: %v", err)
			}
		})
	}
}

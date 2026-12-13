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

func TestIter5861WalletDisableStaleReceiptPreservesChallengeAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "wallet-disable5861.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5861", Symbol: "W", Name: "W", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005861"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "campaign5861", Name: "Initial", TokenID: "token5861", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	seq := 0
	proof := func() (string, string) {
		t.Helper()
		seq++
		id := "challenge5861-" + string(rune('a'+seq))
		now := time.Now().UTC()
		ch := domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "Wallet 5861 " + id, CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
			t.Fatal(err)
		}
		raw, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return id, "0x" + common.Bytes2Hex(raw)
	}
	writer := func(txCtx context.Context) error {
		return s.DisableOwnerCampaignWithAuditKey(txCtx, owner, campaign.ID, owner.Hex(), "disable-5861")
	}
	id, sig := proof()
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, writer); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, sig = proof()
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name='legacy-drift' WHERE id=?`, campaign.ID); err != nil {
		t.Fatal(err)
	}
	err = s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, writer)
	if !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("stale disable replay accepted: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err != nil {
		t.Fatalf("stale replay burned proof: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name='Initial' WHERE id=?`, campaign.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, writer); err != nil {
		t.Fatalf("same proof after repair: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err == nil {
		t.Fatal("successful replay did not consume proof")
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, campaign.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key='disable-5861'`, owner.Hex()).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || receipts != 1 {
		t.Fatalf("duplicate durable records audits=%d receipts=%d", audits, receipts)
	}
}

// v1 receipts already issued before this cut retain the old format and its
// version-based replay contract; new receipts must use the richer snapshot.
func TestIter5862DisableReceiptLegacyCompatibility(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "legacy5862.db")
	s, err := openFreshDurableTestStore6569_6(t, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	owner := common.HexToAddress("0x0000000000000000000000000000000000005862")
	_, err = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token5862", Symbol: "W", Name: "W", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x0000000000000000000000000000000000005862"), Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true, OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign5862", Name: "Legacy", TokenID: "token5862", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key5862"); err != nil {
		t.Fatal(err)
	}
	var result string
	if err := s.db.QueryRowContext(ctx, `SELECT result_json FROM owner_campaign_request_results WHERE request_key='key5862'`).Scan(&result); err != nil {
		t.Fatal(err)
	}
	if result == `{"status":"disabled"}` {
		t.Fatal("new receipt still uses legacy version-only representation")
	}
	// A receipt issued with migration 075 is sealed. Editing only its JSON
	// cannot manufacture an authentic pre-075 receipt, and must be rejected.
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_request_results SET result_json='{"status":"disabled"}' WHERE request_key='key5862'`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key5862"); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("a sealed receipt accepted a synthetic legacy downgrade: %v", err)
	}
	// Recreate the historical pre-075 format while the database is closed to
	// application writes, then let Open upgrade it. This is the meaningful
	// legacy-compatibility check; the new digest cannot be retro-invented.
	for _, statement := range []string{
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_sealed_delete_077`,
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_sealed_identity_078`,
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_sealed_replace_079`,
		`DROP TRIGGER IF EXISTS trg_owner_campaign_receipt_evidence_immutable_075`,
		`ALTER TABLE owner_campaign_request_results DROP COLUMN receipt_sha256`,
		`ALTER TABLE owner_campaign_request_results DROP COLUMN receipt_kind`,
		`DELETE FROM schema_migrations WHERE name IN ('075_owner_campaign_receipt_evidence.sql','076_owner_campaign_receipt_evidence_immutable.sql','077_owner_campaign_receipt_sealed_delete_guard.sql','078_owner_campaign_receipt_sealed_identity_guard.sql','079_owner_campaign_receipt_sealed_replace_guard.sql')`,
	} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dbPath) // upgrade without rewriting the legacy row
	if err != nil {
		t.Fatal(err)
	}
	var kind, seal string
	if err := s.db.QueryRowContext(ctx, `SELECT receipt_kind,receipt_sha256 FROM owner_campaign_request_results WHERE request_key='key5862'`).Scan(&kind, &seal); err != nil {
		t.Fatal(err)
	}
	if kind != "" || seal != "" {
		t.Fatalf("upgrade fabricated evidence for pre-075 receipt: %q %q", kind, seal)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key5862"); err != nil {
		t.Fatalf("authentic legacy v1 receipt rejected: %v", err)
	}
}

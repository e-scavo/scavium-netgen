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

// A stale keyed receipt must not consume a new, authentic Wallet challenge.
// Once legacy corruption is corrected, the SAME challenge may replay the
// original durable receipt without creating duplicate audit rows.
func TestIter5850WalletReceiptDriftPreservesProofAndRecoversAfterRepair(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recover5850.db")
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
	if _, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5850", Symbol: "RT", Name: "Recovery", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005850"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration"}); err != nil {
		t.Fatal(err)
	}

	seq := 0
	sign := func() (string, string) {
		t.Helper()
		seq++
		id := "proof5850-" + string(rune('a'+seq))
		now := time.Now().UTC()
		ch := domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "Wallet 5850 " + id,
			CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
			t.Fatal(err)
		}
		raw, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return id, "0x" + common.Bytes2Hex(raw)
	}
	campaign := domain.Campaign{ID: "campaign5850", Name: "New", TokenID: "token5850", Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}
	createKey := "create-5850"
	create := func(txCtx context.Context) error {
		_, e := s.CreateOwnerCampaignWithAuditKey(txCtx, owner, campaign, owner.Hex(), createKey)
		return e
	}
	id, sig := sign()
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, create); err != nil {
		t.Fatal(err)
	}
	created, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}

	updateReq := campaign
	updateReq.Name = "Updated"
	updateKey := "update-5850"
	expected := formatTime(created.UpdatedAt)
	update := func(txCtx context.Context) error {
		_, e := s.UpdateOwnerCampaignWithAuditCASKey(txCtx, owner, updateReq, owner.Hex(), expected, updateKey)
		return e
	}
	id, sig = sign()
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, update); err != nil {
		t.Fatal(err)
	}

	// Reopen to ensure the receipts and audit are durable, not cached results.
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	verify := func(key, action string, writer func(context.Context) error, change, restore string) {
		t.Helper()
		id, sig := sign()
		if _, err := s.db.ExecContext(ctx, change); err != nil {
			t.Fatal(err)
		}
		err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, writer)
		if !errors.Is(err, ErrCampaignVersionConflict) {
			t.Fatalf("%s stale replay: %v", action, err)
		}
		if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err != nil {
			t.Fatalf("%s stale replay burned proof: %v", action, err)
		}
		if _, err := s.db.ExecContext(ctx, restore); err != nil {
			t.Fatal(err)
		}
		if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, writer); err != nil {
			t.Fatalf("%s retry after repair: %v", action, err)
		}
		if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err == nil {
			t.Fatalf("%s repaired replay did not consume proof", action)
		}
		var receipts, audits int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key=? AND owner_address=?`, key, owner.Hex()).Scan(&receipts); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?`, campaign.ID, action).Scan(&audits); err != nil {
			t.Fatal(err)
		}
		if receipts != 1 || audits != 1 {
			t.Fatalf("%s duplicate receipts=%d audits=%d", action, receipts, audits)
		}
	}
	// Create is already superseded by a later legitimate update, so first
	// test the UPDATE receipt; the stale create receipt remains rejected.
	verify(updateKey, "campaign_update", update,
		`UPDATE campaigns SET budget_wei='13' WHERE id='campaign5850'`,
		`UPDATE campaigns SET budget_wei='10' WHERE id='campaign5850'`)
	id, sig = sign()
	err = s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, create)
	if !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("superseded create receipt incorrectly recovered: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err != nil {
		t.Fatalf("superseded create receipt burned challenge: %v", err)
	}
}

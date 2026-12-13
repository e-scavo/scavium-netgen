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

// Verify durable keyed recovery with a NEW Wallet proof after a response is
// lost. The new Store-scoped transaction context must preserve the original
// one-audit/one-receipt invariant for create, CAS update and disable.
func TestIter5842WalletAtomicKeyedRecoveryAfterLostResponse(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "keyed5842.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	token := domain.FaucetTokenCatalogEntry{
		ID: "token5842", Symbol: "W", Name: "Keyed", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0x0000000000000000000000000000000000005842"), Decimals: 18,
		AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true,
		OwnerAddress: owner, Source: "wallet_registration"}
	if _, err := s.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	sequence := 0
	sign := func() (string, string) {
		t.Helper()
		sequence++
		id := "challenge5842-" + string(rune('a'+sequence))
		now := time.Now().UTC()
		ch := domain.WalletChallenge{ID: id, Address: owner, Nonce: id,
			Message: "Wallet signed proof: " + id, CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
			t.Fatal(err)
		}
		raw, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return id, "0x" + common.Bytes2Hex(raw)
	}
	mutation := func(operation string, writer func(context.Context) error) {
		t.Helper()
		challenge, signature := sign()
		if err := s.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, writer); err != nil {
			t.Fatalf("%s: %v", operation, err)
		}
		if _, err := s.GetWalletChallenge(ctx, challenge, owner, time.Now()); err == nil {
			t.Fatalf("%s did not consume successful Wallet challenge", operation)
		}
	}
	campaign := domain.Campaign{ID: "c5842", Name: "Created", TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}
	createKey := "create-5842-key"
	create := func(txCtx context.Context) error {
		_, e := s.CreateOwnerCampaignWithAuditKey(txCtx, owner, campaign, owner.Hex(), createKey)
		return e
	}
	mutation("create", create)
	mutation("create-retry", create)
	created, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !created.Enabled || created.Name != "Created" {
		t.Fatalf("created state: %+v", created)
	}

	// A conflicting payload must roll back proof consumption. The same proof
	// then succeeds after restoring the original request body.
	conflict := campaign
	conflict.Name = "Not the same request"
	challenge, signature := sign()
	err = s.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, func(txCtx context.Context) error {
		_, e := s.CreateOwnerCampaignWithAuditKey(txCtx, owner, conflict, owner.Hex(), createKey)
		return e
	})
	if !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("same key different payload: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, challenge, owner, time.Now()); err != nil {
		t.Fatalf("conflicting keyed payload consumed challenge: %v", err)
	}
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, challenge, signature, create); err != nil {
		t.Fatalf("correct replay after conflict failed: %v", err)
	}

	updatedReq := campaign
	updatedReq.Name = "Updated"
	version := formatTime(created.UpdatedAt)
	update := func(txCtx context.Context) error {
		_, e := s.UpdateOwnerCampaignWithAuditCASKey(txCtx, owner, updatedReq, owner.Hex(), version, "update-5842-key")
		return e
	}
	mutation("update", update)
	mutation("update-retry", update)
	updated, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || updated.Name != "Updated" {
		t.Fatalf("update state: %+v %v", updated, err)
	}

	disable := func(txCtx context.Context) error {
		return s.DisableOwnerCampaignWithAuditKey(txCtx, owner, campaign.ID, owner.Hex(), "disable-5842-key")
	}
	mutation("disable", disable)
	mutation("disable-retry", disable)
	disabled, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || disabled.Enabled {
		t.Fatalf("disable state: %+v %v", disabled, err)
	}

	for _, action := range []string{"campaign_create", "campaign_update", "campaign_disable"} {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?`, action, campaign.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("%s generated %d audits, expected one", action, n)
		}
	}
	var receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=? AND request_key IN (?,?,?)`, owner.Hex(), createKey, "update-5842-key", "disable-5842-key").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 3 {
		t.Fatalf("durable receipts=%d want 3", receipts)
	}
}

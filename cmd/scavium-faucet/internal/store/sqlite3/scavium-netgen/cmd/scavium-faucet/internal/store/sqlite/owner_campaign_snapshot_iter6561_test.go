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

func ownerPilotFixture6561(t *testing.T, s *Store) (common.Address, func(string) (string, string), domain.Campaign) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	token := domain.FaucetTokenCatalogEntry{
		ID: "sctest1", Symbol: "SCTEST1", Name: "SCAVIUM Test Token 1", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0xe8169c2f1285302629a0a99cb852a9f9829047e9"), Decimals: 18,
		AmountWei: big.NewInt(1_000_000_000_000_000_000), DailyBudgetWei: func() *big.Int { v, _ := new(big.Int).SetString("10000000000000000000", 10); return v }(),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	}
	if _, err := s.CreateFaucetToken(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	makeChallenge := func(id string) (string, string) {
		t.Helper()
		now := time.Now().UTC()
		ch := domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "SCAVIUM owner campaign signed proof " + id,
			CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(4 * time.Minute)}
		if _, err := s.CreateWalletChallenge(context.Background(), ch); err != nil {
			t.Fatal(err)
		}
		raw, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return id, "0x" + common.Bytes2Hex(raw)
	}
	campaign := domain.Campaign{
		ID: "sctest1-pilot-01", Name: "SCTEST1 - Campaña piloto 01", TokenID: "sctest1", Scope: "public",
		BudgetWei: big.NewInt(2_000_000_000_000_000_000), Enabled: false,
	}
	return owner, makeChallenge, campaign
}

func TestIter6561PilotCreateDisabledAndAtomicAudit(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "pilot.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner, challenge, campaign := ownerPilotFixture6561(t, s)
	id, signature := challenge("pilot-valid-6561")
	create := func(txCtx context.Context) error {
		_, e := s.CreateOwnerCampaignWithAudit(txCtx, owner, campaign, owner.Hex())
		return e
	}
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, signature, create); err != nil {
		t.Fatal(err)
	}
	stored, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || stored.TokenID != "sctest1" || stored.Enabled || stored.BudgetWei == nil || stored.BudgetWei.Cmp(campaign.BudgetWei) != 0 {
		t.Fatalf("pilot not stored disabled with exact wei: %+v %v", stored, err)
	}
	if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("successful proof reusable: %v", err)
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target=?`, campaign.ID).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audit count=%d err=%v", audits, err)
	}
	// Duplicate request: campaign/audit cannot be committed and one-use proof
	// must roll back, allowing the same fresh challenge to be corrected.
	id2, sig2 := challenge("pilot-duplicate-6561")
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id2, sig2, create); err == nil {
		t.Fatal("duplicate created")
	}
	if _, err := s.GetWalletChallenge(ctx, id2, owner, time.Now()); err != nil {
		t.Fatalf("duplicate burned proof: %v", err)
	}
	// Invalid recovered signer cannot authorize another owner's campaign.
	otherKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	id3, _ := challenge("pilot-wrong-signer-6561")
	badSignature, err := crypto.Sign(accounts.TextHash([]byte("wrong signer")), otherKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id3, "0x"+common.Bytes2Hex(badSignature), create); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("unauthorized signer: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, id3, owner, time.Now()); err != nil {
		t.Fatalf("invalid signature burned proof: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_create' AND target=?`, campaign.ID).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("extra audit count=%d err=%v", audits, err)
	}
}

func TestIter6561OwnerAtomicBusyStageAndRecovery(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "writer.sqlite")
	holder, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	competitor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer competitor.Close()
	competitor.db.SetMaxOpenConns(1)
	if _, err := competitor.db.Exec("PRAGMA busy_timeout=100"); err != nil {
		t.Fatal(err)
	}
	owner, challenge, campaign := ownerPilotFixture6561(t, holder)
	id, signature := challenge("pilot-busy-6561")
	conn, err := holder.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	locked := true
	defer func() {
		if locked {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	if _, err := conn.ExecContext(ctx, "UPDATE wallet_challenges SET nonce=nonce||'-changed' WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	invoked := false
	create := func(txCtx context.Context) error {
		invoked = true
		_, e := competitor.CreateOwnerCampaignWithAudit(txCtx, owner, campaign, owner.Hex())
		return e
	}
	err = competitor.RunOwnerCampaignWalletMutation(ctx, owner, id, signature, create)
	if err == nil {
		t.Fatal("busy write succeeded during exclusive writer")
	}
	var coded interface{ Code() int }
	if !errors.As(err, &coded) || coded.Code()&255 != 5 {
		t.Fatalf("want SQLITE_BUSY got %T %v", err, err)
	}
	var staged interface{ OwnerCampaignStage6561() string }
	if !errors.As(err, &staged) || staged.OwnerCampaignStage6561() != "challenge.reserve" {
		t.Fatalf("wrong stage %v", err)
	}
	if invoked {
		t.Fatal("executed campaign writer without writer reservation")
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		t.Fatal(err)
	}
	locked = false
	if _, err := holder.GetWalletChallenge(ctx, id, owner, time.Now()); err != nil {
		t.Fatalf("busy burned proof: %v", err)
	}
	if err := competitor.RunOwnerCampaignWalletMutation(ctx, owner, id, signature, create); err != nil {
		t.Fatalf("recovery failed: %v", err)
	}
	if !invoked {
		t.Fatal("writer not invoked after recovery")
	}
	got, err := holder.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled || got.BudgetWei.Cmp(campaign.BudgetWei) != 0 {
		t.Fatalf("wrong pilot after recovery: %+v %v", got, err)
	}
}

// A deterministic reproduction of the old WAL read-to-write upgrade: another
// connection commits between SELECT and UPDATE, so a busy_timeout cannot
// repair the expired read snapshot. The production 6561 path writes first.
func TestIter6561PriorWalletTransactionCanProduceBusySnapshot(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "snapshot.sqlite")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	_, challenge, _ := ownerPilotFixture6561(t, first)
	id, _ := challenge("pilot-old-snapshot-6561")
	tx, err := first.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var nonce string
	if err := tx.QueryRowContext(ctx, "SELECT nonce FROM wallet_challenges WHERE id=?", id).Scan(&nonce); err != nil {
		t.Fatal(err)
	}
	if _, err := second.db.ExecContext(ctx, "UPDATE wallet_challenges SET nonce=nonce||'-changed' WHERE id=?", id); err != nil {
		t.Fatal(err)
	}
	_, err = tx.ExecContext(ctx, "UPDATE wallet_challenges SET consumed_at=? WHERE id=?", formatTime(time.Now()), id)
	var coded interface{ Code() int }
	if !errors.As(err, &coded) || coded.Code() != 517 {
		t.Fatalf("read-to-write snapshot did not reproduce SQLITE_BUSY_SNAPSHOT: %T %v", err, err)
	}
}

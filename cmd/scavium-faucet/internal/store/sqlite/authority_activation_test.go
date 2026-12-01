package sqlite

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type activationRPC struct {
	owner   common.Address
	chainID int64
	fail    bool
	onCall  func()
}

func (m activationRPC) ChainID(context.Context) (*big.Int, error) {
	if m.fail {
		return nil, errors.New("RPC unavailable")
	}
	return big.NewInt(m.chainID), nil
}
func (m activationRPC) BlockNumber(context.Context) (uint64, error) { return 100, nil }
func (m activationRPC) CodeAt(context.Context, common.Address, *big.Int) ([]byte, error) {
	return []byte{0x60, 0x00}, nil
}
func (m activationRPC) StorageAt(context.Context, common.Address, common.Hash, *big.Int) ([]byte, error) {
	return make([]byte, 32), nil
}
func (m activationRPC) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	if m.onCall != nil {
		m.onCall()
	}
	method := msg.Data[:4]
	for _, item := range []struct{ sig, value string }{{"name()", "Example"}, {"symbol()", "EXM"}} {
		if bytes.Equal(method, crypto.Keccak256([]byte(item.sig))[:4]) {
			out := make([]byte, 96)
			out[31] = 32
			out[63] = byte(len(item.value))
			copy(out[64:], item.value)
			return out, nil
		}
	}
	out := make([]byte, 32)
	if bytes.Equal(method, crypto.Keccak256([]byte("decimals()"))[:4]) {
		out[31] = 18
	}
	if bytes.Equal(method, crypto.Keccak256([]byte("owner()"))[:4]) {
		copy(out[12:], m.owner.Bytes())
	}
	return out, nil
}

func setupActivationToken(t *testing.T, s *Store) (string, common.Address, common.Address) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UTC()
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	reg := domain.FaucetTokenRegistration{ID: "activation-reg", TokenID: "activation-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err := s.CreateVerifiedTokenRegistration(ctx, reg, evidence); err != nil {
		t.Fatal(err)
	}
	return reg.TokenID, contract, owner
}

func TestVerifiedActivationRejectsMissingTrustedReader(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if err := s.RevalidateAndEnableToken(context.Background(), "unknown", "operator", nil, 1, 2, common.Hash{}); err == nil {
		t.Fatal("missing trusted reader accepted")
	}
	if err := s.RevalidateAndEnableCampaign(context.Background(), "unknown", "operator", nil, 1, 2, common.Hash{}); err == nil {
		t.Fatal("missing trusted reader accepted for campaign")
	}
}

func TestRevalidateAndEnableTokenSuccessAndFailure(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	for _, tc := range []struct {
		name  string
		rpc   activationRPC
		chain int64
	}{{"RPC outage", activationRPC{owner: owner, chainID: 31337, fail: true}, 31337}, {"wrong chain", activationRPC{owner: owner, chainID: 31337}, 1}, {"ownership transfer", activationRPC{owner: common.HexToAddress("0x3333333333333333333333333333333333333333"), chainID: 31337}, 31337}} {
		t.Run(tc.name, func(t *testing.T) {
			if err := s.RevalidateAndEnableToken(ctx, id, "operator", tc.rpc, tc.chain, 2, common.Hash{}); err == nil {
				t.Fatal("unexpected activation")
			}
			tok, err := s.GetFaucetToken(ctx, id)
			if err != nil || tok.Enabled {
				t.Fatalf("token changed: %+v %v", tok, err)
			}
		})
	}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("token not enabled: %+v %v", token, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'token_enable_authority_revalidated' AND target = ?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count=%d err=%v", count, err)
	}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("duplicate activation accepted")
	}
}

func TestRevalidateAndEnableCampaignRequiresEnabledToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "activation-campaign", Name: "Activation", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("campaign enabled while token disabled")
	}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("campaign not enabled: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'campaign_enable_authority_revalidated' AND target = ?`, campaign.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count=%d err=%v", count, err)
	}
	var canonicalAudit string
	if err := s.db.QueryRowContext(ctx, `SELECT detail FROM admin_audit_logs WHERE action = 'campaign_enable_authority_revalidated' AND target = ?`, campaign.ID).Scan(&canonicalAudit); err != nil || !strings.Contains(canonicalAudit, "block_hash=") || strings.Contains(canonicalAudit, "block_hash="+(common.Hash{}).Hex()) {
		t.Fatalf("campaign canonical audit missing: detail=%q err=%v", canonicalAudit, err)
	}
}

func TestRevalidateAndEnableTokenRejectsConcurrentIdentityChange(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		// Simulate a concurrent database write while RPC is in flight. The
		// activation UPDATE must compare the identity it actually verified.
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET symbol = 'OTHER' WHERE id = ?`, id); err != nil {
			t.Fatalf("concurrent write: %v", err)
		}
	}}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("changed token activated")
	}
	tok, err := s.GetFaucetToken(ctx, id)
	if err != nil || tok.Enabled {
		t.Fatalf("unexpected activation: %+v %v", tok, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'token_enable_authority_revalidated' AND target = ?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected audit count=%d err=%v", count, err)
	}
}

// Disabling a verified token must revoke its active campaigns in the same
// transaction. A failed audit must restore both resources, not only the token.
func TestDisableTokenCascadesCampaignsAtomically(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "disable-cascade-campaign", Name: "Cascade", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_cascade_audit BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'token_disable' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); err == nil {
		t.Fatal("audit failure should abort disable")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("token changed after rollback: %+v %v", token, err)
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("campaign changed after rollback: %+v %v", got, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_cascade_audit`); err != nil {
		t.Fatal(err)
	}
	// Iter2: verified activation grants an owner/chain authority fence. An
	// ordinary administrative cascade cannot bypass it even after audit recovers.
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); !errors.Is(err, ErrTokenDisableAuthorityConflict) {
		t.Fatalf("verified disable must be blocked: %v", err)
	}
	token, err = s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("verified token mutated: %+v %v", token, err)
	}
	got, err = s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("verified campaign mutated: %+v %v", got, err)
	}
	var auditCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&auditCount); err != nil || auditCount != 0 {
		t.Fatalf("unexpected disable audit count=%d err=%v", auditCount, err)
	}

}

// A successful RPC response must not authorize a different campaign revision.
func TestRevalidateAndEnableCampaignRejectsConcurrentRevision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "activation-race-campaign", Name: "Before", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	normal := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", normal, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name = 'After', updated_at = ? WHERE id = ?`, formatTime(now.Add(time.Hour)), campaign.ID); err != nil {
			t.Fatalf("concurrent campaign update: %v", err)
		}
	}}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("changed campaign activated")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign activated: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'campaign_enable_authority_revalidated' AND target = ?`, campaign.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected audit count=%d err=%v", count, err)
	}
}

// Even non-identity catalog edits invalidate an activation snapshot.
func TestRevalidateAndEnableTokenRejectsConcurrentRevision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at = ? WHERE id = ?`, formatTime(time.Now().UTC().Add(time.Hour)), id); err != nil {
			t.Fatalf("concurrent token update: %v", err)
		}
	}}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("changed token activated")
	}
	tok, err := s.GetFaucetToken(ctx, id)
	if err != nil || tok.Enabled {
		t.Fatalf("token activated: %+v %v", tok, err)
	}
}

// A failed durable audit must roll back the state transition. An HTTP success
// must never be possible without its corresponding SQLite audit evidence.
func TestVerifiedTokenActivationRollsBackWhenAuditFails(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_verified_token_audit BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'token_enable_authority_revalidated' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{})
	if err == nil {
		t.Fatal("activation succeeded without durable audit")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || token.Enabled {
		t.Fatalf("token enabled despite audit failure: %+v %v", token, err)
	}
}

func TestVerifiedCampaignActivationRollsBackWhenAuditFails(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "audit-rollback-campaign", Name: "Audit rollback", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_verified_campaign_audit BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'campaign_enable_authority_revalidated' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("campaign enabled without durable audit")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign enabled despite audit failure: %+v %v", got, err)
	}
}

// Moving an already verified campaign to another token must not bypass the
// authority guard by checking only the *new* token ID in UpdateCampaign.
func TestVerifiedCampaignCannotSwapTokenWhileEnabled(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "swap-guard-campaign", Name: "Original", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	other := domain.FaucetTokenCatalogEntry{ID: "unverified-token", Symbol: "OTHER", Name: "Other", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x4444444444444444444444444444444444444444"), Decimals: 18, AmountWei: big.NewInt(1), Enabled: true, OwnerAddress: owner, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateFaucetToken(ctx, other); err != nil {
		t.Fatal(err)
	}
	campaign.TokenID = "unverified-token"
	campaign.Enabled = true
	campaign.UpdatedAt = now.Add(time.Second)
	if _, err := s.UpdateCampaign(ctx, campaign); err == nil {
		t.Fatal("verified campaign switched to unverified token without authority revalidation")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.TokenID != id || !got.Enabled {
		t.Fatalf("campaign unexpectedly changed: %+v %v", got, err)
	}
}

// Expired campaigns must never be activated by the verified endpoint, even
// when the token and the on-chain owner are otherwise valid.
func TestRevalidateAndEnableCampaignRejectsExpiredSchedule(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	earlier := past.Add(-time.Hour)
	campaign := domain.Campaign{ID: "expired-verified-campaign", Name: "Expired", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, StartsAt: &earlier, EndsAt: &past, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("expired campaign activated")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("expired campaign state: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'campaign_enable_authority_revalidated' AND target = ?`, campaign.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected audit count=%d err=%v", count, err)
	}
}

// The activation transaction must independently enforce the schedule. A
// concurrent/legacy writer can change the expiry without bumping updated_at;
// the pre-RPC schedule check alone is not a sufficient commit-time guard.
func TestRevalidateAndEnableCampaignRejectsExpiryChangedDuringRPC(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	baseRPC := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", baseRPC, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	future := now.Add(time.Hour)
	campaign := domain.Campaign{ID: "expiring-during-rpc", Name: "Expiring", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, EndsAt: &future, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET ends_at = ? WHERE id = ?`, formatTime(time.Now().Add(-time.Minute)), campaign.ID); err != nil {
			t.Fatal(err)
		}
	}}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("expired campaign activated after schedule changed during RPC")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign enabled: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'campaign_enable_authority_revalidated' AND target = ?`, campaign.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit count=%d err=%v", count, err)
	}
}

// The revision timestamp is not sufficient by itself: a legacy writer or a
// direct SQL update can change operational fields without bumping updated_at.
func TestVerifiedTokenActivationRejectsUnversionedOperationalWrite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET amount_wei = '999' WHERE id = ?`, id); err != nil {
			t.Fatal(err)
		}
	}}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("unversioned token edit accepted")
	}
	tok, err := s.GetFaucetToken(ctx, id)
	if err != nil || tok.Enabled {
		t.Fatalf("token activated after edit: %+v %v", tok, err)
	}
}

func TestVerifiedCampaignActivationRejectsUnversionedOperationalWrite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "unversioned-campaign", Name: "Before", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	normal := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", normal, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name = 'After' WHERE id = ?`, campaign.ID); err != nil {
			t.Fatal(err)
		}
	}}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("unversioned campaign edit accepted")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign activated after edit: %+v %v", got, err)
	}
}

// Cancellation must never persist a verified registration, its catalog token,
// or a success audit, even if the supplied on-chain evidence is otherwise valid.
func TestVerifiedRegistrationCancelledBeforeWrite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{
		ID: "cancelled-reg", TokenID: "cancelled-token", Symbol: "EXM", Name: "Example",
		Type: domain.TokenTypeERC20, Address: contract, Decimals: 18,
		AmountWei: big.NewInt(100), OwnerAddress: owner,
		Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now,
	}
	evidence := chain.AuthorityEvidence{
		ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner,
		Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.CreateVerifiedTokenRegistration(ctx, reg, evidence); err == nil {
		t.Fatal("cancelled request created verified registration")
	}
	var count int
	for _, query := range []string{
		"SELECT count(*) FROM token_registrations WHERE id = 'cancelled-reg'",
		"SELECT count(*) FROM faucet_tokens WHERE id = 'cancelled-token'",
		"SELECT count(*) FROM admin_audit_logs WHERE target = 'cancelled-reg' AND action = 'token_registration_auto_approved'",
	} {
		if err := s.db.QueryRowContext(context.Background(), query).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("cancelled request persisted %d rows: %s", count, query)
		}
	}
}

func TestActivationEvidenceRecheckedBeforeCommit(t *testing.T) {
	fresh := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1234"), VerifiedAt: time.Now().UTC()}
	if err := validateActivationEvidence(context.Background(), fresh); err != nil {
		t.Fatalf("fresh evidence rejected: %v", err)
	}
	for _, at := range []time.Time{time.Time{}, time.Now().Add(-31 * time.Second), time.Now().Add(6 * time.Second)} {
		if err := validateActivationEvidence(context.Background(), chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1234"), VerifiedAt: at}); err == nil {
			t.Fatalf("invalid evidence accepted: %v", at)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(validateActivationEvidence(ctx, fresh), context.Canceled) {
		t.Fatal("cancelled activation was not rejected")
	}
}

func TestVerifiedActivationRejectsZeroConfirmations(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 0, common.Hash{}); err == nil {
		t.Fatal("zero-confirmation token activation accepted")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || token.Enabled {
		t.Fatalf("token enabled after rejected activation: %+v %v", token, err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, "any", "operator", rpc, 31337, 0, common.Hash{}); err == nil {
		t.Fatal("zero-confirmation campaign activation accepted")
	}
}

func TestVerifiedTokenDisableAuditAtomic(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_disable_audit BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'token_disable' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); err == nil {
		t.Fatal("audit failure accepted")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("disable was not rolled back: %+v %v", token, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_disable_audit`); err != nil {
		t.Fatal(err)
	}
	// Iter3: verified authority is not revocable through the ordinary admin path.
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); !errors.Is(err, ErrTokenDisableAuthorityConflict) {
		t.Fatalf("verified disable should conflict: %v", err)
	}
	token, err = s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("verified token mutated: %+v %v", token, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action='token_disable' AND target=?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("verified disable audit count=%d err=%v", count, err)
	}
}
func TestDisableCampaignWithAuditAtomicRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "disable-campaign-atomic", Name: "Disable", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_campaign_disable_audit BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'campaign_disable' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignWithAudit(ctx, campaign.ID, "operator"); err == nil {
		t.Fatal("audit failure did not reject campaign disable")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("campaign changed despite rollback: %+v %v", got, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_campaign_disable_audit`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignWithAudit(ctx, campaign.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	got, err = s.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign still enabled: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action = 'campaign_disable' AND target = ?`, campaign.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count=%d err=%v", count, err)
	}
	if err := s.DisableCampaignWithAudit(ctx, campaign.ID, "operator"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("duplicate disable: %v", err)
	}
}

// Direct catalog writes must not orphan an enabled campaign. The audited
// DisableTokenWithAudit path is responsible for cascading dependent campaigns.
func TestDirectTokenDisableCannotLeaveEnabledCampaign(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "direct-disable-guard", Name: "Guard", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, id, false); err == nil {
		t.Fatal("direct disable bypassed dependent campaign guard")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("token unexpectedly disabled: %+v %v", token, err)
	}
	token.Enabled = false
	token.UpdatedAt = time.Now().UTC()
	if _, err := s.UpdateFaucetToken(ctx, token); err == nil {
		t.Fatal("direct update bypassed dependent campaign guard")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("campaign unexpectedly disabled: %+v %v", got, err)
	}
	if err := s.DisableTokenWithAudit(ctx, id, "operator"); !errors.Is(err, ErrTokenDisableAuthorityConflict) {
		t.Fatalf("verified campaign should fence ordinary disable: %v", err)
	}
	got, err = s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("verified campaign mutated: %+v %v", got, err)
	}
}
func (m activationRPC) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: new(big.Int).Set(n)}, nil
}

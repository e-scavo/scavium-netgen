package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// rpcDrift4963 simulates a canonical RPC head regression only AFTER the
// verifier has returned positive authority. This isolates the persistence
// boundary, rather than retesting the verifier's own finality checks.
type rpcDrift4963 struct {
	activationRPC
	calls        int
	regressAfter int
}

func (r *rpcDrift4963) BlockNumber(context.Context) (uint64, error) {
	r.calls++
	if r.regressAfter > 0 && r.calls > r.regressAfter {
		return 90, nil
	}
	return 100, nil
}
func TestAuthority4963RejectsRPCDriftAtPersistenceBoundary(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id, contract, owner := setupActivationToken(t, s)
			if kind == "campaign" {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				now := time.Now().UTC()
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "rpc-4963-campaign", TokenID: id, Name: "RPC drift", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
			}
			// Measure the verifier's own head inspections, then regress on the
			// first extra inspection performed at the SQLite persistence boundary.
			probe := &rpcDrift4963{activationRPC: activationRPC{owner: owner, chainID: 31337}}
			if _, err := chain.VerifyERC20Authority(ctx, probe, 31337, contract, owner, 2, common.Hash{}); err != nil {
				t.Fatal(err)
			}
			if probe.calls == 0 {
				t.Fatal("verifier did not inspect canonical head")
			}
			rpc := &rpcDrift4963{activationRPC: activationRPC{owner: owner, chainID: 31337}, regressAfter: probe.calls}
			key := "rpc-4963-" + kind
			var err error
			if kind == "token" {
				err = s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, key)
			} else {
				err = s.RevalidateAndEnableCampaignKey4330(ctx, "rpc-4963-campaign", "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err == nil || !strings.Contains(err.Error(), "authority") {
				t.Fatalf("post-verification head regression accepted: %v", err)
			}
			var enabled bool
			table, target := "faucet_tokens", id
			if kind == "campaign" {
				table, target = "campaigns", "rpc-4963-campaign"
			}
			if err := s.db.QueryRowContext(ctx, "SELECT enabled FROM "+table+" WHERE id=?", target).Scan(&enabled); err != nil || enabled {
				t.Fatalf("partial grant: enabled=%v err=%v", enabled, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&count); err != nil || count != 0 {
				t.Fatalf("receipt persisted: %d %v", count, err)
			}
			action := "token_enable_authority_revalidated"
			if kind == "campaign" {
				action = "campaign_enable_authority_revalidated"
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&count); err != nil || count != 0 {
				t.Fatalf("audit persisted: %d %v", count, err)
			}
			// A fresh stable authority read must recover the same key exactly once.
			stable := activationRPC{owner: owner, chainID: 31337}
			if kind == "token" {
				err = s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", stable, 31337, 2, common.Hash{}, key)
			} else {
				err = s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", stable, 31337, 2, common.Hash{}, key)
			}
			if err != nil {
				t.Fatalf("stable retry: %v", err)
			}
		})
	}
}

// Keep the mock's chain identity stable while the canonical head regresses.

// Iter4964: a durable receipt cannot bypass the canonical postflight check.
// This also verifies that a failed replay never adds an audit or receipt.
func TestAuthority4964RejectsRPCDriftOnDurableReplay(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id, contract, owner := setupActivationToken(t, s)
			stable := activationRPC{owner: owner, chainID: 31337}
			target := id
			if kind == "campaign" {
				// A verified token may not be disabled ordinarily merely to
				// synthesize a keyed activation fixture. Keep the token
				// unactivated until the keyed writer in the token branch.
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", stable, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				now := time.Now().UTC()
				target = "rpc-4964-campaign"
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: target, TokenID: id, Name: "RPC replay", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
			}
			key := "rpc-4964-" + kind
			run := func(r chain.AuthorityReader) error {
				if kind == "token" {
					return s.RevalidateAndEnableTokenKey4330(ctx, target, "operator", r, 31337, 2, common.Hash{}, key)
				}
				return s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", r, 31337, 2, common.Hash{}, key)
			}
			if err := run(stable); err != nil {
				t.Fatal(err)
			}
			probe := &rpcDrift4963{activationRPC: stable}
			if _, err := chain.VerifyERC20Authority(ctx, probe, 31337, contract, owner, 2, common.Hash{}); err != nil {
				t.Fatal(err)
			}
			drifting := &rpcDrift4963{activationRPC: stable, regressAfter: probe.calls}
			if err := run(drifting); err == nil {
				t.Fatal("durable replay accepted after canonical regression")
			}
			var count int
			action := "token_enable_authority_revalidated"
			if kind == "campaign" {
				action = "campaign_enable_authority_revalidated"
			}
			wantAudits := 1 // one keyed activation; no forbidden ordinary disable
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&count); err != nil || count != wantAudits {
				t.Fatalf("audit count=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&count); err != nil || count != 1 {
				t.Fatalf("receipt count=%d err=%v", count, err)
			}
			if err := run(stable); err != nil {
				t.Fatalf("replay after RPC recovery: %v", err)
			}
		})
	}
}

// Iter4965: a same-height reorg is not visible from BlockNumber alone.
// HeaderByNumber must still match the exact canonical hash at the DB boundary.
type rpcHeaderDrift4965 struct {
	activationRPC
	headers      int
	regressAfter int
}

func (r *rpcHeaderDrift4965) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	r.headers++
	h := &types.Header{Number: new(big.Int).Set(n)}
	if r.regressAfter > 0 && r.headers > r.regressAfter {
		h.Extra = []byte("same-height-reorg-4965")
	}
	return h, nil
}
func TestAuthority4965RejectsSameHeightReorgBeforeCommit(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id, contract, owner := setupActivationToken(t, s)
			stable := activationRPC{owner: owner, chainID: 31337}
			target := id
			if kind == "campaign" {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", stable, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				now := time.Now().UTC()
				target = "rpc-4965-campaign"
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: target, TokenID: id, Name: "Canonical reorg", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
			}
			probe := &rpcHeaderDrift4965{activationRPC: stable}
			if _, err := chain.VerifyERC20Authority(ctx, probe, 31337, contract, owner, 2, common.Hash{}); err != nil {
				t.Fatal(err)
			}
			rpc := &rpcHeaderDrift4965{activationRPC: stable, regressAfter: probe.headers}
			key := "rpc-4965-" + kind
			var err error
			if kind == "token" {
				err = s.RevalidateAndEnableTokenKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
			} else {
				err = s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err == nil || !strings.Contains(err.Error(), "canonical block changed") {
				t.Fatalf("same-height reorg accepted: %v", err)
			}
			table := "faucet_tokens"
			if kind == "campaign" {
				table = "campaigns"
			}
			var enabled bool
			if err := s.db.QueryRowContext(ctx, "SELECT enabled FROM "+table+" WHERE id=?", target).Scan(&enabled); err != nil || enabled {
				t.Fatalf("partial grant enabled=%v err=%v", enabled, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&count); err != nil || count != 0 {
				t.Fatalf("receipt persisted %d %v", count, err)
			}
		})
	}
}

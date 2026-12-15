package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// The read-only processor must be the operator-configured processor for this
// exact Store, custody account, chain and confirmation policy. No caller can
// supply a different RPC/ledger by embedding fields in a signed intent.
func (s *Store) checkManagedProcessor6572(r lifecycleRuntime6572, p *funding.Processor) error {
	if !r.valid() || p == nil || p.Repo != s || p.RPC == nil || p.Balances == nil || p.ChainID != r.chainID || p.Distributor != r.distributor || p.Confirmations != r.confirmations {
		return errIntentIntegrity6572
	}
	return nil
}

type lifecycleBalanceObservation6572 struct {
	height               uint64
	hash                 common.Hash
	native, token, quote *big.Int
	observed             time.Time
}

func readLifecycleBalanceWords6572(ctx context.Context, p *funding.Processor, contract common.Address, height uint64) (*big.Int, *big.Int, error) {
	at := new(big.Int).SetUint64(height)
	native, e := p.Balances.BalanceAt(ctx, p.Distributor, at)
	if e != nil {
		return nil, nil, e
	}
	if native == nil || native.Sign() < 0 || native.BitLen() > 256 {
		return nil, nil, errIntentIntegrity6572
	}
	data := make([]byte, 36)
	copy(data, []byte{0x70, 0xa0, 0x82, 0x31})
	copy(data[16:], p.Distributor.Bytes())
	raw, e := p.Balances.CallContract(ctx, ethereum.CallMsg{To: &contract, Data: data}, at)
	if e != nil {
		return nil, nil, e
	}
	if len(raw) != 32 {
		return nil, nil, errIntentIntegrity6572
	}
	return new(big.Int).Set(native), new(big.Int).SetBytes(raw), ctx.Err()
}
func lifecycleBalanceHash6572(ctx context.Context, p *funding.Processor, height uint64) (common.Hash, error) {
	h, e := p.RPC.HeaderByNumber(ctx, new(big.Int).SetUint64(height))
	if e != nil {
		return common.Hash{}, e
	}
	if h == nil || h.Number == nil || !h.Number.IsUint64() || h.Number.Uint64() != height {
		return common.Hash{}, errIntentIntegrity6572
	}
	return canonicalrpc.PublishedHeaderHash(ctx, p.RPC, h)
}
func observeLifecycleBalances6572(ctx context.Context, p *funding.Processor, contract common.Address) (lifecycleBalanceObservation6572, error) {
	var out lifecycleBalanceObservation6572
	actual, e := p.RPC.ChainID(ctx)
	if e != nil {
		return out, e
	}
	if actual == nil || !actual.IsInt64() || actual.Int64() != p.ChainID {
		return out, errLifecycleAuthority6572
	}
	out.height, e = p.RPC.BlockNumber(ctx)
	if e != nil {
		return out, e
	}
	out.hash, e = lifecycleBalanceHash6572(ctx, p, out.height)
	if e != nil {
		return out, e
	}
	out.native, out.token, e = readLifecycleBalanceWords6572(ctx, p, contract, out.height)
	if e != nil {
		return out, e
	}
	out.quote, e = p.PriceQuote(ctx)
	if e != nil {
		return out, e
	}
	if out.quote == nil || out.quote.Sign() <= 0 || out.quote.BitLen() > 256 {
		return out, errIntentIntegrity6572
	}
	out.observed = time.Now().UTC()
	if e = out.recheck(ctx, p, contract); e != nil {
		return lifecycleBalanceObservation6572{}, e
	}
	return out, nil
}
func (o lifecycleBalanceObservation6572) recheck(ctx context.Context, p *funding.Processor, contract common.Address) error {
	if o.hash == (common.Hash{}) || o.observed.IsZero() || time.Since(o.observed) < 0 || time.Since(o.observed) > 30*time.Second {
		return errIntentIntegrity6572
	}
	actual, e := p.RPC.ChainID(ctx)
	if e != nil {
		return e
	}
	if actual == nil || !actual.IsInt64() || actual.Int64() != p.ChainID {
		return errLifecycleAuthority6572
	}
	head, e := p.RPC.BlockNumber(ctx)
	if e != nil {
		return e
	}
	if head < o.height {
		return errIntentIntegrity6572
	}
	h, e := lifecycleBalanceHash6572(ctx, p, o.height)
	if e != nil {
		return e
	}
	if h != o.hash {
		return errIntentIntegrity6572
	}
	native, token, e := readLifecycleBalanceWords6572(ctx, p, contract, o.height)
	if e != nil {
		return e
	}
	if native.Cmp(o.native) != 0 || token.Cmp(o.token) != 0 {
		return errIntentIntegrity6572
	}
	h, e = lifecycleBalanceHash6572(ctx, p, o.height)
	if e != nil {
		return e
	}
	if h != o.hash {
		return errIntentIntegrity6572
	}
	return ctx.Err()
}

// Reuse the historical funding ledger calculations inside the actual writer.
// A funded campaign need only cover one claim, not its entire logical budget.
func liveManagedSnapshot6572(ctx context.Context, tx *sql.Tx, c lifecycleCampaign6572, o lifecycleBalanceObservation6572) (funding.Snapshot, error) {
	snap, e := fundingSnapshotTx6572(ctx, tx, c.campaign.OwnerAddress, c.campaign.ID)
	if e != nil {
		return snap, e
	}
	gas, e := fundingOutstandingQuery6572(ctx, tx, "", false)
	if e != nil {
		return snap, e
	}
	token, e := fundingContractOutstandingQuery6572(ctx, tx, c.token.token.Address)
	if e != nil {
		return snap, e
	}
	if o.native == nil || o.token == nil || o.quote == nil || o.quote.Sign() <= 0 {
		return snap, errIntentIntegrity6572
	}
	snap.DistributorTokenBalanceWei = o.token.String()
	snap.DistributorNativeBalanceWei = o.native.String()
	snap.NextClaimGasCeilingWei = o.quote.String()
	snap.CurrentGasPriceWei = new(big.Int).Div(new(big.Int).Set(o.quote), big.NewInt(300000)).String()
	snap.Solvent = o.token.Cmp(token) >= 0 && o.native.Cmp(gas) >= 0
	tokAvail, e := positiveDecimal6562(snap.TokenAvailableWei)
	if e != nil {
		return snap, e
	}
	gasAvail, e := positiveDecimal6562(snap.GasAvailableWei)
	if e != nil {
		return snap, e
	}
	spent, e := positiveDecimal6562(snap.TokenSpentWei)
	if e != nil {
		return snap, e
	}
	pending, e := positiveDecimal6562(snap.TokenPendingWei)
	if e != nil {
		return snap, e
	}
	per := c.token.token.AmountWei
	if per == nil || per.Sign() <= 0 || c.campaign.BudgetWei == nil {
		return snap, errIntentIntegrity6572
	}
	max := new(big.Int).Div(tokAvail, per)
	gasCount := new(big.Int).Div(gasAvail, o.quote)
	if max.Cmp(gasCount) > 0 {
		max = gasCount
	}
	budgetCount := new(big.Int).Div(minusClamp6562(c.campaign.BudgetWei, plus6562(spent, pending)), per)
	if max.Cmp(budgetCount) > 0 {
		max = budgetCount
	}
	if !snap.Solvent {
		max.SetInt64(0)
		snap.Status = "shared_balance_insolvent"
	} else if max.Sign() > 0 {
		snap.Status = "funded"
	} else if snap.Status == "credited_unverified_balance" {
		snap.Status = "insufficient_for_next_claim"
	}
	snap.AffordableClaims = max.String()
	return snap, nil
}

// Verified activation uses the real authority verifier and the existing shared
// ledger, with no business commit on merely a successful identity proof.
func (s *Store) executeManagedActivation6572(ctx context.Context, r lifecycleRuntime6572, p *funding.Processor, owner common.Address, id, sig string, i ownerintent.Intent) (intentResult6572, error) {
	var zero intentResult6572
	if e := s.checkManagedProcessor6572(r, p); e != nil {
		return zero, e
	}
	rpc, ok := p.RPC.(chain.AuthorityReader)
	if !ok || invalidActivationRPC984(rpc) {
		return zero, errIntentIntegrity6572
	}
	if i["operation"] != "token_enable_verified" && i["operation"] != "campaign_enable_verified" {
		return zero, ownerintent.ErrInvalidIntent
	}
	a, e := s.admitOwnerIntent6572(ctx, owner, id, sig, r.audience, r.chain(), i, r.check)
	if e != nil {
		return zero, e
	}
	work, cancel := context.WithDeadline(ctx, a.deadline)
	defer cancel()
	fail := func(e error) (intentResult6572, error) { _ = s.abortOwnerIntent6572(ctx, a); return zero, e }
	contract := common.HexToAddress(i["token_contract"])
	authorityCtx, stop := context.WithTimeout(work, 18*time.Second)
	ev, e := chain.VerifyERC20Authority(authorityCtx, rpc, r.chainID, contract, owner, r.confirmations, r.role)
	stop()
	if e != nil {
		return fail(e)
	}
	obs, e := observeLifecycleBalances6572(work, p, contract)
	if e != nil {
		return fail(e)
	}
	return s.commitOwnerIntent6572(work, a, r.check, func(inner context.Context, tx *sql.Tx, intent ownerintent.Intent) (intentResult6572, error) {
		var out intentResult6572
		l, e := r.token(inner, tx, intent["token_id"], owner)
		if e != nil {
			return out, e
		}
		if ev.ChainID != r.chainID || ev.Contract != l.token.Address || ev.Signer != owner || ev.Owner != owner || ev.Mechanism != l.mechanism || ev.Name != l.token.Name || ev.Symbol != l.token.Symbol || int(ev.Decimals) != l.token.Decimals || ev.Block == 0 || ev.BlockHash == (common.Hash{}) || ev.VerifiedAt.IsZero() || time.Since(ev.VerifiedAt) < 0 || time.Since(ev.VerifiedAt) > 30*time.Second {
			return out, errLifecycleAuthority6572
		}
		campaignID := intent["resource_id"]
		if intent["operation"] == "token_enable_verified" {
			campaignID = intent["campaign_id"]
		}
		c, e := r.campaign(inner, tx, campaignID, owner)
		if e != nil {
			return out, e
		}
		snap, e := liveManagedSnapshot6572(inner, tx, c, obs)
		if e != nil {
			return out, e
		}
		if !snap.Solvent {
			return out, errLifecycleInsolvent6572
		}
		n, e := positiveDecimal6562(snap.AffordableClaims)
		if e != nil {
			return out, e
		}
		if n.Sign() == 0 {
			return out, errLifecycleFunding6572
		}
		// Final canonical and balance checks share ONE 3s budget, not 3s each.
		final, done := context.WithTimeout(inner, 3*time.Second)
		defer done()
		if e = chain.RecheckAuthorityCanonicalBeforeCommit4963(final, rpc, ev, r.confirmations); e != nil {
			return out, e
		}
		if e = obs.recheck(final, p, contract); e != nil {
			return out, e
		}
		if e = final.Err(); e != nil {
			return out, e
		}
		switch intent["operation"] {
		case "token_enable_verified":
			stamp, e := laterLifecycleStamp6572(l.token.UpdatedAt)
			if e != nil {
				return out, e
			}
			if e = strictOne6572(tx.ExecContext(inner, `UPDATE faucet_tokens SET enabled=1,updated_at=? WHERE id=? AND updated_at=?`, stamp, l.token.ID, formatTime(l.token.UpdatedAt))); e != nil {
				return out, e
			}
			if e = strictOne6572(tx.ExecContext(inner, `UPDATE owner_lifecycle_tokens_6572 SET generation=generation+1,state='enabled',updated_at=? WHERE token_id=? AND generation=? AND held=0`, stamp, l.token.ID, l.generation)); e != nil {
				return out, e
			}
		case "campaign_enable_verified":
			stamp, e := laterLifecycleStamp6572(c.campaign.UpdatedAt)
			if e != nil {
				return out, e
			}
			if e = strictOne6572(tx.ExecContext(inner, `UPDATE campaigns SET enabled=1,updated_at=? WHERE id=? AND updated_at=?`, stamp, c.campaign.ID, formatTime(c.campaign.UpdatedAt))); e != nil {
				return out, e
			}
			if e = strictOne6572(tx.ExecContext(inner, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=?,state='enabled',updated_at=? WHERE campaign_id=? AND generation=? AND held=0`, l.generation, stamp, c.campaign.ID, c.generation)); e != nil {
				return out, e
			}
		}
		out.auditID, e = intentAudit6572(inner, tx, intent, fmt.Sprintf("chain=%d;block=%d;block_hash=%s;mechanism=%s;balance_block=%d;balance_hash=%s;affordable_claims=%s", ev.ChainID, ev.Block, ev.BlockHash.Hex(), ev.Mechanism, obs.height, obs.hash.Hex(), snap.AffordableClaims))
		if e != nil {
			return out, e
		}
		out.resultVersion, e = r.currentVersion(inner, tx, intent)
		if e == nil {
			e = r.fillBusinessResult(inner, tx, intent, &out)
		}
		return out, e
	}, true)
}

// Managed credit uses the same canonical verifier and ledger table as 6562;
// the origin/current policy pair and attempt fence are rechecked under writer.
func (s *Store) executeManagedDeposit6572(ctx context.Context, r lifecycleRuntime6572, p *funding.Processor, owner common.Address, id, sig string, i ownerintent.Intent) (intentResult6572, error) {
	var zero intentResult6572
	if e := s.checkManagedProcessor6572(r, p); e != nil {
		return zero, e
	}
	if i["operation"] != "funding_deposit" {
		return zero, ownerintent.ErrInvalidIntent
	}
	a, e := s.admitOwnerIntent6572(ctx, owner, id, sig, r.audience, r.chain(), i, r.check)
	if e != nil {
		return zero, e
	}
	work, cancel := context.WithDeadline(ctx, a.deadline)
	defer cancel()
	fail := func(e error) (intentResult6572, error) { _ = s.abortOwnerIntent6572(ctx, a); return zero, e }
	verify := func(ctx context.Context, depth uint64) (funding.Evidence, error) {
		return funding.VerifyDeposit(ctx, p.RPC, common.HexToHash(i["tx_hash"]), r.chainID, depth, owner, r.distributor, common.HexToAddress(i["token_contract"]), i["resource_id"], i["token_id"], i["asset"])
	}
	read, e := s.db.BeginTx(work, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return fail(e)
	}
	c, e := r.campaign(work, read, i["resource_id"], owner)
	if e != nil {
		read.Rollback()
		return fail(e)
	}
	policy, e := r.policy(c)
	if e != nil {
		read.Rollback()
		return fail(e)
	}
	depth, e := checkFundingPolicyPair6572(work, read, i, policy)
	read.Rollback()
	if e != nil {
		return fail(e)
	}
	ev, e := verify(work, depth)
	if e != nil {
		return fail(e)
	}
	return s.commitOwnerIntent6572(work, a, r.check, func(inner context.Context, tx *sql.Tx, intent ownerintent.Intent) (intentResult6572, error) {
		c, e := r.campaign(inner, tx, intent["resource_id"], owner)
		if e != nil {
			return zero, e
		}
		p, e := r.policy(c)
		if e != nil {
			return zero, e
		}
		required, e := checkFundingPolicyPair6572(inner, tx, intent, p)
		if e != nil {
			return zero, e
		}
		final, stop := context.WithTimeout(inner, 3*time.Second)
		defer stop()
		again, e := verify(final, required)
		if e != nil {
			return zero, e
		}
		if again.Amount == nil || ev.Amount == nil || again.Amount.Cmp(ev.Amount) != 0 || again.TxHash != ev.TxHash || again.BlockHash != ev.BlockHash || again.BlockNumber != ev.BlockNumber || again.Owner != ev.Owner || again.Distributor != ev.Distributor || again.ChainID != ev.ChainID || again.CampaignID != ev.CampaignID || again.TokenID != ev.TokenID || again.Asset != ev.Asset {
			return zero, funding.ErrInvalidDeposit
		}
		if e = final.Err(); e != nil {
			return zero, e
		}
		_, e = tx.ExecContext(inner, `INSERT INTO owner_campaign_funding_deposits_6562(tx_hash,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash,credited_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, strings.ToLower(again.TxHash.Hex()), again.CampaignID, again.TokenID, again.Asset, again.Amount.String(), strings.ToLower(again.Owner.Hex()), strings.ToLower(again.Distributor.Hex()), again.ChainID, again.BlockNumber, strings.ToLower(again.BlockHash.Hex()), formatTime(time.Now().UTC()))
		if e != nil {
			return zero, e
		}
		return intentResult6572{depositHash: strings.ToLower(again.TxHash.Hex())}, nil
	}, true)
}

// Return a coherent live snapshot with a durable policy only if the
// observed resource versions and canonical balances still match under writer.
func (s *Store) readManagedFunding6572(ctx context.Context, r lifecycleRuntime6572, p *funding.Processor, owner common.Address, id string) (map[string]any, error) {
	if e := s.checkManagedProcessor6572(r, p); e != nil {
		return nil, e
	}
	read, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return nil, e
	}
	c, e := r.campaign(ctx, read, id, owner)
	read.Rollback()
	if e != nil {
		return nil, e
	}
	if c.token.mode == "legacy" {
		return nil, errLifecycleRequired6572
	}
	// A blocked legacy-provenance resource may still have valid historical
	// credits. Resolve the persisted campaign/token owner before reading any
	// balance, but do not manufacture a positive policy or missing registration.
	if c.token.token.Source != "wallet_registration" || string(c.token.token.Type) != "erc20" || c.token.token.Address == (common.Address{}) || c.token.token.OwnerAddress != owner {
		return nil, errIntentIntegrity6572
	}
	obs, e := observeLifecycleBalances6572(ctx, p, c.token.token.Address)
	if e != nil {
		return nil, e
	}
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = r.requireBound(ctx, tx); e != nil {
		return nil, e
	}
	current, e := r.campaign(ctx, tx, id, owner)
	if e != nil {
		return nil, e
	}
	if current.version != c.version {
		return nil, errLifecycleVersion6572
	}
	snap, e := liveManagedSnapshot6572(ctx, tx, current, obs)
	if e != nil {
		return nil, e
	}
	final, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	if e = obs.recheck(final, p, current.token.token.Address); e != nil {
		return nil, e
	}
	var wirePolicy any
	if current.token.mode == "managed" {
		policy, e := r.policy(current)
		if e != nil {
			return nil, e
		}
		record, e := ownerintent.NewPolicyRecord(policy, time.Now().UTC())
		if e != nil {
			return nil, e
		}
		if e = insertManagedPolicyRecord6572(ctx, tx, record); e != nil {
			return nil, e
		}
		wirePolicy = record.Policy
	}
	// Ambiguous provenance deliberately omits deposit_policy: there is no
	// trusted registration/control identity for issuing transfer instructions.
	out, e := managedSnapshotMap6572(snap, current, wirePolicy)
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return out, nil
}

// A precommit error never proves that an uncertain SQL Commit rolled back.
// Only the explicit pre-business abort path above can immediately terminate.

func managedSnapshotMap6572(snap funding.Snapshot, c lifecycleCampaign6572, policy any) (map[string]any, error) {
	// Preserve historical wire keys and exact integer strings; only append the
	// two new private objects. No monetary data passes through a float.
	raw, e := json.Marshal(snap)
	if e != nil {
		return nil, e
	}
	var out map[string]any
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.UseNumber()
	if e = d.Decode(&out); e != nil {
		return nil, e
	}
	if policy != nil {
		out["deposit_policy"] = policy
	} else {
		delete(out, "deposit_policy")
	}
	out["owner_lifecycle"] = c.projection()
	return out, nil
}

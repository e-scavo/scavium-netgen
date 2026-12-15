package sqlite

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// ReverifyPendingRegistration6571 is intentionally not an admin review. The
// existing row, original proof, and original audit remain intact. Fresh proof
// consumption, same-row transition, disabled token, listing and new evidence
// are one transaction. No payout or activation code is reachable here.
func (s *Store) ReverifyPendingRegistration6571(ctx context.Context, original domain.FaucetTokenRegistration, proof domain.WalletChallenge, ev chain.AuthorityEvidence, rpc chain.AuthorityReader, chainID int64, confirmations uint64, role common.Hash) (_ domain.FaucetTokenRegistration, retErr error) {
	stage := "sqlite.reverify.preflight"
	defer func() { retErr = domain.RegistrationStage6570(stage, retErr) }()
	if s == nil || s.db == nil || ctx == nil || invalidActivationRPC984(rpc) || chainID <= 0 || confirmations == 0 {
		return domain.FaucetTokenRegistration{}, errors.New("invalid reverify inputs")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err := validateRegistrationIdentity4553(original); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if original.Status != domain.TokenRegistrationPending || original.Type != domain.TokenTypeERC20 || original.OwnerAddress == (common.Address{}) || original.Address == (common.Address{}) || original.AmountWei == nil || original.AmountWei.Sign() <= 0 || (original.DailyBudgetWei != nil && original.DailyBudgetWei.Sign() < 0) || original.Decimals < 0 || original.Decimals > 36 || original.WalletChallengeID == "" || proof.ID == "" || proof.ID == original.WalletChallengeID || proof.Address != original.OwnerAddress || proof.ConsumedAt != nil || proof.Nonce == "" || proof.Message == "" {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	if ev.ChainID != chainID || ev.Block == 0 || ev.BlockHash == (common.Hash{}) || ev.Contract != original.Address || ev.Signer != original.OwnerAddress || ev.Owner != original.OwnerAddress || ev.Name != original.Name || ev.Symbol != original.Symbol || int(ev.Decimals) != original.Decimals || (ev.Mechanism != "owner()" && (role == (common.Hash{}) || ev.Mechanism != "access_control:"+role.Hex() || !validAuthorityRoleMechanism(ev.Mechanism))) {
		return domain.FaucetTokenRegistration{}, errors.New("invalid reverify authority evidence")
	}
	fresh := func() bool {
		age := time.Since(ev.VerifiedAt)
		return !ev.VerifiedAt.IsZero() && age >= -5*time.Second && age <= 30*time.Second
	}
	if !fresh() {
		return domain.FaucetTokenRegistration{}, errors.New("stale reverify evidence")
	}
	stage = "sqlite.reverify.begin"
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	defer tx.Rollback()
	// The first statement obtains the write reservation. Never open a WAL read
	// snapshot and then try to upgrade it while another connection writes.
	stage = "sqlite.challenge.consume"
	freshProof := original
	freshProof.WalletChallengeID = proof.ID
	if err = consumeRegistrationChallengeTx(ctx, tx, freshProof, time.Now().UTC()); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "sqlite.reverify.identity"
	var nonce, message, createdText, expiresText string
	if err = tx.QueryRowContext(ctx, `SELECT nonce,message,created_at,expires_at FROM wallet_challenges WHERE id=?`, proof.ID).Scan(&nonce, &message, &createdText, &expiresText); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	created, ce := parseTime(createdText)
	expires, ee := parseTime(expiresText)
	if nonce != proof.Nonce || message != proof.Message || ce != nil || ee != nil || !created.Equal(proof.CreatedAt) || !expires.Equal(proof.ExpiresAt) {
		return domain.FaucetTokenRegistration{}, domain.ErrWalletChallengeInvalid
	}
	reg, err := scanTokenRegistration(tx.QueryRowContext(ctx, `SELECT id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE id=?`, original.ID))
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if !reflect.DeepEqual(reg, original) || !fresh() {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	// Only a previously signed Wallet submission may use this recovery path.
	// It is not a way to promote an arbitrary pending admin/legacy record.
	var consumed, issued, expiry string
	err = tx.QueryRowContext(ctx, `SELECT consumed_at,created_at,expires_at FROM wallet_challenges WHERE id=? AND lower(address)=lower(?) AND consumed_at IS NOT NULL AND length(trim(nonce))>0 AND length(trim(message))>0`, reg.WalletChallengeID, reg.OwnerAddress.Hex()).Scan(&consumed, &issued, &expiry)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	ct, cErr := parseTime(consumed)
	it, iErr := parseTime(issued)
	et, eErr := parseTime(expiry)
	if cErr != nil || iErr != nil || eErr != nil || ct.Before(it) || !ct.Before(et) || ct.After(time.Now()) {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_submit' AND target=? AND lower(actor)=lower(?) AND detail=?`, reg.ID, reg.OwnerAddress.Hex(), reg.TokenID).Scan(&count); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if count != 1 {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	// Reject aliases as well as duplicate logical IDs. No global migration or
	// retroactive rewrite of registrations is performed.
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM token_registrations WHERE id<>? AND (token_id=? OR lower(token_address)=lower(?)) UNION ALL SELECT 1 FROM faucet_tokens WHERE id=? OR lower(token_address)=lower(?) UNION ALL SELECT 1 FROM wallet_token_publication_6569 WHERE token_id=? OR lower(token_address)=lower(?))`, reg.ID, reg.TokenID, reg.Address.Hex(), reg.TokenID, reg.Address.Hex(), reg.TokenID, reg.Address.Hex()).Scan(&count); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if count != 0 {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	reg.Status = domain.TokenRegistrationApproved
	reg.Reason = domain.TokenDisableVerifiedOwnerReason
	if ev.Mechanism != "owner()" {
		reg.Reason = domain.TokenDisableVerifiedRoleReason
	}
	reg.UpdatedAt = time.Now().UTC()
	stamp := formatTime(reg.UpdatedAt)
	stage = "sqlite.reverify.registration"
	res, err := tx.ExecContext(ctx, `UPDATE token_registrations SET status=?,reason=?,updated_at=? WHERE id=? AND status='pending'`, string(reg.Status), reg.Reason, stamp, reg.ID)
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return domain.FaucetTokenRegistration{}, domain.ErrOwnerResourceConflict6569
	}
	stage = "sqlite.reverify.token"
	if _, err = tx.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,0,?,'wallet_registration','',?,?)`, reg.TokenID, reg.Symbol, reg.Name, string(reg.Type), reg.Address.Hex(), reg.Decimals, bigString(reg.AmountWei), bigString(reg.DailyBudgetWei), reg.OwnerAddress.Hex(), stamp, stamp); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "sqlite.reverify.publication"
	if _, err = tx.ExecContext(ctx, `INSERT INTO wallet_token_publication_6569 (token_id,owner_address,token_address,listed,curation_status,updated_at) VALUES (?,?,?,1,'provisional',?)`, reg.TokenID, reg.OwnerAddress.Hex(), reg.Address.Hex(), stamp); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "sqlite.reverify.audit"
	detail := fmt.Sprintf("token=%s chain=%d block=%d block_hash=%s contract=%s owner=%s mechanism=%s name=%q symbol=%q decimals=%d verified_at=%s recovery=6571 challenge_id=%s", reg.TokenID, ev.ChainID, ev.Block, ev.BlockHash.Hex(), ev.Contract.Hex(), ev.Owner.Hex(), ev.Mechanism, ev.Name, ev.Symbol, ev.Decimals, ev.VerifiedAt.UTC().Format(time.RFC3339Nano), proof.ID)
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at) VALUES (?,?,?,?,?)`, "token_registration_auto_reverified_6571", reg.OwnerAddress.Hex(), reg.ID, detail, stamp); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	// No unlimited RPC while holding the SQLite writer. A failed final
	// canonical/depth check rolls everything back including the fresh proof.
	stage = "sqlite.reverify.canonical"
	fenceCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	err = chain.RecheckAuthorityCanonicalBeforeCommit4963(fenceCtx, rpc, ev, confirmations)
	cancel()
	if err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if !fresh() {
		return domain.FaucetTokenRegistration{}, errors.New("stale reverify evidence before commit")
	}
	stage = "sqlite.challenge.commit_validation"
	if err = validateConsumedChallengeAtCommit1019(ctx, tx, freshProof); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err = ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err = maybeEnrollLifecycleToken6572(ctx, tx, reg.TokenID); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	stage = "sqlite.reverify.commit"
	if err = tx.Commit(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	return reg, nil
}

package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// CreateFaucetTokenWithAuditKey atomically commits creation, audit and the
// durable response. Replays never create a second token or audit entry.
func (s *Store) CreateFaucetTokenWithAuditKey(ctx context.Context, token domain.FaucetTokenCatalogEntry, actor, key string) (domain.FaucetTokenCatalogEntry, error) {
	if s == nil || s.db == nil || ctx == nil {
		return domain.FaucetTokenCatalogEntry{}, errors.New("token create requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	actor = strings.TrimSpace(actor)
	// The persisted ID is canonical; reject aliases before hashing a durable receipt.
	if token.ID == "" || token.ID != strings.TrimSpace(token.ID) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token creation identifier")
	}
	if actor == "" || !validAdminTokenKey4463(key) {
		return domain.FaucetTokenCatalogEntry{}, errors.New("invalid token create request key or actor")
	}
	hash := tokenCreationFingerprint5989(token, actor)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	defer tx.Rollback()
	var oldHash, result, receiptAt string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,result_json,created_at FROM admin_token_request_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldHash, &result, &receiptAt)
	if err == nil {
		if oldHash != hash {
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenRequestKeyConflict
		}
		var saved domain.FaucetTokenCatalogEntry
		if json.Unmarshal([]byte(result), &saved) != nil || saved.ID != token.ID {
			return domain.FaucetTokenCatalogEntry{}, errors.New("invalid persisted token creation result")
		}
		// The original creation writes both row timestamps and the audit at
		// receipt.created_at. A forged result_json plus a forged token row must
		// not move this immutable lineage while leaving its audit behind.
		if saved.CreatedAt.IsZero() || formatTime(saved.CreatedAt) != receiptAt || !saved.UpdatedAt.Equal(saved.CreatedAt) {
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
		}
		// The request hash is also the immutable creation-policy fingerprint.
		// The stored JSON is not authoritative if an out-of-band writer edits
		// the token row and its cached response in tandem.
		if tokenCreationFingerprint5989(saved, actor) != oldHash {
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
		}
		current, readErr := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at FROM faucet_tokens WHERE id=?`, token.ID))
		if readErr != nil || !reflect.DeepEqual(current, saved) {
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
		}
		auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "token_create", actor, token.ID, "", receiptAt)
		if auditErr != nil {
			return domain.FaucetTokenCatalogEntry{}, auditErr
		}
		if !auditOK {
			return domain.FaucetTokenCatalogEntry{}, ErrAdminTokenReplayStateConflict
		}
		if err := ctx.Err(); err != nil {
			return domain.FaucetTokenCatalogEntry{}, err
		}
		if err := tx.Commit(); err != nil {
			return domain.FaucetTokenCatalogEntry{}, err
		}
		return saved, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	now := time.Now().UTC()
	token.CreatedAt = now
	token.UpdatedAt = now
	_, err = tx.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, strings.TrimSpace(token.ID), strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), token.Decimals, bigString(token.AmountWei), bigString(token.DailyBudgetWei), boolInt(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Source), strings.TrimSpace(token.Metadata), formatTime(now), formatTime(now))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "token_create", actor, token.ID, "", formatTime(now)); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	saved, err := scanFaucetToken(tx.QueryRowContext(ctx, `SELECT id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at FROM faucet_tokens WHERE id=?`, token.ID))
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	encoded, err := json.Marshal(saved)
	if err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_token_request_results(actor,request_key,request_hash,result_json,created_at) VALUES(?,?,?,?,?)`, actor, key, hash, string(encoded), formatTime(now)); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.FaucetTokenCatalogEntry{}, err
	}
	return saved, nil
}

// tokenCreationFingerprint5989 computes the original request's canonical
// immutable policy fingerprint. Server-managed timestamps are excluded.
func tokenCreationFingerprint5989(token domain.FaucetTokenCatalogEntry, actor string) string {
	raw, _ := json.Marshal([]string{"token_create", actor, strings.TrimSpace(token.ID), strings.TrimSpace(token.Symbol), strings.TrimSpace(token.Name), string(token.Type), tokenAddressHex(token.Address), fmt.Sprint(token.Decimals), bigString(token.AmountWei), bigString(token.DailyBudgetWei), fmt.Sprint(token.Enabled), tokenAddressHex(token.OwnerAddress), strings.TrimSpace(token.Source), strings.TrimSpace(token.Metadata)})
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}

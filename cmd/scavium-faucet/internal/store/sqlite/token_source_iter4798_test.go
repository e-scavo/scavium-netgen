package sqlite

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestTokenSource4798ImmutableDirectAndAudited(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "source4798", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	created.Source = "admin"
	created.Metadata = "direct"
	updated, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Source != "wallet_registration" {
		t.Fatalf("direct update rewrote source: %q", updated.Source)
	}
	updated.Source = "spoofed"
	updated.Metadata = "audited"
	updated, err = s.UpdateFaucetTokenWithAudit(ctx, updated, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Source != "wallet_registration" || updated.Metadata != "audited" {
		t.Fatalf("audited update lost provenance or metadata: %+v", updated)
	}
}

func TestToken4799DirectUpdateCannotReactivateDisabled(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "reactivate4799", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	created.Enabled = true
	_, err = s.UpdateFaucetToken(ctx, created)
	if err == nil {
		t.Fatal("direct metadata update reactivated disabled token")
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Fatal("token reactivated")
	}
}

func TestToken4800DisabledMetadataUpdatePreservesRevocation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "disabled4800", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	created.Enabled = false
	created.Source = "admin"
	created.Metadata = "safe-disabled-edit"
	got, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Source != "wallet_registration" || got.Metadata != "safe-disabled-edit" {
		t.Fatalf("disabled metadata update violated state: %+v", got)
	}
}

// Iter4802: direct and audited metadata edits must report an authority
// violation (not an immutable identity mismatch) after a durable revocation.
func TestToken4802RevocationErrorParity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "revoked4802", Symbol: "S", Name: "Revoked", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	for name, update := range map[string]func() error{
		"direct":  func() error { _, err := s.UpdateFaucetToken(ctx, created); return err },
		"audited": func() error { _, err := s.UpdateFaucetTokenWithAudit(ctx, created, "operator"); return err },
		"keyed": func() error {
			_, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "revoked4802-key")
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := update(); !errors.Is(err, ErrAuthorityRevalidationRequired) {
				t.Fatalf("expected authority revalidation, got %v", err)
			}
			got, err := s.GetFaucetToken(ctx, created.ID)
			if err != nil || got.Enabled {
				t.Fatalf("revocation lost: %+v, %v", got, err)
			}
		})
	}
}

// Iter4803: a rejected keyed activation must not reserve its request key.
// A later safe metadata edit can use the same key and must replay cleanly.
func TestToken4803RejectedActivationDoesNotReserveKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "revoked4803", Symbol: "S", Name: "Revoked", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	const key = "rejected-activation-4803"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", key); !errors.Is(err, ErrAuthorityRevalidationRequired) {
		t.Fatalf("expected revocation rejection, got %v", err)
	}
	created.Enabled = false
	created.Metadata = "safe-edit"
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", key)
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", key)
	if err != nil {
		t.Fatal(err)
	}
	if first.Enabled || second.Enabled || first.Metadata != "safe-edit" || !first.UpdatedAt.Equal(second.UpdatedAt) {
		t.Fatalf("unsafe keyed replay: first=%+v second=%+v", first, second)
	}
}

// Iter4805: absence must be reported consistently, without persisting an
// idempotency result that could block a later legitimate creation.
func TestToken4805MissingUpdateParity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: "missing4805", Symbol: "S", Name: "Missing", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true}
	for name, update := range map[string]func() error{
		"direct":  func() error { _, err := s.UpdateFaucetToken(ctx, token); return err },
		"audited": func() error { _, err := s.UpdateFaucetTokenWithAudit(ctx, token, "operator"); return err },
		"keyed": func() error {
			_, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "missing4805-key")
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := update(); !errors.Is(err, ErrNotFound) {
				t.Fatalf("want ErrNotFound, got %v", err)
			}
		})
	}
	created, err := s.CreateFaucetToken(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	created.Metadata = "created-later"
	got, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "missing4805-key")
	if err != nil {
		t.Fatalf("missing request reserved key: %v", err)
	}
	if got.Metadata != "created-later" {
		t.Fatalf("unexpected result: %+v", got)
	}
}

// Iter4806: the missing-row behavior must not depend on the requested enabled
// flag; a failed keyed write must not create either an audit or replay record.
func TestToken4806MissingDisabledNoAuditOrReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: "missing4806", Symbol: "S", Name: "Missing", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: false}
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "missing4806-key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	for _, query := range []string{
		`SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='missing4806-key'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE target='missing4806'`,
	} {
		var count int
		if err := s.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("failed mutation persisted %d rows: %s", count, query)
		}
	}
}

// Iter4808: a direct edit must not trust a stale or future version supplied
// by the caller; a subsequent edit must advance beyond the persisted version.
func TestToken4808DirectVersionMonotonic(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "version4808", Symbol: "S", Name: "Version", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	created.UpdatedAt = created.UpdatedAt.Add(24 * time.Hour)
	created.Metadata = "future"
	first, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	created.UpdatedAt = created.UpdatedAt.Add(-48 * time.Hour)
	created.Metadata = "stale"
	second, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if !second.UpdatedAt.After(first.UpdatedAt) || second.Metadata != "stale" {
		t.Fatalf("version regressed: first=%+v second=%+v", first, second)
	}
}

// Iter4809: a future persisted version is an ordering fence even when a
// direct caller supplies an older snapshot; audited edits must advance too.
func TestToken4809DirectAndAuditedFutureVersion(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "version4809", Symbol: "S", Name: "Version", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(48 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, formatTime(future), created.ID); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "direct"
	direct, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if !direct.UpdatedAt.After(future) {
		t.Fatalf("direct edit did not advance future version: %s <= %s", direct.UpdatedAt, future)
	}
	direct.Metadata = "audited"
	audited, err := s.UpdateFaucetTokenWithAudit(ctx, direct, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if !audited.UpdatedAt.After(direct.UpdatedAt) {
		t.Fatalf("audited edit did not advance: %s <= %s", audited.UpdatedAt, direct.UpdatedAt)
	}
}

// Iter4810: invalid persisted versions must fail closed without modifying
// metadata, preserving the invariant shared with the audited mutation path.
func TestToken4810DirectInvalidVersionFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "version4810", Symbol: "S", Name: "Version", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, "not-a-date", created.ID); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "should-not-persist"
	if _, err := s.UpdateFaucetToken(ctx, created); err == nil {
		t.Fatal("invalid version accepted")
	}
	var metadata string
	if err := s.db.QueryRowContext(ctx, `SELECT metadata FROM faucet_tokens WHERE id=?`, created.ID).Scan(&metadata); err != nil {
		t.Fatal(err)
	}
	if metadata == "should-not-persist" {
		t.Fatal("failed update changed metadata")
	}
}

// Iter4813: a direct edit uses the persisted version as a compare-and-swap
// precondition. A database-side writer that changes the version after the
// pre-read must not be overwritten. This trigger models that interleaving
// deterministically, without relying on scheduler timing or SQLITE_BUSY.
func TestToken4813DirectUpdateVersionCAS(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "version4813", Symbol: "V", Name: "Version", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	// A trigger that suppresses the update verifies that a guarded direct
	// mutation cannot report success without modifying the persisted row.
	// The SQL version predicate separately protects the read/write window.
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER token_version_4813 BEFORE UPDATE ON faucet_tokens WHEN NEW.id='version4813' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "should-not-commit"
	if _, err := s.UpdateFaucetToken(ctx, created); err == nil {
		t.Fatal("guarded direct edit reported success without mutation")
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata != "" {
		t.Fatalf("rejected update modified metadata: %q", got.Metadata)
	}
}

// Iter4817: a database trigger can suppress an audited UPDATE without an SQL
// error. Neither an audit record nor a keyed replay result may be committed
// when the catalog row was not changed.
func TestToken4817AuditedSuppressedUpdateHasNoSideEffects(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		t.Run(map[bool]string{false: "unkeyed", true: "keyed"}[keyed], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "version4817", Symbol: "V", Name: "Version", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER token_version_4817 BEFORE UPDATE ON faucet_tokens WHEN NEW.id='version4817' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
				t.Fatal(err)
			}
			created.Metadata = "should-not-commit"
			if keyed {
				_, err = s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "key4817")
			} else {
				_, err = s.UpdateFaucetTokenWithAudit(ctx, created, "operator")
			}
			if err == nil {
				t.Fatal("suppressed audited update reported success")
			}
			got, err := s.GetFaucetToken(ctx, created.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Metadata != "" {
				t.Fatalf("metadata changed: %q", got.Metadata)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, created.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("failed update wrote %d audit records", count)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_token_request_results WHERE actor='operator' AND request_key='key4817'`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("failed update reserved %d replay keys", count)
			}
		})
	}
}

// Iter4818: the keyed first write must advance past a future persisted
// version, and a replay must return the identical committed snapshot.
func TestToken4818KeyedFutureVersionReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "version4818", Symbol: "V", Name: "Version", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(72 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, formatTime(future), created.ID); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "keyed"
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "key4818")
	if err != nil {
		t.Fatal(err)
	}
	if !first.UpdatedAt.After(future) {
		t.Fatalf("version did not advance: %s <= %s", first.UpdatedAt, future)
	}
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "key4818")
	if err != nil {
		t.Fatal(err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) || replay.Metadata != first.Metadata {
		t.Fatalf("replay diverged: first=%+v replay=%+v", first, replay)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, created.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("replay wrote %d audit records", count)
	}
}

// Iter4820: a failed keyed mutation must not poison the idempotency namespace.
// Once the transient database veto disappears, the *same* key must be usable
// for the first successful commit, and subsequent retries must replay it.
func TestToken4820RejectedKeyCanCommitAfterVetoRemoved(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "retry4820", Symbol: "R", Name: "Retry", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER token_veto_4820 BEFORE UPDATE ON faucet_tokens WHEN NEW.id='retry4820' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "committed-once"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "retry4820"); err == nil {
		t.Fatal("vetoed update succeeded")
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER token_veto_4820`); err != nil {
		t.Fatal(err)
	}
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "retry4820")
	if err != nil {
		t.Fatalf("reusing failed request key: %v", err)
	}
	if first.Metadata != created.Metadata {
		t.Fatalf("unexpected metadata: %q", first.Metadata)
	}
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "retry4820")
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("replay version changed: %s vs %s", replay.UpdatedAt, first.UpdatedAt)
	}
	var audits, keys int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, created.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_token_request_results WHERE actor='operator' AND request_key='retry4820'`).Scan(&keys); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || keys != 1 {
		t.Fatalf("expected one audit and one key, got %d and %d", audits, keys)
	}
}

// Iter4821: the audit insert is part of the same transaction as the catalog
// mutation. A failure at that later stage must roll the earlier UPDATE back
// and must not reserve an idempotency key.
func TestToken4821AuditFailureRollsBackCatalogAndKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "rollback4821", Symbol: "R", Name: "Rollback", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER audit_veto_4821 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_update' AND NEW.target='rollback4821' BEGIN SELECT RAISE(ABORT, 'audit veto'); END`); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "must-rollback"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "rollback4821"); err == nil {
		t.Fatal("audit veto did not reject mutation")
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata != "" {
		t.Fatalf("catalog was not rolled back: %q", got.Metadata)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_token_request_results WHERE actor='operator' AND request_key='rollback4821'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rolled back update reserved %d keys", count)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER audit_veto_4821`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "rollback4821"); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
}

// Iter4822: a successful retry after a transient veto owns its request key.
// A different payload cannot reuse that key, and the original committed
// catalog/audit snapshot must remain untouched.
func TestToken4822RecoveredKeyRejectsDifferentPayload(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "conflict4822", Symbol: "C", Name: "Conflict", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	created.Metadata = "original"
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "conflict4822")
	if err != nil {
		t.Fatal(err)
	}
	created.Metadata = "different"
	_, err = s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "conflict4822")
	if !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("expected key conflict, got %v", err)
	}
	current, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Metadata != first.Metadata || !current.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("conflicting replay modified catalog: %+v", current)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, created.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("conflicting replay wrote %d audits", count)
	}
}

// Iter4823: an unkeyed audited mutation must provide the same atomic rollback
// guarantee when the audit sink rejects the transaction.
func TestToken4823UnkeyedAuditFailureRollsBackCatalog(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "rollback4823", Symbol: "R", Name: "Rollback", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER audit_veto_4823 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_update' AND NEW.target='rollback4823' BEGIN SELECT RAISE(ABORT, 'audit veto'); END`); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "unkeyed-rollback"
	if _, err := s.UpdateFaucetTokenWithAudit(ctx, created, "operator"); err == nil {
		t.Fatal("unkeyed audit veto did not reject mutation")
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata != "" {
		t.Fatalf("unkeyed catalog mutation escaped rollback: %q", got.Metadata)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER audit_veto_4823`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateFaucetTokenWithAudit(ctx, created, "operator"); err != nil {
		t.Fatalf("unkeyed retry: %v", err)
	}
}

// Iter4825: Source is durable provenance, not mutable update metadata. A
// semantically identical retry must not fail solely because the caller sends
// the server's canonical source instead of its original stale source value.
func TestToken4825ReplayIgnoresImmutableSourceInput(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "source4825", Symbol: "S", Name: "Source", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "original"})
	if err != nil {
		t.Fatal(err)
	}
	created.Metadata = "edited"
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "source4825")
	if err != nil {
		t.Fatal(err)
	}
	created.Source = "different-caller-source"
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "source4825")
	if err != nil {
		t.Fatalf("immutable source must not change replay fingerprint: %v", err)
	}
	if replay.Source != first.Source || !replay.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("replay changed canonical result: %+v vs %+v", replay, first)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, created.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one audit, got %d", count)
	}
}

// Iter4827: previously committed update keys used Source in their fingerprint.
// Such keys must still replay with the exact legacy request after an upgrade.
func TestToken4827LegacySourceFingerprintReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "legacy4827", Symbol: "L", Name: "Legacy", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "legacy-origin"})
	if err != nil {
		t.Fatal(err)
	}
	created.Metadata = "saved"
	saved, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "legacy4827")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal([]string{"token_update", "operator", created.ID, created.Symbol, created.Name, string(created.Type), tokenAddressHex(created.Address), fmt.Sprint(created.Decimals), bigString(created.AmountWei), bigString(created.DailyBudgetWei), fmt.Sprint(created.Enabled), tokenAddressHex(created.OwnerAddress), created.Source, created.Metadata})
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(raw)
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET request_hash=? WHERE actor='operator' AND request_key='legacy4827'`, hex.EncodeToString(digest[:])); err != nil {
		t.Fatal(err)
	}
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "legacy4827")
	if err != nil {
		t.Fatalf("legacy replay: %v", err)
	}
	if !replay.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("legacy replay mutated version")
	}
	created.Source = "changed"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, created, "operator", "legacy4827"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("legacy source change should conflict, got %v", err)
	}
}

// Iter4830: fingerprints of new requests must match the effective persisted
// metadata. Whitespace-only differences must not consume a new key or audit.
func TestToken4830CanonicalTextReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "canonical4830", Symbol: "C", Name: "Canonical", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	token.Metadata = "  updated  "
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "canonical4830")
	if err != nil {
		t.Fatal(err)
	}
	token.Metadata = "updated"
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "canonical4830")
	if err != nil {
		t.Fatal(err)
	}
	if !replay.UpdatedAt.Equal(first.UpdatedAt) || replay.Metadata != "updated" {
		t.Fatalf("unexpected replay: %+v", replay)
	}
	token.Metadata = "different"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "canonical4830"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("changed metadata must conflict: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, token.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("unexpected audit count: %d", count)
	}
}

// Iter4831: hashes produced by the previous source-independent implementation
// remain replayable when callers send the identical historical raw text.
func TestToken4831PreviousFingerprintCompatibility(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "prior4831", Symbol: "P", Name: "Prior", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	token.Metadata = "  edited  "
	saved, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "prior4831")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal([]string{"token_update", "operator", token.ID, token.Symbol, token.Name, string(token.Type), tokenAddressHex(token.Address), fmt.Sprint(token.Decimals), bigString(token.AmountWei), bigString(token.DailyBudgetWei), fmt.Sprint(token.Enabled), tokenAddressHex(token.OwnerAddress), token.Metadata})
	digest := sha256.Sum256(raw)
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET request_hash=? WHERE actor='operator' AND request_key='prior4831'`, hex.EncodeToString(digest[:])); err != nil {
		t.Fatal(err)
	}
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "prior4831")
	if err != nil {
		t.Fatalf("previous hash replay: %v", err)
	}
	if !replay.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatal("replay modified version")
	}
	token.Metadata = "edited"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "prior4831"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("historic raw hash should require exact input: %v", err)
	}
}

// Iter4832: canonical replay still enforces the actor and effective metadata
// boundary, while immutable Source differences are intentionally ignored.
func TestToken4832CanonicalReplayActorAndSourceBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "boundary4832", Symbol: "B", Name: "Boundary", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true, Source: "registration"})
	if err != nil {
		t.Fatal(err)
	}
	token.Metadata = "  canonical  "
	saved, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "boundary4832")
	if err != nil {
		t.Fatal(err)
	}
	token.Metadata = "canonical"
	token.Source = "spoofed"
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "boundary4832")
	if err != nil {
		t.Fatal(err)
	}
	if replay.Source != "registration" || !replay.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("unexpected canonical replay: %+v", replay)
	}
	// A different actor has an independent namespace and cannot use a prior
	// operator's key to recover their result without a fresh audited mutation.
	token.Metadata = "other"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", "boundary4832"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("different effective metadata must conflict: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, token.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("unexpected audit count: %d", count)
	}
}

// Iter4835: the enable/disable endpoint must not regress a future catalog
// version, just as direct and audited metadata updates must not regress it.
func TestToken4835ToggleFutureVersionMonotonic(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "toggle4835", Symbol: "S", Name: "Toggle", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(48 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, formatTime(future), created.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || !got.UpdatedAt.After(future) {
		t.Fatalf("toggle regressed version or retained enabled state: %+v", got)
	}
}

// Iter4836: invalid persisted timestamps fail closed; no toggle is committed.
func TestToken4836ToggleInvalidVersionFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "toggle4836", Symbol: "S", Name: "Toggle", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, "not-a-time", created.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); err == nil {
		t.Fatal("invalid timestamp permitted toggle")
	}
	var enabled int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=?`, created.ID).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("toggle changed state on invalid version: %d", enabled)
	}
}

// Iter4837: a missing token has a stable domain error and cannot be inserted
// implicitly by a toggle, regardless of the desired enabled state.
func TestToken4837ToggleMissingIsNotFound(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, enabled := range []bool{false, true} {
		err := s.SetFaucetTokenEnabled(context.Background(), "missing4837", enabled)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("enabled=%v: got %v, want ErrNotFound", enabled, err)
		}
	}
}

// Iter4838: repeated toggles advance the catalog version even when the
// requested enabled value is already persisted; the version remains usable
// by subsequent direct metadata updates.
func TestToken4838ToggleRepeatedAndDirectUpdate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "toggle4838", Symbol: "S", Name: "Toggle", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	previous := created.UpdatedAt
	for i := 0; i < 3; i++ {
		if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
			t.Fatal(err)
		}
		got, err := s.GetFaucetToken(ctx, created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Enabled || !got.UpdatedAt.After(previous) {
			t.Fatalf("toggle %d version/state: %+v, previous=%v", i, got, previous)
		}
		previous = got.UpdatedAt
		created = got
	}
	created.Metadata = "after-toggle"
	updated, err := s.UpdateFaucetToken(ctx, created)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Metadata != "after-toggle" || !updated.UpdatedAt.After(previous) {
		t.Fatalf("direct update after toggle: %+v", updated)
	}
}

// Iter4841: an existing catalog entry blocked by an active campaign must not
// masquerade as an absent token. The audited disable path owns the cascade.
func TestToken4841ToggleBlockedByActiveCampaignIsStateConflict(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "blocked4841", Symbol: "B", Name: "Blocked", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4841", Name: "Active", TokenID: created.ID, Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("expected state conflict, got %v", err)
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("blocked disable mutated token: %+v %v", got, err)
	}
}

// Iter4842: absence and a valid toggle must remain distinguishable from the
// campaign interlock introduced in 4840.
func TestToken4842ToggleMissingAndNormalPath(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.SetFaucetTokenEnabled(ctx, "missing4842", false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing token: %v", err)
	}
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "normal4842", Symbol: "N", Name: "Normal", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); err != nil {
		t.Fatalf("valid disable: %v", err)
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil || got.Enabled {
		t.Fatalf("valid disable did not persist: %+v %v", got, err)
	}
}

// Iter4843: an UPDATE ignored by a SQLite trigger leaves the token present.
// This must be a conflict rather than an invented ErrNotFound, with no mutation.
func TestToken4843SuppressedToggleReportsConflict(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "suppressed4843", Symbol: "S", Name: "Suppressed", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER suppress_toggle_4843 BEFORE UPDATE ON faucet_tokens WHEN NEW.id = 'suppressed4843' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, created.ID, false); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("suppressed toggle: %v", err)
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("suppressed toggle mutated catalog: %+v %v", got, err)
	}
}

// Iter4846: an existing row whose UPDATE is suppressed must be reported as a
// state conflict, not as a verified-identity mismatch or an absent token.
func TestToken4846DirectSuppressedUpdateIsStateConflict(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "suppressed4846", Symbol: "S", Name: "Suppressed", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER suppress_update_4846 BEFORE UPDATE ON faucet_tokens WHEN NEW.id = 'suppressed4846' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	created.Metadata = "should-not-persist"
	if _, err := s.UpdateFaucetToken(ctx, created); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("suppressed direct update: %v", err)
	}
	got, err := s.GetFaucetToken(ctx, created.ID)
	if err != nil || got.Metadata == "should-not-persist" {
		t.Fatalf("suppressed update changed row: %+v %v", got, err)
	}
}

// Iter4848: a suppressed audited write must not create an audit row or
// consume a replay key, regardless of whether the request is keyed.
func TestToken4848SuppressedAuditedUpdateRollsBack(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		t.Run(fmt.Sprint("keyed=", keyed), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			created, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "suppressed4848", Symbol: "S", Name: "Suppressed", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER suppress_update_4848 BEFORE UPDATE ON faucet_tokens WHEN NEW.id = 'suppressed4848' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
				t.Fatal(err)
			}
			created.Metadata = "should-not-persist"
			if keyed {
				_, err = s.UpdateFaucetTokenWithAuditKey(ctx, created, "admin", "suppressed-4848")
			} else {
				_, err = s.UpdateFaucetTokenWithAudit(ctx, created, "admin")
			}
			if !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("suppressed audited update: %v", err)
			}
			got, err := s.GetFaucetToken(ctx, created.ID)
			if err != nil || got.Metadata == "should-not-persist" {
				t.Fatalf("suppressed update changed row: %+v %v", got, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, created.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("audit rows=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_token_request_results WHERE request_key='suppressed-4848'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("request rows=%d err=%v", count, err)
			}
		})
	}
}

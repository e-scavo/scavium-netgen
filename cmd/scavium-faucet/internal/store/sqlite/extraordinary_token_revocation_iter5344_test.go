package sqlite

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"testing"
	"time"
)

func setupExtraordinary5344(t *testing.T) (*Store, ed25519.PublicKey, ed25519.PrivateKey, revocationauthority.Authorization, []byte, time.Time) {
	t.Helper()
	s := openTempStore(t)
	ctx := context.Background()
	at := formatTime(time.Now().UTC().Add(-time.Hour))
	owner := "0x1111111111111111111111111111111111111111"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('extra5344','EX','Extra','erc20','0x2222222222222222222222222222222222222222',18,'1','1',1,'wallet_registration','',?,?,?)`, owner, at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES('reg5344','extra5344','EX','Extra','erc20','0x2222222222222222222222222222222222222222',18,'1','1',?,'approved','verified_owner_onchain','','','',?,?)`, owner, at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('camp5344','Extra campaign','extra5344','public',1,?,?)`, at, at); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "extra5344", ChainID: 31337, ExpectedVersion: at, CurrentAuthority: owner, Actor: "independent-security-officer", Reason: "verified compromise", Nonce: "nonce5344", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	return s, pub, priv, a, ed25519.Sign(priv, digest[:]), now
}

func TestExtraordinaryRevocation5344AtomicCascadeReplay(t *testing.T) {
	s, pub, _, a, sig, now := setupExtraordinary5344(t)
	ctx := context.Background()
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); err != nil {
		t.Fatal(err)
	}
	var token, campaign, nonce, ordinaryAudit, extraAudit int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='extra5344'`).Scan(&token); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='camp5344'`).Scan(&campaign); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_extraordinary_token_revocations WHERE nonce='nonce5344'`).Scan(&nonce); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action='token_disable' AND target='extra5344'`).Scan(&ordinaryAudit); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action='token_disable_extraordinary' AND target='extra5344'`).Scan(&extraAudit); err != nil {
		t.Fatal(err)
	}
	if token != 0 || campaign != 0 || nonce != 1 || ordinaryAudit != 0 || extraAudit != 1 {
		t.Fatalf("token=%d campaign=%d nonce=%d ordinary=%d extraordinary=%d", token, campaign, nonce, ordinaryAudit, extraAudit)
	}
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); !errors.Is(err, ErrExtraordinaryRevocationConflict) {
		t.Fatalf("replay: %v", err)
	}
}

func TestExtraordinaryRevocation5345FailClosedAndRollback(t *testing.T) {
	t.Run("forged-historical-clock", func(t *testing.T) {
		s, pub, _, a, sig, _ := setupExtraordinary5344(t)
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, sig, a.IssuedAt.Add(time.Second).Add(-time.Hour)); !errors.Is(err, revocationauthority.ErrInvalidAuthorization) {
			t.Fatalf("forged time accepted: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("wrong-chain", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 1, pub, a, sig, now); !errors.Is(err, revocationauthority.ErrInvalidAuthorization) {
			t.Fatalf("chain: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("wrong-key", func(t *testing.T) {
		s, _, _, a, sig, now := setupExtraordinary5344(t)
		other, _, _ := ed25519.GenerateKey(rand.Reader)
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, other, a, sig, now); !errors.Is(err, revocationauthority.ErrInvalidSignature) {
			t.Fatalf("key: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("stale-version", func(t *testing.T) {
		s, pub, priv, a, _, now := setupExtraordinary5344(t)
		a.ExpectedVersion = "2030-01-01T00:00:00Z"
		digest, _ := revocationauthority.Digest(a)
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, ed25519.Sign(priv, digest[:]), now); !errors.Is(err, revocationauthority.ErrInvalidAuthorization) {
			t.Fatalf("version: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("audit-failure-rollback", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		if _, err := s.db.Exec(`CREATE TRIGGER reject_extra5345 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_disable_extraordinary' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
			t.Fatal(err)
		}
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, sig, now); err == nil {
			t.Fatal("audit failure was ignored")
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("nonce-ledger-failure-rollback", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		if _, err := s.db.Exec(`CREATE TRIGGER reject_nonce5345 BEFORE INSERT ON admin_extraordinary_token_revocations BEGIN SELECT RAISE(ABORT,'nonce unavailable'); END`); err != nil {
			t.Fatal(err)
		}
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, sig, now); err == nil {
			t.Fatal("nonce failure was ignored")
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
}

func assertNoExtraordinaryWrites5345(t *testing.T, s *Store) {
	t.Helper()
	var enabled, active, nonce, audits int
	for _, tc := range []struct {
		q string
		p *int
	}{{`SELECT enabled FROM faucet_tokens WHERE id='extra5344'`, &enabled}, {`SELECT enabled FROM campaigns WHERE id='camp5344'`, &active}, {`SELECT COUNT(*) FROM admin_extraordinary_token_revocations`, &nonce}, {`SELECT COUNT(*) FROM admin_audit_logs WHERE target='extra5344'`, &audits}} {
		if err := s.db.QueryRow(tc.q).Scan(tc.p); err != nil {
			t.Fatal(err)
		}
	}
	if enabled != 1 || active != 1 || nonce != 0 || audits != 0 {
		t.Fatalf("rollback: token=%d campaign=%d nonce=%d audits=%d", enabled, active, nonce, audits)
	}
}

func TestExtraordinaryRevocation5346IdentityAndReopen(t *testing.T) {
	ctx := context.Background()
	t.Run("different-verified-owner", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		if _, err := s.db.ExecContext(ctx, `UPDATE token_registrations SET owner_address='0x3333333333333333333333333333333333333333' WHERE token_id=?`, a.TokenID); err != nil {
			t.Fatal(err)
		}
		if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); !errors.Is(err, ErrExtraordinaryRevocationConflict) {
			t.Fatalf("owner substitution accepted: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("different-contract-address", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		if _, err := s.db.ExecContext(ctx, `UPDATE token_registrations SET token_address='0x4444444444444444444444444444444444444444' WHERE token_id=?`, a.TokenID); err != nil {
			t.Fatal(err)
		}
		if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); !errors.Is(err, ErrExtraordinaryRevocationConflict) {
			t.Fatalf("contract substitution accepted: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
	t.Run("reopen-durable-nonce", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		var seq int
		var label, path string
		if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &label, &path); err != nil {
			t.Fatal(err)
		}
		if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); err != nil {
			t.Fatal(err)
		}
		reopened, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer reopened.Close()
		var n int
		if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_extraordinary_token_revocations WHERE nonce=?`, a.Nonce).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("lost committed nonce: %d", n)
		}
		if err := reopened.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); !errors.Is(err, ErrExtraordinaryRevocationConflict) {
			t.Fatalf("reopen replay: %v", err)
		}
	})
}

func TestExtraordinaryRevocation5347ReceiptImmutabilityAndConcurrentReplay(t *testing.T) {
	s, pub, _, a, sig, now := setupExtraordinary5344(t)
	ctx := context.Background()
	var seq int
	var label, path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &label, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	start := make(chan struct{})
	responses := make(chan error, 2)
	for _, store := range []*Store{s, second} {
		go func(st *Store) {
			<-start
			responses <- st.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now)
		}(store)
	}
	close(start)
	e1, e2 := <-responses, <-responses
	if (e1 == nil) == (e2 == nil) {
		t.Fatalf("expected exactly one commit, got %v and %v", e1, e2)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_extraordinary_token_revocations WHERE nonce=?`, a.Nonce).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("nonce consumed %d times", count)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_extraordinary_token_revocations SET actor='forged' WHERE nonce=?`, a.Nonce); err == nil {
		t.Fatal("durable receipt could be overwritten")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM admin_extraordinary_token_revocations WHERE nonce=?`, a.Nonce); err == nil {
		t.Fatal("durable receipt could be deleted")
	}
}

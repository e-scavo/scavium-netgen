package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestPolicy5931KeyedReplayRequiresAudit(t *testing.T) {
	for _, clear := range []bool{false, true} {
		for _, tamper := range []string{"deleted", "wrong_actor", "wrong_action", "wrong_time"} {
			name := tamper
			if clear {
				name = "clear_" + name
			} else {
				name = "set_" + name
			}
			t.Run(name, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				policy := domain.RuntimePolicy{CooldownSeconds: 44}
				if clear {
					if err := s.SetRuntimePolicy(ctx, policy); err != nil {
						t.Fatal(err)
					}
				}
				summary := func(domain.RuntimePolicy) string { return "previous" }
				call := func() error {
					return s.AdminRuntimePolicyWithAuditKey(ctx, clear, policy, "operator", "policy5931", summary)
				}
				if err := call(); err != nil {
					t.Fatalf("create receipt: %v", err)
				}
				if err := call(); err != nil {
					t.Fatalf("valid replay: %v", err)
				}
				action := "set_runtime_policy"
				if clear {
					action = "clear_runtime_policy"
				}
				var q string
				switch tamper {
				case "deleted":
					q = `DELETE FROM admin_audit_logs WHERE action='` + action + `'`
				case "wrong_actor":
					q = `UPDATE admin_audit_logs SET actor='other' WHERE action='` + action + `'`
				case "wrong_action":
					q = `UPDATE admin_audit_logs SET action='other' WHERE action='` + action + `'`
				case "wrong_time":
					q = `UPDATE admin_audit_logs SET created_at='2001-01-01T00:00:00Z' WHERE action='` + action + `'`
				}
				if _, err := s.db.ExecContext(ctx, q); err != nil {
					t.Fatal(err)
				}
				if err := call(); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
					t.Fatalf("tampered audit replay must conflict, got %v", err)
				}
			})
		}
	}
}

func TestPolicy5932KeyedReplayRejectsSilentRowDrift(t *testing.T) {
	for _, clear := range []bool{false, true} {
		t.Run(map[bool]string{true: "clear", false: "set"}[clear], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			policy := domain.RuntimePolicy{CooldownSeconds: 42, RateLimitIPPerHour: 10}
			if clear {
				if err := s.SetRuntimePolicy(ctx, policy); err != nil {
					t.Fatal(err)
				}
			}
			summary := func(domain.RuntimePolicy) string { return "changed" }
			call := func() error {
				return s.AdminRuntimePolicyWithAuditKey(ctx, clear, policy, "operator", "policy5932", summary)
			}
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatal(err)
			}
			var err error
			if clear {
				_, err = s.db.ExecContext(ctx, `INSERT INTO runtime_policy(key,value,updated_at) VALUES('cooldown_seconds','89','2001-01-01T00:00:00Z')`)
			} else {
				_, err = s.db.ExecContext(ctx, `UPDATE runtime_policy SET value='89' WHERE key='cooldown_seconds'`)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := call(); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
				t.Fatalf("silent policy drift must conflict, got %v", err)
			}
		})
	}
}

func TestPolicy5934NewReceiptsBindAuditDetailAndTimestamp(t *testing.T) {
	for _, tamper := range []string{"detail", "near_timestamp"} {
		t.Run(tamper, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			p := domain.RuntimePolicy{CooldownSeconds: 33}
			call := func() error {
				return s.AdminRuntimePolicyWithAuditKey(ctx, false, p, "operator", "policy5934", func(domain.RuntimePolicy) string { return "initial" })
			}
			if err := call(); err != nil {
				t.Fatal(err)
			}
			var err error
			switch tamper {
			case "detail":
				_, err = s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='replaced' WHERE action='set_runtime_policy'`)
			case "near_timestamp":
				// A timestamp shift within the legacy compatibility window must
				// never be accepted for a new receipt with bound audit evidence.
				var original string
				if err = s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='set_runtime_policy'`).Scan(&original); err != nil {
					t.Fatal(err)
				}
				at, parseErr := parseTime(original)
				if parseErr != nil {
					t.Fatal(parseErr)
				}
				_, err = s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET created_at=? WHERE action='set_runtime_policy'`, formatTime(at.Add(-50*time.Millisecond)))
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := call(); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
				t.Fatalf("audit evidence drift should conflict, got %v", err)
			}
		})
	}
}

func TestPolicy5935LegacyReceiptReopenAndAuditRepair(t *testing.T) {
	ctx := context.Background()
	db := filepath.Join(t.TempDir(), "legacy-policy.db")
	s, err := openFreshDurableTestStore6569_6(t, db)
	if err != nil {
		t.Fatal(err)
	}
	p := domain.RuntimePolicy{CooldownSeconds: 33}
	call := func(st *Store) error {
		return st.AdminRuntimePolicyWithAuditKey(ctx, false, p, "operator", "legacy5935", func(domain.RuntimePolicy) string { return "old" })
	}
	if err := call(s); err != nil {
		t.Fatal(err)
	}
	var receipt string
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_runtime_policy_request_results WHERE request_key='legacy5935'`).Scan(&receipt); err != nil {
		t.Fatal(err)
	}
	at, err := parseTime(receipt)
	if err != nil {
		t.Fatal(err)
	}
	var receiptGuard string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name='admin_policy_receipt_no_update'`).Scan(&receiptGuard); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_policy_receipt_no_update`); err != nil {
		t.Fatal(err)
	}
	// Emulate pre-5934 receipts (bare payload digest and separate receipt clock),
	// without modifying the original immutable audit event.
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_runtime_policy_request_results SET payload_digest=substr(payload_digest,1,64),created_at=? WHERE request_key='legacy5935'`, formatTime(at.Add(50*time.Millisecond))); err != nil {
		t.Fatal(err)
	}
	// Keep the security schema intact across Open. Only the historical row
	// representation is under test; the current guard must protect it too.
	if _, err := s.db.ExecContext(ctx, receiptGuard); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := call(s); err != nil {
		t.Fatalf("legacy durable replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET actor='tampered' WHERE action='set_runtime_policy'`); err != nil {
		t.Fatal(err)
	}
	if err := call(s); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
		t.Fatalf("legacy tampered audit: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET actor='operator' WHERE action='set_runtime_policy'`); err != nil {
		t.Fatal(err)
	}
	if err := call(s); err != nil {
		t.Fatalf("legacy repaired audit: %v", err)
	}
}

func TestPolicy5936BudgetAndUnknownRowReplayDrift(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	p := domain.RuntimePolicy{CooldownSeconds: 1, DailyBudgetWei: big.NewInt(100), TokenDailyBudgetWei: map[string]*big.Int{"token5936": big.NewInt(200)}}
	call := func() error {
		return s.AdminRuntimePolicyWithAuditKey(ctx, false, p, "operator", "policy5936", func(domain.RuntimePolicy) string { return "old" })
	}
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatal(err)
	}
	// A raw legacy writer changes an override without creating a policy audit.
	if _, err := s.db.ExecContext(ctx, `UPDATE runtime_policy SET value='201' WHERE key=?`, runtimePolicyTokenBudgetPrefix+"token5936"); err != nil {
		t.Fatal(err)
	}
	if err := call(); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
		t.Fatalf("budget changed: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE runtime_policy SET value='200' WHERE key=?`, runtimePolicyTokenBudgetPrefix+"token5936"); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatalf("budget repaired: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO runtime_policy(key,value,updated_at) VALUES('unknown5936','a','2020-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := call(); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
		t.Fatalf("unexpected extra row: %v", err)
	}
}

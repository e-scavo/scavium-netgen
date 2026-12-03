package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// policyAuditFingerprint5934 binds the whole original audit evidence to a new
// immutable policy receipt. Legacy receipts predate this optional suffix.
func policyAuditFingerprint5934(operation, actor, detail, timestamp string) string {
	raw, _ := json.Marshal([]string{operation, actor, "policy", detail, timestamp})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// policyReceiptAuditCurrent5933 verifies durable audit evidence without
// changing existing receipt hashes. New receipts share a timestamp with their
// audit. Historical receipts used separate time.Now calls; for those, accept
// only an unambiguous original event in a narrow interval before the receipt.
// A historical event that cannot be identified uniquely fails closed.
func policyReceiptAuditCurrent5933(ctx context.Context, tx *sql.Tx, operation, actor, receiptAt, boundFingerprint string) (bool, error) {
	receiptTime, err := parseTime(receiptAt)
	if err != nil || formatTime(receiptTime) != receiptAt {
		return false, nil
	}
	if boundFingerprint != "" {
		rows, err := tx.QueryContext(ctx, `SELECT actor, detail FROM admin_audit_logs WHERE action=? AND target='policy' AND created_at=?`, operation, receiptAt)
		if err != nil {
			return false, err
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			var auditActor, detail string
			if err := rows.Scan(&auditActor, &detail); err != nil {
				return false, err
			}
			count++
			if auditActor != actor || policyAuditFingerprint5934(operation, auditActor, detail, receiptAt) != boundFingerprint {
				return false, nil
			}
		}
		if err := rows.Err(); err != nil {
			return false, err
		}
		return count == 1, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT actor, created_at FROM admin_audit_logs WHERE target='policy' AND action=? AND created_at>=? AND created_at<=?`, operation, formatTime(receiptTime.Add(-2*time.Second)), receiptAt)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	countExact, countLegacy := 0, 0
	for rows.Next() {
		var auditActor, auditAt string
		if err := rows.Scan(&auditActor, &auditAt); err != nil {
			return false, err
		}
		parsed, parseErr := parseTime(auditAt)
		if parseErr != nil || auditActor != actor || parsed.After(receiptTime) || parsed.Before(receiptTime.Add(-2*time.Second)) {
			return false, nil
		}
		if auditAt == receiptAt {
			countExact++
		} else {
			countLegacy++
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if countExact > 0 {
		return countExact == 1, nil
	}
	return countLegacy == 1, nil
}

// policyReceiptStateCurrent5933 checks rows, not just the audit-driven revision
// counter. Direct/legacy writes to runtime_policy need not advance that counter.
func policyReceiptStateCurrent5933(ctx context.Context, tx *sql.Tx, clear bool, wanted domain.RuntimePolicy) (bool, error) {
	expected := make(map[string]string)
	if !clear {
		if wanted.CooldownSeconds > 0 {
			expected[runtimePolicyCooldownSeconds] = strconv.Itoa(wanted.CooldownSeconds)
		}
		if wanted.RateLimitIPPerHour > 0 {
			expected[runtimePolicyRateLimitIPPerHour] = strconv.Itoa(wanted.RateLimitIPPerHour)
		}
		if wanted.RateLimitAddrPerDay > 0 {
			expected[runtimePolicyRateLimitAddrPerDay] = strconv.Itoa(wanted.RateLimitAddrPerDay)
		}
		if wanted.DailyBudgetWei != nil {
			expected[runtimePolicyDailyBudgetWei] = wanted.DailyBudgetWei.String()
		}
		for tokenID, budget := range wanted.TokenDailyBudgetWei {
			if budget != nil {
				expected[runtimePolicyTokenBudgetPrefix+tokenID] = budget.String()
			}
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT key,value FROM runtime_policy`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return false, err
		}
		want, ok := expected[key]
		if !ok || strings.TrimSpace(value) != want {
			return false, nil
		}
		seen++
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return seen == len(expected), nil
}

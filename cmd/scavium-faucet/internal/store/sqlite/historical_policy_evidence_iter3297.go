package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// HistoricalPolicyEvidence3297 separates immutable request-time economic facts
// from policy provenance that legacy schemas never captured. A contemporary
// campaign row is deliberately NOT used to reconstruct an old approval policy:
// campaigns can change after the request was accepted.
type HistoricalPolicyEvidence3297 struct {
	ClaimID            string
	Address            string
	AmountWei          string
	TokenID            string
	TokenType          string
	TokenAddress       string
	CampaignID         string
	ReservationVersion int64
	// PolicyProvenanceAvailable is false for historical v0 requests. It must
	// never be inferred from a current campaign or runtime policy record.
	PolicyProvenanceAvailable bool
	// Captured at approval only for claims created after migration 034.
	CampaignScope     string
	CampaignTokenID   string
	DailyBudgetWei    *string
	CampaignBudgetWei *string
	EligibilityBranch string
	CampaignStartsAt  *string
	CampaignEndsAt    *string
	// The accounting window and wallet-proof branch actually used by the
	// approval transaction. These fields are absent on historical v0 claims.
	BudgetWindowStart       *string
	BudgetWindowEnd         *string
	WalletChallengeVerified bool
	// Exact enforcement branches executed by the approval writer. Historical
	// claims without a snapshot must not be interpreted as having passed them.
	DailyBudgetEnforced          bool
	CampaignBudgetEnforced       bool
	InvitationRedeemed           bool
	EnforcementBranchesAvailable bool
	// Prior usage is a transaction-time measurement, not a reconstruction.
	DailyUsedBeforeWei     *string
	CampaignUsedBeforeWei  *string
	UsageEvidenceAvailable bool
	// Exact status filters used by the approval-time budget queries.
	// ApprovalWriterKind distinguishes the policy-enforcing transaction from
	// older/direct insertion paths. An absent snapshot is not proof of policy.
	ApprovedAtOriginal        string
	ApprovalWriterKind        string
	CountedStatusesAtApproval string
	StatusEvidenceAvailable   bool
}

// InspectHistoricalPolicyEvidence3297 reads persisted economic identity from
// one SQLite snapshot. It fails closed for missing requests and never silently
// substitutes current campaign configuration for missing historical evidence.
func (s *Store) InspectHistoricalPolicyEvidence3297(ctx context.Context, claimID string) (out HistoricalPolicyEvidence3297, err error) {
	if s == nil || s.db == nil {
		return out, errors.New("historical evidence requires sqlite store")
	}
	if claimID == "" {
		return out, errors.New("historical evidence requires claim id")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return out, fmt.Errorf("begin historical evidence snapshot: %w", err)
	}
	defer tx.Rollback()
	var persistedDecimals int
	err = tx.QueryRowContext(ctx, `SELECT id,address,amount_wei,token_id,token_type,token_address,token_decimals,campaign_id,signed_payout_reservation_version FROM requests WHERE id=?`, claimID).Scan(&out.ClaimID, &out.Address, &out.AmountWei, &out.TokenID, &out.TokenType, &out.TokenAddress, &persistedDecimals, &out.CampaignID, &out.ReservationVersion)
	if err != nil {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("read historical evidence: %w", err)
	}
	// Iter5520/PX1.3: economic identity is authoritative even for historical
	// requests lacking an approval-policy snapshot. Never display invalid or
	// normalized wei as authentic historical evidence. Do not infer policy.
	if out.AmountWei == "" || out.AmountWei == "0" || out.AmountWei[0] == '0' {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical request amount")
	}
	for _, digit := range out.AmountWei {
		if digit < '0' || digit > '9' {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical request amount")
		}
	}
	// Iter5521/PX1.3: never present a malformed request-time recipient as
	// authentic historical payout evidence. No current campaign or wallet
	// configuration is consulted to reconstruct this immutable identity.
	if !common.IsHexAddress(out.Address) {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical request recipient")
	}
	// Iter5522/PX1.3: explicit but unsupported token kinds cannot be
	// represented as authentic sender-compatible evidence. Some pre-migration
	// requests have an *absent* token_type; preserve that historical unknown
	// rather than inventing the current default asset kind.
	if out.TokenType != "" && !domain.IsValidTokenType(domain.TokenType(out.TokenType)) {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical request token type")
	}
	// Iter5526/PX1.3: an explicitly ERC20 historical payment must carry
	// a usable contract identity. Empty/zero/malformed contracts cannot be
	// authenticated from today's mutable token catalog. Preserve an empty
	// contract for native/unknown pre-migration records.
	if out.TokenType == string(domain.TokenTypeERC20) &&
		(!common.IsHexAddress(out.TokenAddress) || common.HexToAddress(out.TokenAddress) == (common.Address{})) {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical ERC20 contract address")
	}
	// Iter5527/PX1.3: reject a damaged persisted unit field rather than
	// silently clamping to uint8. Do not expose it as independently proven
	// original decimals: migration 004 supplied a default 18 to older rows.
	if persistedDecimals < 0 || persistedDecimals > 255 {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical token decimals")
	}
	// Iter5529/PX1.3: an explicitly native request must not claim a
	// contract-based payout. Old rows may represent the absence of a contract
	// as an empty string or as the all-zero EVM address.
	if out.TokenType == string(domain.TokenTypeNative) && out.TokenAddress != "" &&
		(!common.IsHexAddress(out.TokenAddress) || common.HexToAddress(out.TokenAddress) != (common.Address{})) {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("contradictory historical native token contract")
	}
	// No legacy row is backfilled. A new snapshot is captured in the same
	// transaction as the claim; never consult mutable policy to fill gaps.
	var daily, campaign, starts, ends, windowStart, windowEnd, dailyUsed, campaignUsed, countedStatuses sql.NullString
	var snapshotCampaignID string
	var approvedAt string
	var walletVerified, dailyEnforced, campaignEnforced, invitationRedeemed, enforcementVersion, usageVersion, statusVersion int64
	err = tx.QueryRowContext(ctx, `SELECT campaign_id, approved_at, campaign_scope, campaign_token_id, daily_budget_wei, campaign_budget_wei, eligibility_branch_3304, campaign_starts_at_3304, campaign_ends_at_3304,
		budget_window_start_3309, budget_window_end_3309, wallet_challenge_verified_3309,
		daily_budget_enforced_3313, campaign_budget_enforced_3313, invitation_redeemed_3313, enforcement_evidence_version_3313, daily_used_before_3318, campaign_used_before_3318, usage_evidence_version_3318, counted_statuses_json_3320, status_evidence_version_3320
		FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, claimID).
		Scan(&snapshotCampaignID, &approvedAt, &out.CampaignScope, &out.CampaignTokenID, &daily, &campaign, &out.EligibilityBranch, &starts, &ends, &windowStart, &windowEnd, &walletVerified, &dailyEnforced, &campaignEnforced, &invitationRedeemed, &enforcementVersion, &dailyUsed, &campaignUsed, &usageVersion, &countedStatuses, &statusVersion)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("read approval policy snapshot: %w", err)
	}
	if err == nil {
		// Iter3343: an approval snapshot exists, but its campaign identity
		// disagrees with the immutable request identity. Never downgrade
		// this contradiction into a legacy claim with no provenance.
		if snapshotCampaignID != out.CampaignID {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval snapshot campaign identity mismatch")
		}
		// The approval timestamp is part of the immutable evidence. Reject corrupt
		// or non-UTC timestamps rather than assigning a fictitious approval time.
		approvalTime, timeErr := time.Parse(time.RFC3339Nano, approvedAt)
		if timeErr != nil || approvalTime.Location() != time.UTC || approvedAt != approvalTime.UTC().Format(time.RFC3339Nano) {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval timestamp")
		}
		// Iter3348: approval accounting windows are immutable decision inputs.
		// Reject malformed or reversed windows instead of displaying them as
		// trustworthy historical provenance. Legacy snapshots may omit both.
		if windowStart.Valid != windowEnd.Valid {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("incomplete persisted approval budget window")
		}
		if windowStart.Valid {
			start, startErr := time.Parse(time.RFC3339Nano, windowStart.String)
			end, endErr := time.Parse(time.RFC3339Nano, windowEnd.String)
			if startErr != nil || endErr != nil ||
				start.Location() != time.UTC || end.Location() != time.UTC ||
				windowStart.String != start.UTC().Format(time.RFC3339Nano) ||
				windowEnd.String != end.UTC().Format(time.RFC3339Nano) || !start.Before(end) {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval budget window")
			}
			// Iter3433: the transactional writer records the accounting window
			// containing the approval instant. A syntactically valid but shifted
			// interval cannot be the window used for this budget decision.
			// Keep the end exclusive, matching the underlying budget query.
			if approvalTime.Before(start) || !approvalTime.Before(end) {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval outside persisted accounting window")
			}
		}
		// Iter3351: the campaign eligibility window is historical policy evidence,
		// not a display-only hint. A corrupted timestamp or inverted interval
		// must not be presented as an authentic approval-time policy.
		var campaignStart, campaignEnd time.Time
		for _, field := range []struct {
			name  string
			value sql.NullString
			dest  *time.Time
		}{
			{"start", starts, &campaignStart}, {"end", ends, &campaignEnd},
		} {
			if !field.value.Valid {
				continue
			}
			parsed, parseErr := time.Parse(time.RFC3339Nano, field.value.String)
			if parseErr != nil || parsed.Location() != time.UTC || field.value.String != parsed.UTC().Format(time.RFC3339Nano) {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted campaign %s timestamp", field.name)
			}
			*field.dest = parsed
		}
		if starts.Valid && ends.Valid && !campaignStart.Before(campaignEnd) {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted campaign eligibility window")
		}
		// Iter3426: eligibility provenance is a decision, not an arbitrary label.
		// Validate it against the immutable campaign identity and approval time.
		// Do not reconstruct these facts from mutable campaigns after approval.
		if snapshotCampaignID == "" {
			if out.EligibilityBranch != "none" || out.CampaignScope != "" || out.CampaignTokenID != "" || starts.Valid || ends.Valid {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval eligibility evidence without campaign")
			}
		} else {
			switch out.EligibilityBranch {
			case "public", "invite", "allowlist":
			default:
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid approval eligibility branch")
			}
			if out.CampaignScope != out.EligibilityBranch {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval eligibility scope mismatch")
			}
			if out.CampaignTokenID != "" && out.CampaignTokenID != out.TokenID {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval campaign token mismatch")
			}
			if starts.Valid && approvalTime.Before(campaignStart) || ends.Valid && !approvalTime.Before(campaignEnd) {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval outside persisted campaign eligibility window")
			}
		}
		out.ApprovedAtOriginal = approvedAt
		// A damaged snapshot must not turn non-boolean SQLite integers into
		// apparently valid approval decisions. Reject instead of coercing.
		// Iter3435: wallet proof is a persisted boolean decision as well. A
		// corrupted non-boolean value must not silently become "unverified".
		for _, value := range []int64{walletVerified, dailyEnforced, campaignEnforced, invitationRedeemed} {
			if value != 0 && value != 1 {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval boolean")
			}
		}
		// Unknown evidence versions are not equivalent to absent historical
		// evidence. Refuse them rather than silently downgrading the claim.
		if (enforcementVersion != 0 && enforcementVersion != 1) || (usageVersion != 0 && usageVersion != 1) || (statusVersion != 0 && statusVersion != 1) {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("unsupported persisted approval evidence version")
		}
		// Iter3340: evidence versions must agree with the persisted payload.
		// A legacy v0 snapshot has no authority to claim a status filter or
		// consumption measurement, even if a damaged database contains values.
		// Conversely, v1 status evidence requires a concrete JSON array.
		if (statusVersion == 0 && countedStatuses.Valid) ||
			(usageVersion == 0 && (dailyUsed.Valid || campaignUsed.Valid)) ||
			(enforcementVersion == 0 && (dailyEnforced != 0 || campaignEnforced != 0 || invitationRedeemed != 0)) {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval evidence payload/version mismatch")
		}
		// Iter3344: monetary evidence must be canonical, non-negative integer wei.
		// SQLite TEXT affinity cannot enforce this for damaged/restored databases.
		// Never expose a malformed value as trustworthy approval provenance.
		for _, field := range []struct {
			name  string
			value sql.NullString
		}{
			{"daily budget", daily}, {"campaign budget", campaign},
			{"daily used", dailyUsed}, {"campaign used", campaignUsed},
		} {
			if !field.value.Valid {
				continue
			}
			v := field.value.String
			if v == "" || (len(v) > 1 && v[0] == '0') {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval %s wei", field.name)
			}
			for _, ch := range v {
				if ch < '0' || ch > '9' {
					return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval %s wei", field.name)
				}
			}
			if _, ok := new(big.Int).SetString(v, 10); !ok {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval %s wei", field.name)
			}
		}
		// Iter3353: an enforcement decision is only credible when its immutable
		// budget and usage inputs agree with the recorded branch. A damaged
		// snapshot must not claim a budget check ran without its budget value.
		// Iter3461: a version-one snapshot without a campaign must not
		// contain campaign budget or usage evidence. The transactional writer
		// discards irrelevant campaign limits before recording provenance.
		if enforcementVersion == 1 && snapshotCampaignID == "" && (campaign.Valid || campaignUsed.Valid) {
			return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval campaign accounting evidence without campaign")
		}
		if enforcementVersion == 1 {
			// Iter3431: the transactional approval writer always persists its
			// accounting window together with v1 enforcement evidence. Missing
			// endpoints indicate a damaged snapshot, not an unrestricted day.
			// Version-zero legacy rows remain compatible with absent windows.
			if !windowStart.Valid || !windowEnd.Valid {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("missing approval accounting window for enforcement evidence")
			}
			// Iter3428: the transactional writer redeems an invitation exactly
			// for invite-scoped campaigns. A persisted decision claiming an
			// invitation on public/allowlist (or omitting it on invite) cannot
			// be genuine approval-time evidence. Historical version-zero rows
			// remain unasserted rather than being reconstructed.
			if snapshotCampaignID != "" && (invitationRedeemed == 1) != (out.EligibilityBranch == "invite") {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval invitation/eligibility evidence mismatch")
			}
			dailyPositive := daily.Valid && daily.String != "0"
			campaignPositive := snapshotCampaignID != "" && campaign.Valid && campaign.String != "0"
			if (dailyEnforced == 1) != dailyPositive || (campaignEnforced == 1) != campaignPositive ||
				(invitationRedeemed == 1 && snapshotCampaignID == "") {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval enforcement/budget evidence mismatch")
			}
			if usageVersion == 1 && ((dailyEnforced == 1) != dailyUsed.Valid || (campaignEnforced == 1) != campaignUsed.Valid) {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("approval enforcement/usage evidence mismatch")
			}
		}
		// Iter3429: an approval-time budget decision must be arithmetically
		// possible using the immutable request amount and the usage measured
		// before insertion. A corrupted snapshot that reports a passing branch
		// despite exceeding the persisted limit is not authentic evidence.
		// This applies only to version-one usage evidence: historical snapshots
		// without measurements cannot be retroactively reconstructed.
		if enforcementVersion == 1 && usageVersion == 1 {
			amount, ok := new(big.Int).SetString(out.AmountWei, 10)
			if !ok || amount.Sign() < 0 {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid historical request amount for approval evidence")
			}
			for _, check := range []struct {
				name        string
				enforced    int64
				limit, used sql.NullString
			}{
				{"daily", dailyEnforced, daily, dailyUsed},
				{"campaign", campaignEnforced, campaign, campaignUsed},
			} {
				if check.enforced != 1 {
					continue
				}
				limit, limitOK := new(big.Int).SetString(check.limit.String, 10)
				used, usedOK := new(big.Int).SetString(check.used.String, 10)
				if !limitOK || !usedOK || limit.Sign() < 0 || used.Sign() < 0 || new(big.Int).Add(used, amount).Cmp(limit) > 0 {
					return HistoricalPolicyEvidence3297{}, fmt.Errorf("persisted %s approval exceeds budget", check.name)
				}
			}
		}
		out.PolicyProvenanceAvailable = true
		out.ApprovalWriterKind = "budget_transaction"
		out.StatusEvidenceAvailable = statusVersion == 1
		if out.StatusEvidenceAvailable {
			if !countedStatuses.Valid || !json.Valid([]byte(countedStatuses.String)) {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid persisted approval status evidence")
			}
			var parsed []string
			if err := json.Unmarshal([]byte(countedStatuses.String), &parsed); err != nil {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("decode approval status evidence: %w", err)
			}
			// JSON validity alone is insufficient: a scalar, null, empty string,
			// or repeated status would misrepresent the actual budget filter.
			// An empty array is valid: the caller may explicitly count no statuses.
			if parsed == nil && (len(strings.TrimSpace(countedStatuses.String)) < 2 || strings.TrimSpace(countedStatuses.String)[0] != '[') {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid approval status array")
			}
			seen := make(map[string]bool, len(parsed))
			for _, status := range parsed {
				if !domain.IsValidClaimStatus(domain.ClaimStatus(status)) || seen[status] {
					return HistoricalPolicyEvidence3297{}, fmt.Errorf("invalid or duplicate approval status")
				}
				seen[status] = true
			}
			// Iter3436: the writer stores json.Marshal(statuses), not an
			// arbitrary JSON representation. Noncanonical encodings may be
			// damaged or manually replaced historical evidence.
			canonical, marshalErr := json.Marshal(parsed)
			if marshalErr != nil || string(canonical) != countedStatuses.String {
				return HistoricalPolicyEvidence3297{}, fmt.Errorf("noncanonical persisted approval status evidence")
			}
			out.CountedStatusesAtApproval = countedStatuses.String
		}
		out.UsageEvidenceAvailable = usageVersion == 1
		if out.UsageEvidenceAvailable {
			if dailyUsed.Valid {
				v := dailyUsed.String
				out.DailyUsedBeforeWei = &v
			}
			if campaignUsed.Valid {
				v := campaignUsed.String
				out.CampaignUsedBeforeWei = &v
			}
		}
		out.WalletChallengeVerified = walletVerified == 1
		out.EnforcementBranchesAvailable = enforcementVersion == 1
		if out.EnforcementBranchesAvailable {
			out.DailyBudgetEnforced = dailyEnforced == 1
			out.CampaignBudgetEnforced = campaignEnforced == 1
			out.InvitationRedeemed = invitationRedeemed == 1
		}
		if windowStart.Valid {
			v := windowStart.String
			out.BudgetWindowStart = &v
		}
		if windowEnd.Valid {
			v := windowEnd.String
			out.BudgetWindowEnd = &v
		}
		if daily.Valid {
			v := daily.String
			out.DailyBudgetWei = &v
		}
		if campaign.Valid {
			v := campaign.String
			out.CampaignBudgetWei = &v
		}
		if starts.Valid {
			v := starts.String
			out.CampaignStartsAt = &v
		}
		if ends.Valid {
			v := ends.String
			out.CampaignEndsAt = &v
		}
	}
	if err = tx.Commit(); err != nil {
		return HistoricalPolicyEvidence3297{}, fmt.Errorf("finish historical evidence snapshot: %w", err)
	}
	return out, nil
}

package sqlite

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// The metadata digest detects accidental or out-of-band partial rewrites of
// the row and its JSON result, including where both are rewritten coherently.
// This is *not* an external signature: someone with complete database write
// access can replace the digest too. Never infer evidence for pre-075 rows.
func ownerCampaignReceiptSeal6040(owner, key, requestHash, result, at, kind string) string {
	fingerprint, _ := json.Marshal([]string{owner, key, requestHash, result, at, kind})
	digest := sha256.Sum256(fingerprint)
	return hex.EncodeToString(digest[:])
}

func ownerCampaignReceiptValid6040(owner, key, requestHash, result, at, kind, seal, operation string) bool {
	if kind == "" && seal == "" {
		// Pre-075 receipts keep their historical state/version/audit checks.
		return true
	}
	if kind == "" || seal == "" {
		return false
	}
	switch operation {
	case "disable", "create":
		if kind != operation {
			return false
		}
	case "update":
		if kind != "update" && kind != "noop" {
			return false
		}
	default:
		return false
	}
	return seal == ownerCampaignReceiptSeal6040(owner, key, requestHash, result, at, kind)
}

func ownerCampaignReceiptChronology6040(at, kind, operation string, updatedAt time.Time) bool {
	if kind == "" {
		return true
	} // Historical origin is unknown.
	receiptTime, err := parseTime(at)
	if err != nil {
		return false
	}
	if operation == "update" && kind == "noop" {
		return receiptTime.After(updatedAt)
	}
	return kind == operation && receiptTime.Equal(updatedAt)
}

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
)

type fundingProofFault6563 struct {
	faucet.ReadService
	verifyErr error
	checkErr  error
}

func (s fundingProofFault6563) VerifyWalletProof(context.Context, common.Address, string, string) error {
	return s.verifyErr
}
func (s fundingProofFault6563) CheckWalletProof(context.Context, common.Address, string, string) error {
	return s.checkErr
}

func TestIter6563FundingProofInfraDiagnosticsRouteAndRedaction(t *testing.T) {
	owner := "0x1111111111111111111111111111111111111111"
	base := "/api/v1/wallet/campaigns/sctest1-pilot-1/funding"
	secret := "TOP_SECRET_SIGNATURE_6563"
	cases := []struct {
		name, method, path, body      string
		storeErr                      error
		code                          int
		wantLog, wantClass, wantStage bool
	}{
		{"get-busy-snapshot", http.MethodGet, base, "", diagStoreError6560{"challenge.consume", diagSQLiteError6560{517, "private db path and " + secret}}, 503, true, true, true},
		{"get-locked", http.MethodGet, base, "", diagStoreError6560{"challenge.read", diagSQLiteError6560{262, "private file and " + secret}}, 503, true, true, true},
		{"post-preflight-busy", http.MethodPost, base + "/deposits", "", diagStoreError6560{"challenge.read", diagSQLiteError6560{5, "private proof=" + secret}}, 503, true, true, true},
		{"get-invalid-proof", http.MethodGet, base, "", faucet.ErrClaimRejected, 401, false, false, false},
		{"post-invalid-proof", http.MethodPost, base + "/deposits", "", faucet.ErrWalletChallengeInvalid, 401, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := observability.NewLogger(&logs)
			read := fundingProofFault6563{}
			if tc.method == http.MethodGet {
				read.verifyErr = tc.storeErr
			} else {
				read.checkErr = tc.storeErr
			}
			var r *http.Request
			if tc.method == http.MethodGet {
				query := url.Values{"owner_address": {owner}, "wallet_challenge_id": {"private-id"}, "wallet_signature": {secret}}
				r = httptest.NewRequest(tc.method, tc.path+"?"+query.Encode(), nil)
			} else {
				body, err := json.Marshal(walletFundingDepositRequest6562{
					OwnerAddress: owner, WalletChallengeID: "private-id", WalletSignature: secret,
					TxHash: "0x" + strings.Repeat("a", 64), Asset: "erc20",
				})
				if err != nil {
					t.Fatal(err)
				}
				r = httptest.NewRequest(tc.method, tc.path, bytes.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			// Use the same router as production: logger arrives at routeWalletFunding6562.
			RequestIDMiddleware(routeWalletFunding6562(read, nil, "", nil,
				"/api/v1/wallet/campaigns/", &funding.Processor{}, logger)).ServeHTTP(w, r)
			if w.Code != tc.code {
				t.Fatalf("HTTP=%d want=%d response=%s", w.Code, tc.code, w.Body.String())
			}
			for _, unsafe := range []string{secret, "private-id", "private db path", "private proof", "wallet_signature", "TOP_SECRET"} {
				if strings.Contains(logs.String(), unsafe) || strings.Contains(w.Body.String(), unsafe) {
					t.Fatalf("sensitive value disclosed: %s", unsafe)
				}
			}
			if !tc.wantLog {
				if logs.Len() != 0 {
					t.Fatalf("401 should not log storage outage: %s", logs.String())
				}
				return
			}
			var entry map[string]interface{}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatalf("log JSON: %v: %s", err, logs.String())
			}
			if entry["message"] != "wallet proof storage diagnostic 6560" || entry["request_id"] == "" {
				t.Fatalf("missing correlation: %v", entry)
			}
			if tc.name == "get-busy-snapshot" && (entry["operation"] != "challenge.consume" || entry["sqlite_extended"] != float64(517) || entry["error_class"] != "sqlite_busy") {
				t.Fatalf("unexpected busy snapshot diagnostic: %v", entry)
			}
			if tc.name == "get-locked" && (entry["operation"] != "challenge.read" || entry["sqlite_extended"] != float64(262) || entry["error_class"] != "sqlite_locked") {
				t.Fatalf("unexpected locked diagnostic: %v", entry)
			}
			if tc.name == "post-preflight-busy" && (entry["operation"] != "challenge.read" || entry["sqlite_primary"] != float64(5) || entry["error_class"] != "sqlite_busy") {
				t.Fatalf("unexpected POST diagnostic: %v", entry)
			}
		})
	}
}

func TestIter6563FundingProofUnexpectedErrorLoggedWithoutChangingHTTP(t *testing.T) {
	var logs bytes.Buffer
	secret := "wallet private 6563"
	read := fundingProofFault6563{verifyErr: errors.New(secret)}
	q := url.Values{"owner_address": {"0x1111111111111111111111111111111111111111"}, "wallet_challenge_id": {"hidden"}, "wallet_signature": {secret}}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns/sctest1-pilot-1/funding?"+q.Encode(), nil)
	w := httptest.NewRecorder()
	RequestIDMiddleware(routeWalletFunding6562(read, nil, "", nil, "/api/v1/wallet/campaigns/", &funding.Processor{}, observability.NewLogger(&logs))).ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("HTTP %d", w.Code)
	}
	if strings.Contains(logs.String(), secret) || strings.Contains(w.Body.String(), secret) {
		t.Fatal("private error disclosed")
	}
	var entry map[string]interface{}
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["error_class"] != "other" || entry["operation"] != "proof.verify" {
		t.Fatalf("invalid diagnostic %v", entry)
	}
}

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

type diagSQLiteError6560 struct {
	code   int
	secret string
}

func (e diagSQLiteError6560) Error() string { return e.secret }
func (e diagSQLiteError6560) Code() int     { return e.code }

type diagStoreError6560 struct {
	stage string
	err   error
}

func (e diagStoreError6560) Error() string                { return "private error wrapper" }
func (e diagStoreError6560) Unwrap() error                { return e.err }
func (e diagStoreError6560) WalletStoreStage6560() string { return e.stage }

type diagWalletProof6560 struct {
	faucet.ReadService
	err error
}

func (s diagWalletProof6560) VerifyWalletProof(context.Context, common.Address, string, string) error {
	return s.err
}

func TestWalletInfra6560CategorizationAndNoLeak(t *testing.T) {
	for _, tc := range []struct {
		name     string
		err      error
		class    string
		primary  int
		extended int
		stage    string
	}{
		{"busy-snapshot", diagStoreError6560{"challenge.consume", diagSQLiteError6560{517, "db=/secret/wallet.db; signature=0xLEAK; challenge=private"}}, "sqlite_busy", 5, 517, "challenge.consume"},
		{"busy", diagStoreError6560{"challenge.read", diagSQLiteError6560{5, "SECRET"}}, "sqlite_busy", 5, 5, "challenge.read"},
		{"locked", diagStoreError6560{"challenge.create", diagSQLiteError6560{262, "SECRET"}}, "sqlite_locked", 6, 262, "challenge.create"},
		{"deadline", context.DeadlineExceeded, "context_deadline", 0, 0, "proof.verify"},
		{"canceled", context.Canceled, "context_canceled", 0, 0, "proof.verify"},
		{"other", errors.New("SECRET payload"), "other", 0, 0, "proof.verify"},
		{"stage-injection", diagStoreError6560{"user=secret;challenge", errors.New("SECRET")}, "other", 0, 0, "proof.verify"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			req := httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns?wallet_signature=0xLEAK&wallet_challenge_id=hidden", nil)
			rec := httptest.NewRecorder()
			RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				walletInfraDiagnostic6560([]*observability.Logger{observability.NewLogger(&logs)}, r, "proof.verify", tc.err, 5100*time.Millisecond)
			})).ServeHTTP(rec, req)
			text := logs.String()
			for _, secret := range []string{"SECRET", "0xLEAK", "/secret/", "wallet_signature", "wallet_challenge_id", "hidden", "user=secret", "private error"} {
				if strings.Contains(text, secret) {
					t.Fatalf("secret leaked into log: %s", secret)
				}
			}
			var entry map[string]interface{}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatalf("invalid JSON diagnostic: %v", err)
			}
			if entry["operation"] != tc.stage || entry["error_class"] != tc.class || int(entry["sqlite_primary"].(float64)) != tc.primary || int(entry["sqlite_extended"].(float64)) != tc.extended || entry["elapsed_ms"] != float64(5100) {
				t.Fatalf("unexpected metadata: %v", entry)
			}
			if _, ok := entry["request_id"].(string); !ok {
				t.Fatalf("request ID missing: %v", entry)
			}
		})
	}
}

func TestWalletInfra6560LiveHTTPErrorContract(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err       error
		wantCode  int
		wantClass string
		wantStage string
		wantLog   bool
	}{
		{"store-busy", diagStoreError6560{"challenge.consume", diagSQLiteError6560{5, "wallet signature private"}}, 503, "sqlite_busy", "challenge.consume", true},
		{"proof-rejected", faucet.ErrClaimRejected, 401, "", "", false},
		{"store-locked", diagStoreError6560{"challenge.read", diagSQLiteError6560{6, "SECRET"}}, 503, "sqlite_locked", "challenge.read", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := observability.NewLogger(&logs)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/wallet/campaigns?wallet_signature=SECRET", nil)
			rec := httptest.NewRecorder()
			RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				verifyWalletOwnerProof(w, r, diagWalletProof6560{err: tc.err}, common.HexToAddress("0x1111111111111111111111111111111111111111"), "SECRETID", "SECRETSIG", logger)
			})).ServeHTTP(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			if strings.Contains(logs.String(), "SECRET") || strings.Contains(rec.Body.String(), "SECRET") {
				t.Fatal("client details leaked")
			}
			if tc.wantLog {
				var entry map[string]interface{}
				if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
					t.Fatalf("diagnostic JSON: %v", err)
				}
				if entry["error_class"] != tc.wantClass || entry["operation"] != tc.wantStage {
					t.Fatalf("wrong log fields %v", entry)
				}
			} else if logs.Len() != 0 {
				t.Fatal("invalid proof logged as infrastructure outage")
			}
		})
	}
}

func TestWalletInfra6560ChallengeCreationDiagnostics(t *testing.T) {
	var logs bytes.Buffer
	logger := observability.NewLogger(&logs)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/challenge", strings.NewReader(`{"address":"0x1111111111111111111111111111111111111111"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	RequestIDMiddleware(handleWalletChallenge(walletChallengeFault5492{err: diagSQLiteError6560{5, "private WAL path=SECRET"}}, nil, logger)).ServeHTTP(rec, req)
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "wallet_challenge_unavailable") {
		t.Fatalf("unexpected HTTP result %d %s", rec.Code, rec.Body.String())
	}
	var entry map[string]interface{}
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["operation"] != "challenge.create" || entry["error_class"] != "sqlite_busy" {
		t.Fatalf("unexpected log %v", entry)
	}
	if strings.Contains(logs.String(), "SECRET") || strings.Contains(rec.Body.String(), "SECRET") {
		t.Fatal("private storage details exposed")
	}
}

func TestWalletInfra6560RejectsUntrustedRequestID(t *testing.T) {
	if walletSafeRequestID6560("wallet_signature=PRIVATE") != "" {
		t.Fatal("unsafe request ID accepted")
	}
	if walletSafeRequestID6560("8ac9a1e90102403801b64489e4118a41") == "" {
		t.Fatal("valid request ID rejected")
	}
}

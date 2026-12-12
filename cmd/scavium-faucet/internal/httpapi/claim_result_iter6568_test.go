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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

func TestIter6568HTTPReadOnlyResultRecoversConsumedProofWithoutNewClaim(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	body, challenge := f.proof(t)
	const key = "private-result-key-6568"
	created := admissionSend6567(f.handler, "POST", "/api/v1/claim", body, key, nil)
	admissionWant6567(t, created, http.StatusAccepted, "")
	var accepted faucet.ClaimResponse
	if err := json.Unmarshal(created.Body.Bytes(), &accepted); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.GetWalletChallenge(context.Background(), challenge, f.address, time.Now()); err == nil {
		t.Fatal("fixture did not consume one-use proof")
	}
	// Recovery remains available after admission is disabled and without a
	// fresh proof, CAPTCHA, POST replay or second idempotency key.
	f.cfg.FaucetMode = "paused"
	f.rebuild()
	for _, prefix := range []string{"/api/v1", "/api/v1/faucet"} {
		path := prefix + "/claim-result?address=" + f.address.Hex() + "&token_id=native"
		rec := admissionSend6567(f.handler, "GET", path, nil, key, nil)
		admissionWant6567(t, rec, http.StatusOK, accepted.ID)
		if rec.Header().Get("Cache-Control") != "no-store" || strings.Contains(rec.Body.String(), key) {
			t.Fatal("recovery response cached or leaked key")
		}
		admissionWant6567(t, admissionSend6567(f.handler, "GET", path, nil, "missing-result-6568", nil), 404, "claim_not_found")
		admissionWant6567(t, admissionSend6567(f.handler, "GET", path+"&campaign_id=wrong", nil, key, nil), 404, "claim_not_found")
		admissionWant6567(t, admissionSend6567(f.handler, "GET", prefix+"/claim/"+accepted.ID, nil, "", nil), 200, accepted.ID)
	}
	f.count(t, 1)
	stored, err := f.db.GetClaim(context.Background(), accepted.ID)
	if err != nil || stored.Status != domain.ClaimStatusQueued || f.captcha.calls.Load() != 0 {
		t.Fatalf("GET changed admission/payout: %+v %v captcha=%d", stored, err, f.captcha.calls.Load())
	}
}

func TestIter6568HTTPResultRejectsMalformedQueriesAndDuplicateCredentials(t *testing.T) {
	f := newAdmissionFixture6567(t, "captcha_or_wallet_proof")
	path := "/api/v1/claim-result?address=" + f.address.Hex()
	for _, tc := range []struct {
		name, method, path, key string
		headers                 http.Header
		status                  int
	}{
		{"no-key", "GET", path, "", nil, 400},
		{"duplicate-key", "GET", path, "", http.Header{idempotencyKeyHeader: {"key-a", "key-b"}}, 400},
		{"duplicate-address", "GET", path + "&address=" + f.address.Hex(), "key", nil, 400},
		{"key-in-query", "GET", path + "&idempotency_key=secret", "key", nil, 400},
		{"request-id-not-key", "GET", path + "&request_id=opaque", "key", nil, 400},
		{"malformed-query", "GET", path + "&token_id=%ZZ", "key", nil, 400},
		{"padded-token", "GET", path + "&token_id=%20native", "key", nil, 400},
		{"duplicate-invitation", "GET", path, "key", http.Header{claimInvitationHeader6568: {"one", "two"}}, 400},
		{"post-forbidden", "POST", path, "key", nil, 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			admissionWant6567(t, admissionSend6567(f.handler, tc.method, tc.path, nil, tc.key, tc.headers), tc.status, "")
		})
	}
	f.count(t, 0)
}

type claimResultFault6568 struct {
	faucet.ReadService
	err    error
	cancel context.CancelFunc
}

func (s claimResultFault6568) GetClaimResultByKey6568(context.Context, faucet.ClaimRequest) (faucet.ClaimResponse, bool, error) {
	if s.cancel != nil {
		s.cancel()
	}
	return faucet.ClaimResponse{ID: "must-not-be-published"}, true, s.err
}

func TestIter6568HTTPResultFailureCannotBecomeAbsenceOrSuccess(t *testing.T) {
	path := "/api/v1/claim-result?address=0x1111111111111111111111111111111111111111"
	for _, service := range []faucet.ReadService{faucet.NewInMemoryReadService(configDefaults()), claimResultFault6568{err: errors.New("secret database diagnostic")}} {
		rec := admissionSend6567(NewHandler(Dependencies{ReadService: service}), "GET", path, nil, "key", nil)
		admissionWant6567(t, rec, 503, "claim_unavailable")
		if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "must-not") {
			t.Fatal("failed reader disclosed response")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest("GET", path, nil).WithContext(ctx)
	req.Header.Set(idempotencyKeyHeader, "key")
	rec := httptest.NewRecorder()
	NewHandler(Dependencies{ReadService: claimResultFault6568{cancel: cancel}}).ServeHTTP(rec, req)
	admissionWant6567(t, rec, 503, "claim_unavailable")
}

type claimCommittedStub6568 struct {
	faucet.ReadService
	err error
}

func (s claimCommittedStub6568) CreateClaim(context.Context, faucet.ClaimRequest) (faucet.ClaimResponse, error) {
	return faucet.ClaimResponse{}, s.err
}

func TestIter6568HTTPCommittedFailureClassAndNoSecretLeak(t *testing.T) {
	for _, tc := range []struct {
		name, class string
		cause       error
	}{
		{"busy", "sqlite_busy", diagSQLiteError6560{517, "SECRET-SQLITE"}},
		{"locked", "sqlite_locked", diagSQLiteError6560{6, "SECRET-SQLITE"}},
		{"deadline", "context_deadline", context.DeadlineExceeded},
		{"missing", "inconsistent_state", domain.ErrNotFound},
		{"other", "other", errors.New("SECRET-OTHER")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			service := claimCommittedStub6568{err: &faucet.ClaimCommittedError6568{ClaimID: "claim_committed_6568", Stage: "enqueue", Cause: tc.cause}}
			handler := NewHandler(Dependencies{ReadService: service, Logger: observability.NewLogger(&logs)})
			rec := admissionSend6567(handler, "POST", "/api/v1/claim", map[string]any{"address": "0x1111111111111111111111111111111111111111", "wallet_signature": "SECRET-SIGNATURE", "wallet_challenge_id": "SECRET-CHALLENGE"}, "SECRET-KEY", nil)
			admissionWant6567(t, rec, 503, "claim_committed")
			if !strings.Contains(rec.Body.String(), "claim_committed_6568") || !strings.Contains(logs.String(), `"postcommit_error_class":"`+tc.class+`"`) || !strings.Contains(logs.String(), `"postcommit_stage":"enqueue"`) {
				t.Fatalf("missing safe recovery diagnostics: %s %s", rec.Body.String(), logs.String())
			}
			if strings.Contains(rec.Body.String()+logs.String(), "SECRET") || strings.Contains(logs.String(), "claim rejected") {
				t.Fatal("committed intent leaked sensitive fields or counted as rejection")
			}
		})
	}
}

func TestIter6568HTTPRecoveryCORSRemainsExactOrigin(t *testing.T) {
	handler := CORSHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }), []string{"https://wallet.example"})
	for _, origin := range []string{"https://wallet.example", "https://wallet.example.attacker.invalid"} {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/claim-result", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "Idempotency-Key, X-Claim-Invitation-Code")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if origin == "https://wallet.example" {
			if rec.Header().Get("Access-Control-Allow-Origin") != origin || !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), claimInvitationHeader6568) {
				t.Fatalf("Wallet read recovery headers unavailable: %+v", rec.Header())
			}
		} else if rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("claim recovery widened allowed origins")
		}
	}
}

func TestIter6568HTTPCommittedDiagnosticRejectsNilAndUntrustedIdentity(t *testing.T) {
	var nilCommitted *faucet.ClaimCommittedError6568
	for _, err := range []error{nilCommitted, &faucet.ClaimCommittedError6568{ClaimID: "private-value\n/injected", Stage: "enqueue", Cause: errors.New("SECRET")}} {
		var logs bytes.Buffer
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", nil)
		if writeClaimCommittedError6568(rec, req, err, observability.NewLogger(&logs), newClaimDiagnosticTrace6488()) || logs.Len() != 0 || rec.Body.Len() != 0 {
			t.Fatal("untrusted adapter identity reached diagnostics")
		}
	}
	if nilCommitted.Unwrap() != nil || nilCommitted.Error() == "" {
		t.Fatal("typed nil error handling changed")
	}
}

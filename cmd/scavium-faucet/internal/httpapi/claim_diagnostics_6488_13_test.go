package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

func TestClaimDiagnostics6488GenericFailureSafeForClientAndLog(t *testing.T) {
	secret := "never-log-internal-secret-value"
	var logs bytes.Buffer
	req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", strings.NewReader(`{"address":"0x52908400098527886E0F7030069857D2E4169EE7","captcha_token":"private-captcha-token"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(requestIDHeader, "diagnostic-request-6488")
	rec := httptest.NewRecorder()
	NewHandler(Dependencies{ReadService: &failingClaimService{err: errors.New(secret)}, Logger: observability.NewLogger(&logs)}).ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", rec.Code)
	}
	var body ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Code != "claim_unavailable" {
		t.Fatalf("contract changed: %+v", body)
	}
	if strings.Contains(logs.String(), secret) || strings.Contains(logs.String(), "private-captcha-token") || strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("private details disclosed in response/log")
	}
	entries := decodeLogEntries(t, logs.Bytes())
	var rejected map[string]any
	for _, e := range entries {
		if e["message"] == "claim rejected" {
			rejected = e
		}
	}
	if rejected == nil {
		t.Fatalf("missing rejection: %s", logs.String())
	}
	if rejected["diagnostic_stage"] != "read_service" || rejected["diagnostic_outcome"] != "unknown" {
		t.Fatalf("bad diagnostics: %+v", rejected)
	}
	if _, ok := rejected["diagnostic_total_ms"].(float64); !ok {
		t.Fatalf("missing duration: %+v", rejected)
	}
}

func TestClaimDiagnostics6488ObserverClassifiesStages(t *testing.T) {
	diag := newClaimDiagnosticTrace6488()
	diag.observe(faucet.ClaimStageObservation{Stage: "captcha_verify", Outcome: "deadline", DurationMS: 10000})
	diag.observe(faucet.ClaimStageObservation{Stage: "abuse_signal", Outcome: "error", DurationMS: 1})
	fields := diag.fields()
	if fields["diagnostic_stage"] != "captcha_verify" || fields["diagnostic_outcome"] != "deadline" {
		t.Fatalf("wrong error: %+v", fields)
	}
	if fields["diagnostic_aux_write_failed"] != true {
		t.Fatalf("missing auxiliary write failure: %+v", fields)
	}
}

func TestClaimDiagnostics6488AuxiliaryFailureDoesNotMaskPrimary(t *testing.T) {
	diag := newClaimDiagnosticTrace6488()
	diag.observe(faucet.ClaimStageObservation{Stage: "abuse_signal", Outcome: "error", DurationMS: 1})
	diag.observe(faucet.ClaimStageObservation{Stage: "risk", Outcome: "deadline", DurationMS: 10000})
	fields := diag.fields()
	if fields["diagnostic_stage"] != "risk" || fields["diagnostic_outcome"] != "deadline" {
		t.Fatalf("auxiliary failure masked primary failure: %+v", fields)
	}
	if fields["diagnostic_aux_write_failed"] != true {
		t.Fatalf("auxiliary failure lost: %+v", fields)
	}
}

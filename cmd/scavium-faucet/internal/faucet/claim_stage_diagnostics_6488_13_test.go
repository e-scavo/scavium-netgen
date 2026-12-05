package faucet

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type failedCaptcha6488 struct{}

func (failedCaptcha6488) Verify(context.Context, string, string) (domain.CaptchaDecision, error) {
	return domain.CaptchaDecision{}, errors.New("private-captcha-detail-must-not-be-logged")
}

type failedSignalRecorder6488 struct{}

func (failedSignalRecorder6488) RecordAbuseSignal(context.Context, domain.AbuseSignal) error {
	return errors.New("private-database-detail")
}

func TestClaimStageDiagnostics6488CaptchaTransportFailure(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	service.SetCaptchaVerifier(failedCaptcha6488{})
	events := make([]ClaimStageObservation, 0, 12)
	ctx := WithClaimStageObserver(context.Background(), func(evt ClaimStageObservation) { events = append(events, evt) })
	_, err := service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), CaptchaToken: "private-token"})
	if err == nil {
		t.Fatal("expected provider error")
	}
	found := false
	for _, evt := range events {
		if evt.Stage == "captcha_verify" {
			found = true
			if evt.Outcome != "error" || evt.DurationMS < 0 {
				t.Fatalf("captcha telemetry: %+v", evt)
			}
		}
		if strings.Contains(evt.Stage, "private") || strings.Contains(evt.Outcome, "private") {
			t.Fatalf("secret leaked: %+v", evt)
		}
	}
	if !found {
		t.Fatalf("missing captcha stage: %+v", events)
	}
	history, err := store.ListClaimsByAddressPage(context.Background(), persistentTestAddress(), 10, 0)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 0 {
		t.Fatalf("failure inserted claims: %d", len(history))
	}
}

func TestClaimStageDiagnostics6488AuxiliarySignalFailureCannotRejectClaim(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	service.SetCaptchaVerifier(fakeCaptchaVerifier{passed: true})
	service.SetAbuseSignalRecorder(failedSignalRecorder6488{})
	events := make([]ClaimStageObservation, 0, 16)
	ctx := WithClaimStageObserver(context.Background(), func(evt ClaimStageObservation) { events = append(events, evt) })
	claim, err := service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), CaptchaToken: "token"})
	if err != nil {
		t.Fatalf("signal failure changed claim: %v", err)
	}
	if claim.ID == "" {
		t.Fatal("missing committed claim")
	}
	sawAuxFailure, sawPersistence := false, false
	for _, evt := range events {
		if evt.Stage == "abuse_signal" && evt.Outcome == "error" {
			sawAuxFailure = true
		}
		if evt.Stage == "persistence" && evt.Outcome == "ok" {
			sawPersistence = true
		}
	}
	if !sawAuxFailure || !sawPersistence {
		t.Fatalf("missing diagnostic events: %+v", events)
	}
}

func TestClaimStageDiagnostics6488TimeoutIsCategorizedWithoutRawError(t *testing.T) {
	ctx := context.Background()
	var got ClaimStageObservation
	ctx = WithClaimStageObserver(ctx, func(evt ClaimStageObservation) { got = evt })
	observeClaimStage6488(ctx, "captcha_verify", time.Now().Add(-10*time.Second), fmt.Errorf("private-client-detail: %w", context.DeadlineExceeded))
	if got.Stage != "captcha_verify" || got.Outcome != "deadline" || got.DurationMS < 10000 {
		t.Fatalf("timeout telemetry: %+v", got)
	}
}

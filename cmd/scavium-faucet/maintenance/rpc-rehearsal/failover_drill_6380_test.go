package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRPCFailoverDrill6380(t *testing.T) {
	good := server6354(t, validFake6354())
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "offline", http.StatusServiceUnavailable) }))
	defer down.Close()
	tests := []struct {
		name, primary, secondary, genesis, anchor string
		wantErr                                   error
		selected                                  string
	}{
		{"healthy-primary", good.URL, good.URL, genesis6354, stable6354, nil, "primary"},
		{"unavailable-primary", down.URL, good.URL, genesis6354, stable6354, nil, "secondary"},
		{"missing-secondary", down.URL, "", genesis6354, stable6354, ErrRPCUnavailable, ""},
		{"healthy-primary-but-standby-down", good.URL, down.URL, genesis6354, stable6354, ErrRPCUnavailable, ""},
		{"wrong-genesis-pin", down.URL, good.URL, stable6354, stable6354, ErrCanonicalMismatch, ""},
		{"wrong-anchor-pin", down.URL, good.URL, genesis6354, genesis6354, ErrCanonicalMismatch, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report, err := runPinnedFailoverDrill(context.Background(), http.DefaultClient, tc.primary, tc.secondary, 123, 26, 6, tc.genesis, tc.anchor)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v want=%v", err, tc.wantErr)
			}
			if tc.wantErr == nil && (report.Selected != tc.selected || report.AnchorHash != stable6354) {
				t.Fatalf("report=%+v", report)
			}
		})
	}
}
func TestRPCFailoverDrillIntegrityMustFailClosed6381(t *testing.T) {
	wrong := validFake6354()
	wrong.chain = "0x7c"
	a := server6354(t, wrong)
	b := server6354(t, validFake6354())
	_, err := runPinnedFailoverDrill(context.Background(), http.DefaultClient, a.URL, b.URL, 123, 26, 6, genesis6354, stable6354)
	if !errors.Is(err, ErrChainMismatch) {
		t.Fatalf("mismatched primary should not trigger silent fallback: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = runPinnedFailoverDrill(ctx, http.DefaultClient, a.URL, b.URL, 123, 26, 6, genesis6354, stable6354)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestRPCFailoverDrill6384RejectsIncorrectStandbyWhilePrimaryHealthy(t *testing.T) {
	good := server6354(t, validFake6354())
	fork := validFake6354()
	fork.stable = genesis6354
	standby := server6354(t, fork)
	_, err := runPinnedFailoverDrill(context.Background(), http.DefaultClient, good.URL, standby.URL, 123, 26, 6, genesis6354, stable6354)
	if !errors.Is(err, ErrCanonicalMismatch) {
		t.Fatalf("should not report standby readiness on fork: %v", err)
	}
}

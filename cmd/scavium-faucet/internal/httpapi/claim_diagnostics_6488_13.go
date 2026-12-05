package httpapi

import (
	"sync"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// claimDiagnosticTrace6488 retains only a bounded set of fixed stage names and
// durations. It deliberately never stores raw errors or request credentials.
type claimDiagnosticTrace6488 struct {
	mu                sync.Mutex
	started           time.Time
	stages            map[string]int64
	lastStage         string
	firstFailureStage string
	firstFailureKind  string
	auxWriteFailed    bool
}

func newClaimDiagnosticTrace6488() *claimDiagnosticTrace6488 {
	return &claimDiagnosticTrace6488{started: time.Now(), stages: make(map[string]int64)}
}

func (d *claimDiagnosticTrace6488) observe(event faucet.ClaimStageObservation) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.stages) >= 16 {
		if _, found := d.stages[event.Stage]; !found {
			return
		}
	}
	d.stages[event.Stage] = event.DurationMS
	d.lastStage = event.Stage
	if event.Stage == "abuse_signal" && event.Outcome != "ok" {
		d.auxWriteFailed = true
	}
	if event.Stage != "abuse_signal" && event.Outcome != "ok" && event.Outcome != "not_found" && d.firstFailureStage == "" {
		d.firstFailureStage = event.Stage
		d.firstFailureKind = event.Outcome
	}
}

func (d *claimDiagnosticTrace6488) fields() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	stageDurations := make(map[string]int64, len(d.stages))
	for key, ms := range d.stages {
		stageDurations[key] = ms
	}
	stage := d.firstFailureStage
	if stage == "" {
		stage = d.lastStage
	}
	if stage == "" {
		stage = "read_service"
	}
	failureKind := d.firstFailureKind
	if failureKind == "" {
		failureKind = "unknown"
	}
	return map[string]any{
		"diagnostic_stage":            stage,
		"diagnostic_outcome":          failureKind,
		"diagnostic_stage_ms":         stageDurations,
		"diagnostic_total_ms":         time.Since(d.started).Milliseconds(),
		"diagnostic_aux_write_failed": d.auxWriteFailed,
	}
}

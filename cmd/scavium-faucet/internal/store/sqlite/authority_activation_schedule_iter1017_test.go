package sqlite

import (
	"strings"
	"testing"
	"time"
)

func TestCampaignCommitSchedule1017RejectsExpirationDuringAudit(t *testing.T) {
	now := time.Now().UTC()
	before := now.Add(-time.Nanosecond)
	at := now
	after := now.Add(time.Nanosecond)
	start := now.Add(-time.Hour)
	futureStart := now.Add(time.Hour)
	cases := []struct {
		name       string
		start, end *time.Time
		want       string
	}{
		{"expired_before_commit", &start, &before, "expired"},
		{"expires_at_commit", &start, &at, "expired"},
		{"valid_at_commit", &start, &after, ""},
		{"unbounded", nil, nil, ""},
		{"invalid_equal", &at, &at, "schedule"},
		{"invalid_reversed", &futureStart, &at, "schedule"},
		{"future_schedule", &futureStart, nil, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateCampaignActivationSchedule1017(tc.start, tc.end, now)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %s, got %v", tc.want, err)
			}
		})
	}
}

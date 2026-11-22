package sqlite

import (
	"strings"
	"testing"
	"time"
)

// Direct signed-attempt consumers must reject impossible preparation times
// independently of the journal-wide recovery preflight.
func TestSignedAttempt1846DirectValidatorRejectsPreEVM(t *testing.T) {
	for _, raw := range []string{"0000-01-01T00:00:00Z", "1999-12-31T23:59:59Z"} {
		t.Run(raw, func(t *testing.T) {
			at, err := time.Parse(time.RFC3339Nano, raw)
			if err != nil {
				t.Fatal(err)
			}
			err = validateStoredSignedAttempt(UnresolvedSignedAttempt{PreparedAt: at})
			if err == nil || !strings.Contains(err.Error(), "chronology") {
				t.Fatalf("invalid preparation accepted: %v", err)
			}
		})
	}
}

package sqlite

import (
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Direct store entry points and admin adapters cannot disagree on the
// boundary of a durable replay key, including every individual byte value.
func TestToken5287ReplayKeyParityExhaustiveByteBoundary(t *testing.T) {
	samples := []string{"", "k", strings.Repeat("a", 128), strings.Repeat("a", 129), "é", "bad,key"}
	for i := 0; i < 256; i++ {
		samples = append(samples, string([]byte{byte(i)}), "x"+string([]byte{byte(i)})+"y")
	}
	for _, key := range samples {
		want := domain.ValidTokenDisableReplayKey5086(key)
		got := validAdminTokenKey4463(key)
		if got != want {
			t.Fatalf("key %q store=%v domain=%v", key, got, want)
		}
	}
}

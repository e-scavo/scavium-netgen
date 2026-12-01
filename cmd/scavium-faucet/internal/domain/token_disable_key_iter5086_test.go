package domain

import "testing"

func TestTokenDisable5086ReplayKeyBoundary(t *testing.T) {
	for _, key := range []string{"k", "A-z_0123:./-", string(make([]byte, 0)), "a" + string([]byte{0}) + "b", " a", "a ", "a,b", "a\nb", "\u200b", string(make([]byte, 129))} {
		valid := key == "k" || key == "A-z_0123:./-"
		if got := ValidTokenDisableReplayKey5086(key); got != valid {
			t.Errorf("key %q valid=%v want=%v", key, got, valid)
		}
	}
	if !ValidTokenDisableReplayKey5086(string(makePrintable5086(128))) {
		t.Fatal("128 byte printable key rejected")
	}
}
func makePrintable5086(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'x'
	}
	return b
}

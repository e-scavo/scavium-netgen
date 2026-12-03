package abuse

import "testing"

func TestBlocklist5893CanonicalIPAddressEquivalence(t *testing.T) {
	for _, tc := range []struct{ stored, candidate string }{
		{"2001:0DB8:0:0:0:0:0:0001", "2001:db8::1"},
		{"::ffff:192.0.2.9", "192.0.2.9"},
		{" 2001:db8::10 ", "2001:0DB8:0:0:0:0:0:0010"},
	} {
		list := NewBlocklist()
		list.Block(KeyTypeIP, tc.stored, "denied")
		if ok, _ := list.IsBlocked(KeyTypeIP, tc.candidate); !ok {
			t.Errorf("alias bypass: stored=%q request=%q", tc.stored, tc.candidate)
		}
		list.Unblock(KeyTypeIP, tc.candidate)
		if ok, _ := list.IsBlocked(KeyTypeIP, tc.stored); ok {
			t.Errorf("alias unblock failed: %q", tc.candidate)
		}
	}
	// An unrecognized historical value is still a literal key; unrelated key types must not change.
	list := NewBlocklist()
	list.Block(KeyTypeFingerprint, "2001:0DB8:0:0:0:0:0:0001", "fp")
	if ok, _ := list.IsBlocked(KeyTypeFingerprint, "2001:db8::1"); ok {
		t.Fatal("fingerprint was incorrectly normalized as IP")
	}
}

package chain

import "testing"

func TestSender2991NativeMetadataRepresentations(t *testing.T) {
	for _, tc := range []struct {
		id  string
		dec int
		ok  bool
	}{
		{"", 0, true}, {"native", 18, true}, {"native", 0, false}, {"", 18, false},
		{"ERC20", 18, false}, {"native", 6, false}, {"other", 18, false}, {"native", -1, false},
	} {
		if got := validNativeSenderMetadata2989(tc.id, tc.dec); got != tc.ok {
			t.Errorf("id=%q decimals=%d got=%v want=%v", tc.id, tc.dec, got, tc.ok)
		}
	}
}

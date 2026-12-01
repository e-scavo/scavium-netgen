package domain

import "testing"

func TestTokenDisable5083SharedIdentityPolicy(t *testing.T) {
	for _, id := range []string{"", " ", " token", "token ", "a\nb", "a\x00b", "a\u200bb", "a\u202eb", "a\u2028b", "a\u0085b"} {
		if ValidTokenDisableID5082(id) {
			t.Errorf("accepted ambiguous ID %q", id)
		}
	}
	for _, id := range []string{"token", "tökén", "alpha-beta_1", "a b"} {
		if !ValidTokenDisableID5082(id) {
			t.Errorf("rejected valid ID %q", id)
		}
	}
	for _, actor := range []string{"", "a\nb", "a\u200bb", "a\u2029b"} {
		if ValidTokenDisableActor5082(actor) {
			t.Errorf("accepted actor %q", actor)
		}
	}
}

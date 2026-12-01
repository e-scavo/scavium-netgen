package admin

import "testing"

func TestTokenDisable5074UnicodeAuditIdentity(t *testing.T) {
	for _, actor := range []string{"operator\u0085other", "operator\u200bother", "operator\u2028other", "operator\u2029other", "operator\u2060other"} {
		if validTokenDisableActor5070(actor) {
			t.Fatalf("accepted invisible/control actor %q", actor)
		}
	}
	for _, actor := range []string{"operador", "José García", "operator-01"} {
		if !validTokenDisableActor5070(actor) {
			t.Fatalf("rejected legitimate actor %q", actor)
		}
	}
}

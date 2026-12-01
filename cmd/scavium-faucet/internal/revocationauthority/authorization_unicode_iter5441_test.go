package revocationauthority

import (
	"errors"
	"testing"
)

func TestSignedApproval5441RejectsInvisibleUnicodeControls(t *testing.T) {
	for _, bad := range []string{"\u0085", "\u202e", "\u202a", "\u2066", "\u200d", "\ufeff", "\u2028", "\u2029"} {
		for _, field := range []string{"actor", "reason", "nonce", "token", "authority", "version"} {
			a := approval5338()
			switch field {
			case "actor":
				a.Actor = "alice" + bad + "bob"
			case "reason":
				a.Reason = "security" + bad + "incident"
			case "nonce":
				a.Nonce = "part" + bad + "two"
			case "token":
				a.TokenID = "token" + bad + "one"
			case "authority":
				a.CurrentAuthority = "owner" + bad + "one"
			case "version":
				a.ExpectedVersion = "version" + bad + "one"
			}
			if _, err := Digest(a); !errors.Is(err, ErrInvalidAuthorization) {
				t.Fatalf("field=%s rune=%q accepted: %v", field, bad, err)
			}
		}
	}
	// Printable internationalized reasons and human-readable spaces remain valid.
	a := approval5338()
	a.Reason = "Compromiso de llave - revisi\u00f3n externa"
	a.Actor = "revisor principal"
	if _, err := Digest(a); err != nil {
		t.Fatalf("legitimate unicode reason refused: %v", err)
	}
}

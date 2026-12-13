package revocationauthority

import (
	"errors"
	"testing"
)

func TestSignedApproval5468RejectsUnicodeNoncharacters(t *testing.T) {
	for _, bad := range []rune{'\ufdd0', '\ufdef', '\ufffe', '\uffff', '\U0001fffe', '\U0010ffff'} {
		for _, field := range []string{"actor", "reason", "nonce", "token", "authority", "version"} {
			a := approval5338()
			switch field {
			case "actor":
				a.Actor += string(bad)
			case "reason":
				a.Reason += string(bad)
			case "nonce":
				a.Nonce += string(bad)
			case "token":
				a.TokenID += string(bad)
			case "authority":
				a.CurrentAuthority += string(bad)
			case "version":
				a.ExpectedVersion += string(bad)
			}
			if _, err := Digest(a); !errors.Is(err, ErrInvalidAuthorization) {
				t.Fatalf("field=%s noncharacter=%U: %v", field, bad, err)
			}
		}
	}
	a := approval5338()
	a.Reason = "revisión \x1f" // ordinary control still rejected
	if _, err := Digest(a); !errors.Is(err, ErrInvalidAuthorization) {
		t.Fatalf("control accepted: %v", err)
	}
	a.Reason = "revisión externa 🙂"
	if _, err := Digest(a); err != nil {
		t.Fatalf("valid text rejected: %v", err)
	}
}

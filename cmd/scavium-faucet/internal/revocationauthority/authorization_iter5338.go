// Package revocationauthority validates independently signed authorizations
// for a future extraordinary revocation flow. Verification alone does not
// mutate a token: the caller must enforce durable nonce consumption, version
// fencing, approval policy and atomic audit in a single SQLite transaction.
package revocationauthority

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidAuthorization = errors.New("extraordinary revocation: invalid authorization")
	ErrExpiredAuthorization = errors.New("extraordinary revocation: expired authorization")
	ErrInvalidSignature     = errors.New("extraordinary revocation: invalid independent signature")
)

// Authorization binds an approval to one exact token state and one intended
// transition. Nonce identifies a single consumable approval. This type is
// deliberately not accepted by the HTTP router until the durable replay guard
// and atomic audit contract have been implemented.
type Authorization struct {
	TokenID          string    `json:"token_id"`
	ChainID          uint64    `json:"chain_id"`
	ExpectedVersion  string    `json:"expected_version"`
	CurrentAuthority string    `json:"current_authority"`
	Actor            string    `json:"actor"`
	Reason           string    `json:"reason"`
	Nonce            string    `json:"nonce"`
	IssuedAt         time.Time `json:"issued_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}

const signatureDomain = "scavium-faucet/extraordinary-token-revocation/v1"
const maxAuthorizationLifetime = 15 * time.Minute

// Digest produces a canonical, domain-separated, length-prefixed digest. It
// never concatenates unframed fields; hence field boundaries cannot collide.
func Digest(a Authorization) ([32]byte, error) {
	var zero [32]byte
	if err := validate(a); err != nil {
		return zero, err
	}
	fields := []string{signatureDomain, a.TokenID, strconv.FormatUint(a.ChainID, 10), a.ExpectedVersion, a.CurrentAuthority,
		a.Actor, a.Reason, a.Nonce, a.IssuedAt.UTC().Format(time.RFC3339Nano), a.ExpiresAt.UTC().Format(time.RFC3339Nano)}
	h := sha256.New()
	var size [4]byte
	for _, field := range fields {
		binary.BigEndian.PutUint32(size[:], uint32(len(field)))
		_, _ = h.Write(size[:])
		_, _ = h.Write([]byte(field))
	}
	var digest [32]byte
	copy(digest[:], h.Sum(nil))
	return digest, nil
}

func validate(a Authorization) error {
	// Reject whitespace normalization and control characters rather than
	// signing a value whose meaning could change in a downstream adapter.
	for _, value := range []string{a.TokenID, a.ExpectedVersion, a.CurrentAuthority,
		a.Actor, a.Reason, a.Nonce} {
		if value == "" || len(value) > 1024 || !utf8.ValidString(value) || strings.TrimSpace(value) != value {
			return ErrInvalidAuthorization
		}
		for _, ch := range value {
			// 5441: reject invisible/bidirectional format controls and Unicode
			// line separators; they can alter the meaning of signed actor,
			// nonce or reason in human-facing approval/audit displays.
			if unicode.IsControl(ch) || unicode.Is(unicode.Cf, ch) || unicode.Is(unicode.Zl, ch) || unicode.Is(unicode.Zp, ch) || isUnicodeNoncharacter5468(ch) {
				return ErrInvalidAuthorization
			}
		}
	}
	if len(a.Nonce) > 128 || len(a.TokenID) > 256 || len(a.ExpectedVersion) > 128 ||
		len(a.CurrentAuthority) > 256 || len(a.Actor) > 256 || len(a.Reason) > 512 ||
		a.ChainID == 0 || a.IssuedAt.IsZero() || a.ExpiresAt.IsZero() || !a.ExpiresAt.After(a.IssuedAt) || a.ExpiresAt.Sub(a.IssuedAt) > maxAuthorizationLifetime {
		return ErrInvalidAuthorization
	}
	return nil
}

// Verify requires an independent Ed25519 key, not an administrative bearer
// token. It is intentionally side-effect free: acceptance is not permission
// to execute until the durable nonce is atomically consumed with the change.
func Verify(key ed25519.PublicKey, a Authorization, signature []byte, now time.Time) error {
	if len(key) != ed25519.PublicKeySize || len(signature) != ed25519.SignatureSize || now.IsZero() {
		return ErrInvalidAuthorization
	}
	digest, err := Digest(a)
	if err != nil {
		return err
	}
	if now.Before(a.IssuedAt) {
		return ErrInvalidAuthorization
	}
	if !now.Before(a.ExpiresAt) {
		return ErrExpiredAuthorization
	}
	if !ed25519.Verify(key, digest[:], signature) {
		return ErrInvalidSignature
	}
	return nil
}

// CurrentState is an independently loaded SQLite snapshot, not information
// taken from the signed approval request. The caller must reload this state
// under the same transaction that consumes the nonce and audits the mutation.
type CurrentState struct {
	TokenID   string
	ChainID   uint64
	Version   string
	Authority string
}

// VerifyForState prohibits approving a different token, network, version or
// authority than the exact state signed by the independent approver. No state
// changes or audit writes occur in this function.
func VerifyForState(key ed25519.PublicKey, a Authorization, signature []byte, now time.Time, state CurrentState) error {
	if state.TokenID != a.TokenID || state.ChainID != a.ChainID ||
		state.Version != a.ExpectedVersion || state.Authority != a.CurrentAuthority {
		return ErrInvalidAuthorization
	}
	return Verify(key, a, signature, now)
}

// isUnicodeNoncharacter5468 excludes scalar values permanently reserved as
// noncharacters by Unicode. They can otherwise survive UTF-8/JSON decoding
// while being invisible or inconsistently rendered in approval/audit displays.
func isUnicodeNoncharacter5468(ch rune) bool {
	return ch >= 0xfdd0 && ch <= 0xfdef || ch <= utf8.MaxRune && ch&0xfffe == 0xfffe
}

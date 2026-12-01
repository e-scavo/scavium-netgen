package revocationauthority

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

func approval5338() Authorization {
	return Authorization{
		TokenID: "token-1", ChainID: 31337, ExpectedVersion: "version-5", CurrentAuthority: "0xabc123",
		Actor: "security-officer", Reason: "verified compromise", Nonce: "approval-0001",
		IssuedAt: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC), ExpiresAt: time.Date(2030, 1, 1, 0, 10, 0, 0, time.UTC),
	}
}

func TestExtraordinaryAuthorization5338IndependentSignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a := approval5338()
	digest, err := Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	signature := ed25519.Sign(priv, digest[:])
	now := a.ExpiresAt.Add(-time.Minute)
	if err := Verify(pub, a, signature, now); err != nil {
		t.Fatal(err)
	}
	for name, update := range map[string]func(*Authorization){
		"token":     func(a *Authorization) { a.TokenID = "token-2" },
		"chain":     func(a *Authorization) { a.ChainID = 1 },
		"issued":    func(a *Authorization) { a.IssuedAt = a.IssuedAt.Add(time.Second) },
		"version":   func(a *Authorization) { a.ExpectedVersion = "version-6" },
		"authority": func(a *Authorization) { a.CurrentAuthority = "0xdef" },
		"actor":     func(a *Authorization) { a.Actor = "other" },
		"reason":    func(a *Authorization) { a.Reason = "other" },
		"nonce":     func(a *Authorization) { a.Nonce = "approval-0002" },
		"expiry":    func(a *Authorization) { a.ExpiresAt = a.ExpiresAt.Add(time.Minute) },
	} {
		t.Run(name, func(t *testing.T) {
			mutated := a
			update(&mutated)
			if !errors.Is(Verify(pub, mutated, signature, now), ErrInvalidSignature) {
				t.Fatal("signature replay accepted across changed authorization")
			}
		})
	}
	if err := Verify(pub, a, signature, a.ExpiresAt); !errors.Is(err, ErrExpiredAuthorization) {
		t.Fatalf("expiry: %v", err)
	}
	other, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(other, a, signature, now); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("other authority: %v", err)
	}
	if err := Verify(nil, a, signature, now); !errors.Is(err, ErrInvalidAuthorization) {
		t.Fatalf("missing authority: %v", err)
	}
}

func TestExtraordinaryAuthorization5339MalformedInputsAndBoundaries(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	good := approval5338()
	digest, _ := Digest(good)
	signature := ed25519.Sign(priv, digest[:])
	now := good.ExpiresAt.Add(-time.Second)
	cases := map[string]func(*Authorization){
		"empty-token":     func(a *Authorization) { a.TokenID = "" },
		"empty-reason":    func(a *Authorization) { a.Reason = "" },
		"empty-nonce":     func(a *Authorization) { a.Nonce = "" },
		"whitespace":      func(a *Authorization) { a.Actor = " operator" },
		"control":         func(a *Authorization) { a.Reason = "bad\nreason" },
		"oversized-nonce": func(a *Authorization) { a.Nonce = string(make([]byte, 129)) },
		"missing-chain":   func(a *Authorization) { a.ChainID = 0 },
		"too-long":        func(a *Authorization) { a.ExpiresAt = a.IssuedAt.Add(time.Hour) },
		"reversed-expiry": func(a *Authorization) { a.ExpiresAt = a.IssuedAt },
		"zero-time":       func(a *Authorization) { a.ExpiresAt = time.Time{} },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			a := good
			change(&a)
			if _, err := Digest(a); !errors.Is(err, ErrInvalidAuthorization) {
				t.Fatalf("digest: %v", err)
			}
			if err := Verify(pub, a, signature, now); !errors.Is(err, ErrInvalidAuthorization) {
				t.Fatalf("verify: %v", err)
			}
		})
	}
	if err := Verify(pub, good, nil, now); !errors.Is(err, ErrInvalidAuthorization) {
		t.Fatalf("signature length: %v", err)
	}
	// Same approval and instant encoded in different UTC offsets sign alike.
	a := good
	a.ExpiresAt = good.ExpiresAt.In(time.FixedZone("offset", 2*3600))
	offsetDigest, err := Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	if offsetDigest != digest {
		t.Fatal("timezone-dependent digest")
	}
}

func TestExtraordinaryAuthorization5340StateFencing(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a := approval5338()
	digest, err := Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(priv, digest[:])
	now := a.IssuedAt.Add(time.Minute)
	state := CurrentState{TokenID: a.TokenID, ChainID: a.ChainID, Version: a.ExpectedVersion, Authority: a.CurrentAuthority}
	if err := VerifyForState(pub, a, sig, now, state); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*CurrentState){
		"other-token":     func(s *CurrentState) { s.TokenID = "other" },
		"other-chain":     func(s *CurrentState) { s.ChainID++ },
		"newer-version":   func(s *CurrentState) { s.Version = "newer" },
		"other-authority": func(s *CurrentState) { s.Authority = "other" },
	} {
		t.Run(name, func(t *testing.T) {
			mutated := state
			change(&mutated)
			if err := VerifyForState(pub, a, sig, now, mutated); !errors.Is(err, ErrInvalidAuthorization) {
				t.Fatalf("unexpected result %v", err)
			}
		})
	}
}

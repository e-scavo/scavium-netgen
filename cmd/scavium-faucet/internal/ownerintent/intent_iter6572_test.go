package ownerintent

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type vector6572 struct {
	Challenge        Challenge                           `json:"challenge"`
	CanonicalIntent  string                              `json:"canonical_intent_hex"`
	CanonicalRequest string                              `json:"canonical_request_hex"`
	EIP191Digest     string                              `json:"eip191_digest"`
	Signature        string                              `json:"signature"`
	Address          string                              `json:"recovered_address"`
	Generic          struct{ Message, Signature string } `json:"generic_proof_setup"`
}

func vectors6572(t *testing.T) map[string]vector6572 {
	t.Helper()
	raw, e := os.ReadFile("testdata/contract6572.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Vectors map[string]vector6572 `json:"intent_vectors"`
	}
	if e = json.Unmarshal(raw, &fixture); e != nil {
		t.Fatal(e)
	}
	if len(fixture.Vectors) != 10 {
		t.Fatal("fixture vector count")
	}
	return fixture.Vectors
}
func TestIter6572LP1FrozenVectors(t *testing.T) {
	for name, v := range vectors6572(t) {
		t.Run(name, func(t *testing.T) {
			c := v.Challenge
			if e := c.Validate(); e != nil {
				t.Fatal(e)
			}
			r, h, e := c.Intent.Bytes()
			if e != nil || hex.EncodeToString(r) != v.CanonicalRequest || hex.EncodeToString(h) != v.CanonicalIntent {
				t.Fatal("LP1 bytes differ from normative fixture", e)
			}
			if "0x"+hex.EncodeToString(accounts.TextHash([]byte(c.Message))) != v.EIP191Digest {
				t.Fatal("EIP191 digest mismatch")
			}
			at, _ := ParseTime(c.IssuedAt)
			if e = c.VerifySignature(c.Intent, v.Signature, c.Intent["audience"], c.Intent["chain_id"], common.HexToAddress(v.Address), at); e != nil {
				t.Fatal(e)
			}
			if e = c.VerifySignature(c.Intent, v.Generic.Signature, c.Intent["audience"], c.Intent["chain_id"], common.HexToAddress(v.Address), at); !errors.Is(e, ErrInvalidProof) {
				t.Fatal("generic proof accepted", e)
			}
			expiry, _ := ParseTime(c.ExpiresAt)
			if c.VerifySignature(c.Intent, v.Signature, c.Intent["audience"], c.Intent["chain_id"], common.HexToAddress(v.Address), expiry) == nil {
				t.Fatal("expired proof accepted")
			}
		})
	}
}
func TestIter6572LP1SubstitutionAndCanonicality(t *testing.T) {
	v := vectors6572(t)["token_enable_verified"]
	c := v.Challenge
	at, _ := ParseTime(c.IssuedAt)
	owner := common.HexToAddress(v.Address)
	for k, val := range c.Intent {
		t.Run(k, func(t *testing.T) {
			changed := c.Intent.Clone()
			changed[k] = val + "x"
			if c.VerifySignature(changed, v.Signature, c.Intent["audience"], c.Intent["chain_id"], owner, at) == nil {
				t.Fatal("substitution accepted")
			}
		})
	}
	for _, tc := range []struct{ name, sig string }{{"missing prefix", v.Signature[2:]}, {"whitespace", v.Signature + " "}, {"wrong v", v.Signature[:130] + "02"}, {"truncated", v.Signature[:130]}} {
		t.Run(tc.name, func(t *testing.T) {
			if c.VerifySignature(c.Intent, tc.sig, c.Intent["audience"], c.Intent["chain_id"], owner, at) == nil {
				t.Fatal("noncanonical signature")
			}
		})
	}
	raw, _ := hex.DecodeString(v.Signature[2:])
	s := new(big.Int).SetBytes(raw[32:64])
	s.Sub(crypto.S256().Params().N, s).FillBytes(raw[32:64])
	if raw[64] >= 27 {
		raw[64] -= 27
	}
	raw[64] ^= 1
	if c.VerifySignature(c.Intent, "0x"+hex.EncodeToString(raw), c.Intent["audience"], c.Intent["chain_id"], owner, at) == nil {
		t.Fatal("high-s signature")
	}
	for _, m := range []func(*Challenge){func(c *Challenge) { c.Message += "\n" }, func(c *Challenge) { c.ProofType = "generic" }, func(c *Challenge) { c.Nonce = strings.Repeat("a", 64) }, func(c *Challenge) { c.Generation = "2" }, func(c *Challenge) { c.ExpiresAt = "2026-12-15T00:00:00Z" }} {
		bad := c
		m(&bad)
		if bad.VerifySignature(bad.Intent, v.Signature, bad.Intent["audience"], bad.Intent["chain_id"], owner, at) == nil {
			t.Fatal("modified envelope accepted")
		}
	}
}
func TestIter6572DepositRenewalDigest(t *testing.T) {
	v := vectors6572(t)
	a, b := v["deposit_erc20_original"].Challenge, v["deposit_erc20_renewed"].Challenge
	if a.RequestSHA256 != b.RequestSHA256 || a.IntentSHA256 == b.IntentSHA256 {
		t.Fatal("renewal invariant")
	}
	for _, k := range []string{"origin_policy_id", "asset", "resource_id"} {
		i := b.Intent.Clone()
		if k == "asset" {
			i[k] = "scv"
		} else if k == "origin_policy_id" {
			i[k] = "pol_" + strings.Repeat("f", 32)
		} else {
			i[k] = "different"
		}
		r, _, e := i.Digests()
		if e != nil || r == a.RequestSHA256 {
			t.Fatal("attribution not bound", k, e)
		}
	}
}
func TestIter6572NewChallengeAndStrictJSON(t *testing.T) {
	i := vectors6572(t)["deposit_erc20_original"].Challenge.Intent
	expiry, _ := ParseTime(i["policy_expires_at"])
	a, e := NewChallenge(i, 2, expiry.Add(-time.Second))
	if e != nil || a.ExpiresAt != i["policy_expires_at"] || !a.PreviousFenced {
		t.Fatal(a, e)
	}
	b, e := NewChallenge(i, 2, expiry.Add(-time.Second))
	if e != nil || a.ID == b.ID || a.Nonce == b.Nonce {
		t.Fatal("nonce reused")
	}
	if _, e = NewChallenge(i, 1, expiry); e == nil {
		t.Fatal("expired policy accepted")
	}
	for _, raw := range []string{`{"x":"a","x":"b"}`, `{"x":"a","\u0078":"b"}`, `{"x":null}`, `{"x":"\ud800"}`, `{"x":"\udc00"}`, `{"x":"\ud800\u0041"}`, `{"x":"\u000a"}`, `{"x":[]}`, `{"x":{}} {}`, `[]`, `{"x":"` + string([]byte{0xff}) + `"}`} {
		var dst map[string]string
		if StrictJSON([]byte(raw), &dst) == nil {
			t.Fatalf("invalid JSON accepted: %q", raw)
		}
	}
	var dst map[string]string
	if e := StrictJSON([]byte(`{"x":"\ud83d\ude00","y":"\\ud800"}`), &dst); e != nil || dst["x"] != "😀" || dst["y"] != `\ud800` {
		t.Fatal(dst, e)
	}
}

func TestIter6572FrozenNegativeVectors(t *testing.T) {
	raw, e := os.ReadFile("testdata/contract6572.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		Negative []struct {
			Name      string            `json:"name"`
			Base      string            `json:"base_vector"`
			Change    Intent            `json:"change_intent"`
			Challenge map[string]string `json:"change_challenge"`
			Generic   bool              `json:"use_generic_proof"`
			AsOf      string            `json:"as_of"`
			Consumed  bool              `json:"proof_consumed"`
			Duplicate string            `json:"duplicate_member"`
			Signature string            `json:"signature_override"`
			Status    int               `json:"expected_http"`
		} `json:"negative_vectors"`
	}
	if e = json.Unmarshal(raw, &f); e != nil || len(f.Negative) != 26 {
		t.Fatal(len(f.Negative), e)
	}
	v := vectors6572(t)
	for _, n := range f.Negative {
		// The replay vector is covered by the real SQLite admission/commit tests,
		// never simulated as a stateless signature rejection.
		if n.Consumed {
			continue
		}
		t.Run(n.Name, func(t *testing.T) {
			b, ok := v[n.Base]
			if !ok {
				t.Fatal("unknown base vector")
			}
			c := b.Challenge
			i := c.Intent.Clone()
			sig := b.Signature
			at, _ := ParseTime(c.IssuedAt)
			for k, x := range n.Change {
				i[k] = x
			}
			for k, x := range n.Challenge {
				if k != "nonce" {
					t.Fatal("unimplemented fixture field", k)
				}
				c.Nonce = x
			}
			if n.Generic {
				sig = b.Generic.Signature
			}
			if n.Signature != "" {
				sig = n.Signature
			}
			if n.AsOf != "" {
				at, e = ParseTime(n.AsOf)
				if e != nil {
					t.Fatal(e)
				}
			}
			if n.Duplicate != "" {
				data, e := json.Marshal(i)
				if e != nil {
					t.Fatal(e)
				}
				data = append(data[:len(data)-1], []byte(`,"`+n.Duplicate+`":"duplicate"}`)...)
				var dst Intent
				if StrictJSON(data, &dst) == nil {
					t.Fatal("duplicate accepted")
				}
				return
			}
			if n.Status == 400 {
				if i.Validate() == nil {
					t.Fatal("invalid intent accepted")
				}
				return
			}
			if n.Status != 401 {
				t.Fatal("unknown fixture status", n.Status)
			}
			if c.VerifySignature(i, sig, b.Challenge.Intent["audience"], b.Challenge.Intent["chain_id"], common.HexToAddress(b.Address), at) == nil {
				t.Fatal("invalid proof accepted")
			}
		})
	}
}

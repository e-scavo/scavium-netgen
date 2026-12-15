// Package ownerintent implements the frozen 6572-r2 authorization encoding.
// This package is independent of storage and transport. A valid signature is
// NOT sufficient to authorize a business write: the caller must reconstruct
// the intent from trusted state and enforce the durable generation fence.
package ownerintent

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"scavium-netgen/cmd/scavium-faucet/internal/walletproof"

	"github.com/ethereum/go-ethereum/common"
)

const Protocol = "scavium-faucet-owner-intent/6572"
const ProofType = "owner_intent_eip191_6572"
const Encoding = "SCAVIUM-INTENT-LP1"
const TTL = 120 * time.Second
const ExecutionBudget = 25 * time.Second

var ErrInvalidIntent = errors.New("invalid owner intent")
var ErrInvalidProof = errors.New("invalid wallet intent proof")

// Intent values are exclusively strings; no JSON number conversion is used.
type Intent map[string]string

var baseFields = strings.Fields("protocol audience chain_id owner_address operation resource_type resource_id request_key token_id registration_id token_contract token_type decimals amount_wei daily_budget_wei")
var opFields = map[string][]string{
	"campaign_create":          strings.Fields("name scope budget_wei enabled starts_at ends_at expected_token_version"),
	"campaign_update":          strings.Fields("name scope budget_wei enabled starts_at ends_at expected_updated_at expected_version expected_token_version"),
	"campaign_disable":         strings.Fields("expected_version expected_token_version"),
	"token_enable_verified":    strings.Fields("expected_version campaign_id expected_campaign_version"),
	"campaign_enable_verified": strings.Fields("expected_version expected_token_version"),
	"token_disable":            strings.Fields("expected_version"),
	"funding_deposit":          strings.Fields("asset tx_hash origin_policy_id policy_id policy_revision policy_expires_at erc20_recipient scv_recipient min_canonical_confirmations"),
}
var (
	idPattern        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$`)
	keyPattern       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~-]{0,127}$`)
	hashPattern      = regexp.MustCompile(`^0x[0-9a-f]{64}$`)
	addressPattern   = regexp.MustCompile(`^0x[0-9a-f]{40}$`)
	versionPattern   = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	digestPattern    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	decimalPattern   = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
	policyPattern    = regexp.MustCompile(`^pol_[0-9a-f]{32}$`)
	challengePattern = regexp.MustCompile(`^wch_int_[0-9a-f]{32}$`)
	audiencePattern  = regexp.MustCompile(`^https://[a-z0-9.-]+(:[0-9]+)?$`)
	signaturePattern = regexp.MustCompile(`^0x[0-9a-fA-F]{130}$`)
)

func ValidKey(k string) bool {
	return keyPattern.MatchString(k) || (strings.HasPrefix(k, "deposit:") && hashPattern.MatchString(strings.TrimPrefix(k, "deposit:")))
}
func ValidAudience(s string) bool {
	if !audiencePattern.MatchString(s) {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.Port() == "443" {
		return false
	}
	if p := u.Port(); p != "" {
		n, e := strconv.ParseUint(p, 10, 16)
		if e != nil || n == 0 || strconv.FormatUint(n, 10) != p {
			return false
		}
	}
	return true
}
func decimal(s string) (*big.Int, bool) {
	if len(s) > 78 || !decimalPattern.MatchString(s) {
		return nil, false
	}
	n, ok := new(big.Int).SetString(s, 10)
	return n, ok && n.BitLen() <= 256
}
func ParseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil || t.UTC().Format(time.RFC3339Nano) != s {
		return time.Time{}, ErrInvalidIntent
	}
	return t.UTC(), nil
}
func cleanText(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 32 || r >= 127 && r <= 159 {
			return false
		}
	}
	return true
}
func white(r rune) bool {
	return r == 0x20 || r == 0xa0 || r == 0x1680 || (r >= 0x2000 && r <= 0x200a) || r == 0x2028 || r == 0x2029 || r == 0x202f || r == 0x205f || r == 0x3000
}
func validAddress(s string) bool {
	return addressPattern.MatchString(s) && common.HexToAddress(s) != (common.Address{})
}
func fail(field string) error { return fmt.Errorf("%w: %s", ErrInvalidIntent, field) }

func (i Intent) Clone() Intent {
	out := make(Intent, len(i))
	for k, v := range i {
		out[k] = v
	}
	return out
}
func (i Intent) Validate() error {
	extra, ok := opFields[i["operation"]]
	if !ok {
		return fail("operation")
	}
	if len(i) != len(baseFields)+len(extra) {
		return fail("schema")
	}
	for _, k := range append(append([]string{}, baseFields...), extra...) {
		v, ok := i[k]
		if !ok || !cleanText(v) {
			return fail(k)
		}
	}
	if i["protocol"] != Protocol || i["token_type"] != "erc20" || !ValidAudience(i["audience"]) {
		return fail("protocol/audience/type")
	}
	kind := "campaign"
	if strings.HasPrefix(i["operation"], "token_") {
		kind = "token"
	}
	if i["resource_type"] != kind || kind == "token" && i["resource_id"] != i["token_id"] {
		return fail("resource")
	}
	for _, k := range []string{"token_id", "registration_id", "resource_id", "campaign_id"} {
		if v, ok := i[k]; ok && !idPattern.MatchString(v) {
			return fail(k)
		}
	}
	for _, k := range []string{"owner_address", "token_contract", "erc20_recipient", "scv_recipient"} {
		if v, ok := i[k]; ok && !validAddress(v) {
			return fail(k)
		}
	}
	for _, k := range []string{"chain_id", "decimals", "amount_wei", "daily_budget_wei", "budget_wei", "min_canonical_confirmations"} {
		if v, ok := i[k]; ok {
			n, valid := decimal(v)
			if !valid {
				return fail(k)
			}
			switch k {
			case "chain_id", "amount_wei", "budget_wei":
				if n.Sign() == 0 {
					return fail(k)
				}
			case "decimals":
				if n.BitLen() > 8 {
					return fail(k)
				}
			case "min_canonical_confirmations":
				if n.Sign() == 0 || n.BitLen() > 53 {
					return fail(k)
				}
			}
		}
	}
	for _, k := range []string{"expected_version", "expected_campaign_version", "expected_token_version", "policy_revision"} {
		if v, ok := i[k]; ok && !versionPattern.MatchString(v) {
			return fail(k)
		}
	}
	for _, k := range []string{"expected_updated_at", "policy_expires_at", "starts_at", "ends_at"} {
		if v, ok := i[k]; ok && !(v == "" && (k == "starts_at" || k == "ends_at")) {
			if _, err := ParseTime(v); err != nil {
				return fail(k)
			}
		}
	}
	if i["operation"] == "campaign_create" || i["operation"] == "campaign_update" {
		n := i["name"]
		if n == "" || strings.TrimFunc(n, white) != n || strings.TrimSpace(n) != n {
			return fail("name")
		}
		s := i["scope"]
		if s != "public" && s != "invite" && s != "allowlist" || i["enabled"] != "false" {
			return fail("scope/enabled")
		}
	}
	if i["operation"] == "funding_deposit" {
		if (i["asset"] != "erc20" && i["asset"] != "scv") || !hashPattern.MatchString(i["tx_hash"]) || i["tx_hash"] == "0x"+strings.Repeat("0", 64) || i["request_key"] != "deposit:"+i["tx_hash"] || !policyPattern.MatchString(i["origin_policy_id"]) || !policyPattern.MatchString(i["policy_id"]) {
			return fail("deposit identity")
		}
	} else if !keyPattern.MatchString(i["request_key"]) {
		return fail("request_key")
	}
	return nil
}

func lp1(i Intent) []byte {
	keys := make([]string, 0, len(i))
	for k := range i {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("SCAVIUM-FAUCET-INTENT-LP1\n")
	for _, k := range keys {
		v := i[k]
		b.WriteString(strconv.Itoa(len(k)))
		b.WriteByte(':')
		b.WriteString(k)
		b.WriteString(strconv.Itoa(len(v)))
		b.WriteByte(':')
		b.WriteString(v)
	}
	return []byte(b.String())
}
func (i Intent) Bytes() (request, full []byte, err error) {
	if err = i.Validate(); err != nil {
		return nil, nil, err
	}
	full = lp1(i)
	request = full
	if i["operation"] == "funding_deposit" {
		logical := Intent{}
		for _, k := range append(append([]string{}, baseFields...), "asset", "tx_hash", "origin_policy_id") {
			logical[k] = i[k]
		}
		request = lp1(logical)
	}
	return
}
func (i Intent) Digests() (request, full string, err error) {
	a, b, e := i.Bytes()
	if e != nil {
		return "", "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(a)), fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

type Challenge struct {
	ID             string `json:"challenge_id"`
	ProofType      string `json:"proof_type"`
	Intent         Intent `json:"intent"`
	RequestSHA256  string `json:"request_sha256"`
	IntentSHA256   string `json:"intent_sha256"`
	Generation     string `json:"attempt_generation"`
	PreviousFenced bool   `json:"previous_generation_fenced"`
	Nonce          string `json:"nonce"`
	IssuedAt       string `json:"issued_at"`
	ExpiresAt      string `json:"expires_at"`
	Message        string `json:"message"`
}

func (c Challenge) BuildMessage() string {
	i := c.Intent
	return strings.Join([]string{"SCAVIUM Faucet owner intent v6572", "Audience: " + i["audience"], "Chain ID: " + i["chain_id"], "Owner: " + i["owner_address"], "Operation: " + i["operation"], "Resource: " + i["resource_type"] + ":" + i["resource_id"], "Request key: " + i["request_key"], "Request SHA256: " + c.RequestSHA256, "Intent SHA256: " + c.IntentSHA256, "Attempt: " + c.Generation, "Challenge ID: " + c.ID, "Nonce: " + c.Nonce, "Issued at: " + c.IssuedAt, "Expires at: " + c.ExpiresAt}, "\n")
}
func (c Challenge) Validate() error {
	r, h, e := c.Intent.Digests()
	if e != nil || r != c.RequestSHA256 || h != c.IntentSHA256 || c.ProofType != ProofType || !challengePattern.MatchString(c.ID) || !digestPattern.MatchString(c.Nonce) || !digestPattern.MatchString(c.RequestSHA256) || !digestPattern.MatchString(c.IntentSHA256) {
		return ErrInvalidProof
	}
	gen, err := strconv.ParseUint(c.Generation, 10, 63)
	if err != nil || gen == 0 || strconv.FormatUint(gen, 10) != c.Generation || c.PreviousFenced != (gen > 1) {
		return ErrInvalidProof
	}
	start, e := ParseTime(c.IssuedAt)
	end, e2 := ParseTime(c.ExpiresAt)
	if e != nil || e2 != nil || !end.After(start) || end.Sub(start) > TTL {
		return ErrInvalidProof
	}
	if c.Intent["operation"] == "funding_deposit" {
		p, e := ParseTime(c.Intent["policy_expires_at"])
		if e != nil || end.After(p) {
			return ErrInvalidProof
		}
	}
	if c.Message != c.BuildMessage() {
		return ErrInvalidProof
	}
	return nil
}
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	return hex.EncodeToString(b), err
}
func NewChallenge(i Intent, generation int64, now time.Time) (Challenge, error) {
	r, h, e := i.Digests()
	if e != nil || generation <= 0 {
		return Challenge{}, ErrInvalidIntent
	}
	id, e := randomHex(16)
	if e != nil {
		return Challenge{}, e
	}
	nonce, e := randomHex(32)
	if e != nil {
		return Challenge{}, e
	}
	now = now.UTC()
	end := now.Add(TTL)
	if i["operation"] == "funding_deposit" {
		p, _ := ParseTime(i["policy_expires_at"])
		if p.Before(end) {
			end = p
		}
	}
	c := Challenge{ID: "wch_int_" + id, ProofType: ProofType, Intent: i.Clone(), RequestSHA256: r, IntentSHA256: h, Generation: strconv.FormatInt(generation, 10), PreviousFenced: generation > 1, Nonce: nonce, IssuedAt: now.Format(time.RFC3339Nano), ExpiresAt: end.Format(time.RFC3339Nano)}
	c.Message = c.BuildMessage()
	return c, c.Validate()
}

// VerifySignature binds the received signature to the independently rebuilt
// intent, effective deployment audience/network and owner. No business state
// authorization is implied; callers must enforce the writer fence.
func (c Challenge) VerifySignature(rebuilt Intent, signature, audience, chainID string, owner common.Address, now time.Time) error {
	if c.Validate() != nil || owner == (common.Address{}) || c.Intent["owner_address"] != strings.ToLower(owner.Hex()) || c.Intent["audience"] != audience || c.Intent["chain_id"] != chainID || !signaturePattern.MatchString(signature) {
		return ErrInvalidProof
	}
	start, _ := ParseTime(c.IssuedAt)
	end, _ := ParseTime(c.ExpiresAt)
	if now.Before(start) || !now.Before(end) {
		return ErrInvalidProof
	}
	r, h, e := rebuilt.Digests()
	if e != nil || r != c.RequestSHA256 || h != c.IntentSHA256 {
		return ErrInvalidProof
	}
	// Compare actual LP1 bytes in addition to the digest.
	_, a, _ := rebuilt.Bytes()
	_, b, _ := c.Intent.Bytes()
	if !bytes.Equal(a, b) {
		return ErrInvalidProof
	}
	recovered, e := walletproof.RecoverPersonalSigner(c.Message, signature)
	if e != nil || recovered != owner {
		return ErrInvalidProof
	}
	return nil
}

// StrictJSON rejects lossy encodings before encoding/json can replace invalid
// UTF-8/surrogates, null, duplicate members or ambiguous escaped member names.
// It is for the new managed schemas, not the historical JSON contracts.
func StrictJSON(raw []byte, dst any) error {
	if len(raw) == 0 || len(raw) > 65536 || !utf8.Valid(raw) || bytes.HasPrefix(raw, []byte{0xef, 0xbb, 0xbf}) {
		return ErrInvalidIntent
	}
	// Detect surrogate pairs inside JSON strings, accounting for escaped slash.
	for i := 0; i < len(raw); i++ {
		if raw[i] != '"' {
			continue
		}
		for i++; i < len(raw) && raw[i] != '"'; i++ {
			if raw[i] != '\\' {
				continue
			}
			i++
			if i >= len(raw) {
				return ErrInvalidIntent
			}
			if raw[i] != 'u' {
				continue
			}
			if i+4 >= len(raw) {
				return ErrInvalidIntent
			}
			v, e := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
			if e != nil {
				return ErrInvalidIntent
			}
			i += 4
			if v >= 0xdc00 && v <= 0xdfff {
				return ErrInvalidIntent
			}
			if v >= 0xd800 && v <= 0xdbff {
				if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
					return ErrInvalidIntent
				}
				w, e := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
				if e != nil || w < 0xdc00 || w > 0xdfff {
					return ErrInvalidIntent
				}
				i += 6
			}
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 16 {
			return ErrInvalidIntent
		}
		tok, e := d.Token()
		if e != nil || tok == nil {
			return ErrInvalidIntent
		}
		if s, ok := tok.(string); ok && !cleanText(s) {
			return ErrInvalidIntent
		}
		switch tok {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				k, e := d.Token()
				s, ok := k.(string)
				if e != nil || !ok || seen[s] || !cleanText(s) {
					return ErrInvalidIntent
				}
				seen[s] = true
				if e := walk(depth + 1); e != nil {
					return e
				}
			}
			end, e := d.Token()
			if e != nil || end != json.Delim('}') {
				return ErrInvalidIntent
			}
		case json.Delim('['):
			return ErrInvalidIntent
		}
		return nil
	}
	if len(bytes.TrimSpace(raw)) == 0 || bytes.TrimSpace(raw)[0] != '{' || walk(0) != nil {
		return ErrInvalidIntent
	}
	if _, e := d.Token(); e != io.EOF {
		return ErrInvalidIntent
	}
	// Callers use exact map schemas to reject case-insensitive struct field aliases.
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if e := d.Decode(dst); e != nil {
		return ErrInvalidIntent
	}
	return nil
}

package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// handleVerifiedRevocation5352 is a separate, fail-closed, opt-in endpoint.
// A normal admin bearer alone CANNOT revoke: a fresh independent signed
// approval is required and SQLite consumes its nonce within the mutation.
// The approval private key must never be present on the faucet server.
func handleVerifiedRevocation5352(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 5377: never allow an intermediary to cache the outcome of an
		// independently signed administrative revocation request.
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if deps.ExtraordinaryRevocationStore == nil || len(deps.ExtraordinaryApproverKey) != ed25519.PublicKeySize || deps.ExtraordinaryChainID == 0 {
			WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_disabled", "independent approval is not configured", nil)
			return
		}
		// 5457: fail closed before consuming any bytes from a canceled request.
		// Keep the later post-signature check: cancellation may occur while
		// the body is decoded or while the approval signature is verified.
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_unavailable", "request canceled before durable revocation", nil)
			return
		}
		// 5447: a privileged signed mutation must explicitly declare its JSON
		// wire format; a missing Content-Type must not be interpreted as JSON.
		if !requireExtraordinaryJSONContentType5447(w, r) {
			return
		}
		// 5437: this endpoint verifies signatures over canonical JSON. It never
		// decompresses HTTP bodies. Reject advertised content transformations,
		// including case-variant and duplicated Content-Encoding fields, so
		// proxies and the Faucet cannot interpret different payloads.
		if !requireIdentityEncoding5437(w, r) {
			return
		}
		var request struct {
			Approval  revocationauthority.Authorization `json:"approval"`
			Signature string                            `json:"signature"`
		}
		// 5358: duplicate JSON member names are ambiguous for human reviewers,
		// intermediaries and signature tools. Decode once under the original
		// size cap, check every object recursively, then use the strict schema.
		var raw json.RawMessage
		// 5458: direct internal adapters can send a request without a Body.
		// Unlike net/http's server, they do not necessarily normalize it to
		// http.NoBody. Report malformed JSON rather than dereferencing nil.
		if r.Body == nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		bodyDecoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONRequestBodyBytes))
		// 5462: encoding/json replaces malformed UTF-8 bytes with U+FFFD.
		// Signed administrative approvals must reject the original invalid
		// transport instead of silently normalizing its meaning.
		decodeErr := decodeNoTrailingTokens(bodyDecoder, &raw)
		// 5463: a disconnect during a partial read can produce malformed JSON.
		// Prefer the cancellation result over an unrelated syntax error and
		// avoid further parsing of a request that can no longer commit.
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_unavailable", "request canceled before durable revocation", nil)
			return
		}
		if decodeErr != nil || !utf8.Valid(raw) || rejectUnpairedJSONSurrogates5467(raw) != nil || rejectEscapedJSONMemberNames5472(raw) != nil || rejectDuplicateJSONMembers5358(raw) != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decodeNoTrailingTokens(decoder, &request); err != nil {
			WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid JSON body", nil)
			return
		}
		// Signature must be canonical hex encoding: no base64, prefixes, whitespace,
		// or silent decoding of malformed/truncated signatures.
		sig, err := hex.DecodeString(request.Signature)
		if err != nil || len(sig) != ed25519.SignatureSize || hex.EncodeToString(sig) != request.Signature {
			WriteError(w, r, http.StatusBadRequest, "invalid_approval", "invalid signed approval", nil)
			return
		}
		// 5394: select the exact independently configured signer before opening
		// SQLite. A standby key is accepted only during an explicit rollover;
		// neither bearer credentials nor unconfigured keys are approvers.
		// 5448: fail before any storage adapter is called when the signed
		// chain differs from the trusted deployment chain. The SQLite
		// primitive repeats this check inside its durable transaction.
		if request.Approval.ChainID != deps.ExtraordinaryChainID {
			WriteError(w, r, http.StatusForbidden, "independent_approval_invalid", "independent approval rejected", nil)
			return
		}
		key, keyErr := selectExtraordinaryApprover5394(deps.ExtraordinaryApproverKey, deps.ExtraordinaryApproverNextKey, request.Approval, sig, time.Now().UTC())
		if keyErr != nil {
			WriteError(w, r, http.StatusForbidden, "independent_approval_invalid", "independent approval rejected", nil)
			return
		}
		// Iter5452: a canceled administrative request must never enter a
		// mutation capability, even when a test adapter (or future alternate
		// store) does not independently honor context cancellation. The
		// SQLite primitive still checks its own context before committing.
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_unavailable", "request canceled before durable revocation", nil)
			return
		}
		if err := deps.ExtraordinaryRevocationStore.RevokeVerifiedTokenWithApproval5343(r.Context(), deps.ExtraordinaryChainID, key, request.Approval, sig, time.Now().UTC()); err != nil {
			// 5550: cancellation can race a store error after a partially
			// completed transaction. Do not report a live durable 409 or 403
			// when its outcome cannot be acknowledged to this caller.
			if r.Context().Err() != nil {
				WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_unavailable", "request canceled during durable revocation", nil)
				return
			}
			switch {
			case errors.Is(err, revocationauthority.ErrInvalidAuthorization), errors.Is(err, revocationauthority.ErrExpiredAuthorization), errors.Is(err, revocationauthority.ErrInvalidSignature):
				WriteError(w, r, http.StatusForbidden, "independent_approval_invalid", "independent approval rejected", nil)
			case errors.Is(err, sqlite.ErrExtraordinaryRevocationConflict):
				WriteError(w, r, http.StatusConflict, "extraordinary_revocation_conflict", "token state or approval nonce conflict", nil)
			default:
				WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_unavailable", "durable extraordinary revocation unavailable", nil)
			}
			return
		}
		// 5549: SQLite may commit the revocation and its durable nonce before
		// cancellation reaches the HTTP handler. Preserve the committed state,
		// but never advertise a live successful response for a canceled caller.
		// The operator can inspect the durable audit; replay remains fenced.
		if r.Context().Err() != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "extraordinary_revocation_unavailable", "request canceled after durable revocation", nil)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{"status": "revoked", "id": request.Approval.TokenID})
	}
}

// rejectUnpairedJSONSurrogates5467 rejects escape sequences that encoding/json
// silently converts to U+FFFD. Unlike an explicitly signed replacement rune,
// an unpaired surrogate is not a valid Unicode scalar value on the wire.
// This scan runs on size-limited, syntactically decoded raw JSON before the
// signature is interpreted. Only escapes inside JSON strings are inspected.
func rejectUnpairedJSONSurrogates5467(raw []byte) error {
	inString := false
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '"':
			inString = !inString
		case '\\':
			if !inString || i+1 >= len(raw) {
				continue // JSON syntax is checked separately.
			}
			i++
			if raw[i] != 'u' || i+4 >= len(raw) {
				continue
			}
			code, ok := jsonHexCodeUnit5467(raw[i+1 : i+5])
			if !ok {
				continue // JSON syntax is checked separately.
			}
			i += 4
			if code >= 0xdc00 && code <= 0xdfff {
				return fmt.Errorf("unpaired low JSON surrogate")
			}
			if code >= 0xd800 && code <= 0xdbff {
				if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
					return fmt.Errorf("unpaired high JSON surrogate")
				}
				next, ok := jsonHexCodeUnit5467(raw[i+3 : i+7])
				if !ok || next < 0xdc00 || next > 0xdfff {
					return fmt.Errorf("unpaired high JSON surrogate")
				}
				i += 6
			}
		}
	}
	return nil
}

func jsonHexCodeUnit5467(raw []byte) (uint16, bool) {
	if len(raw) != 4 {
		return 0, false
	}
	var result uint16
	for _, b := range raw {
		result <<= 4
		switch {
		case b >= '0' && b <= '9':
			result |= uint16(b - '0')
		case b >= 'a' && b <= 'f':
			result |= uint16(b - 'a' + 10)
		case b >= 'A' && b <= 'F':
			result |= uint16(b - 'A' + 10)
		default:
			return 0, false
		}
	}
	return result, true
}

// rejectEscapedJSONMemberNames5472 requires literal ASCII schema keys on the
// wire. encoding/json decodes escaped member names (e.g. "\\u0061pproval")
// before applying the schema. Prevent alternate textual representations of a
// high-impact administrative approval while continuing to allow escapes in
// string *values*. Syntax is independently checked by the JSON decoder.
func rejectEscapedJSONMemberNames5472(raw []byte) error {
	// true means an object is currently expecting its next member name;
	// false denotes an array, or an object whose key has been consumed.
	type frame struct {
		object       bool
		expectingKey bool
	}
	var stack []frame
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '{':
			stack = append(stack, frame{object: true, expectingKey: true})
		case '[':
			stack = append(stack, frame{})
		case '}', ']':
			if len(stack) == 0 {
				return fmt.Errorf("invalid JSON nesting")
			}
			stack = stack[:len(stack)-1]
		case ',':
			if len(stack) > 0 && stack[len(stack)-1].object {
				stack[len(stack)-1].expectingKey = true
			}
		case '"':
			key := len(stack) > 0 && stack[len(stack)-1].object && stack[len(stack)-1].expectingKey
			if key {
				stack[len(stack)-1].expectingKey = false
			}
			for i++; i < len(raw); i++ {
				if raw[i] == '\\' {
					if key {
						return fmt.Errorf("escaped JSON member name")
					}
					i++ // Skip the escaped byte, including escaped quotes.
				} else if raw[i] == '"' {
					break
				}
			}
		}
	}
	if len(stack) != 0 {
		return fmt.Errorf("invalid JSON nesting")
	}
	return nil
}

// rejectDuplicateJSONMembers5358 refuses duplicate names at every nesting
// level, including inside the signed approval. It has no side effects and
// runs before SQLite is contacted. The HTTP reader enforces the body limit.
func rejectDuplicateJSONMembers5358(body []byte) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := walkJSONMembers5358(dec, 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("trailing JSON token")
	}
	return nil
}

func walkJSONMembers5358(dec *json.Decoder, depth int) error {
	if depth > 64 {
		return fmt.Errorf("JSON nesting too deep")
	}
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	start, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch start {
	case '{':
		seen := make(map[string]struct{})
		for dec.More() {
			name, err := dec.Token()
			if err != nil {
				return err
			}
			key, ok := name.(string)
			if !ok {
				return fmt.Errorf("invalid JSON key")
			}
			// encoding/json matches struct field names case-insensitively.
			// Reject aliases here too, or reviewers and the Go decoder can
			// disagree about which signed field was supplied (5410).
			// Signed request schema keys are ASCII only. Reject non-ASCII
			// lookalikes, including Unicode simple-fold aliases that a
			// Go struct decoder might resolve to the same field (5411).
			for i := 0; i < len(key); i++ {
				if key[i] > 0x7f || key[i] < 0x20 || key[i] == 0x7f {
					return fmt.Errorf("noncanonical JSON member name")
				}
			}
			canonical := strings.ToLower(key)
			// Iter5420: Go's case-insensitive struct matching accepts a lone
			// upper/mixed-case alias, not only duplicate aliases. A signed
			// approval has an exact public JSON schema: reject noncanonical
			// spellings rather than relying on permissive field resolution.
			if key != canonical {
				return fmt.Errorf("noncanonical JSON member spelling")
			}
			if _, found := seen[canonical]; found {
				return fmt.Errorf("duplicate JSON member or case alias")
			}
			seen[canonical] = struct{}{}
			if err := walkJSONMembers5358(dec, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for dec.More() {
			if err := walkJSONMembers5358(dec, depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unexpected JSON closing delimiter")
	}
	if end, err := dec.Token(); err != nil || end != json.Delim(map[json.Delim]rune{'{': '}', '[': ']'}[start]) {
		return fmt.Errorf("invalid JSON delimiter")
	}
	return nil
}

// selectExtraordinaryApprover5394 supports a deliberate two-phase rollover:
// primary alone, primary + standby, then promoted primary alone. Signing
// authority is never inferred from request fields; each configured key must
// actually verify the complete domain-separated signed approval.
func selectExtraordinaryApprover5394(primary, standby ed25519.PublicKey, approval revocationauthority.Authorization, signature []byte, now time.Time) (ed25519.PublicKey, error) {
	if len(primary) != ed25519.PublicKeySize {
		return nil, revocationauthority.ErrInvalidAuthorization
	}
	if err := revocationauthority.Verify(primary, approval, signature, now); err == nil {
		return primary, nil
	}
	if len(standby) == ed25519.PublicKeySize && !bytes.Equal(primary, standby) {
		if err := revocationauthority.Verify(standby, approval, signature, now); err == nil {
			return standby, nil
		}
	}
	return nil, revocationauthority.ErrInvalidSignature
}

// requireIdentityEncoding5437 rejects ambiguous or transformed HTTP entity
// bodies without relying on Header.Get's canonical-key lookup.
func requireIdentityEncoding5437(w http.ResponseWriter, r *http.Request) bool {
	seen := false
	for key, values := range r.Header {
		if !strings.EqualFold(key, "Content-Encoding") {
			continue
		}
		if seen || len(values) != 1 || !strings.EqualFold(strings.TrimSpace(values[0]), "identity") {
			WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "content encoding must be identity", nil)
			return false
		}
		seen = true
	}
	return true
}

// requireExtraordinaryJSONContentType5447 restricts this high-impact endpoint
// without changing legacy JSON acceptance contracts of other handlers.
// Require one unambiguous Content-Type and only UTF-8 JSON. The HTTP JSON
// decoder always consumes UTF-8, so advertising other encodings is unsafe.
func requireExtraordinaryJSONContentType5447(w http.ResponseWriter, r *http.Request) bool {
	var contentType string
	found := false
	for key, values := range r.Header {
		if !strings.EqualFold(key, "Content-Type") {
			continue
		}
		if found || len(values) != 1 {
			WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "ambiguous content type", nil)
			return false
		}
		found = true
		contentType = strings.TrimSpace(values[0])
	}
	if !found || contentType == "" {
		WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "content type must be application/json", nil)
		return false
	}
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" || len(params) > 1 {
		WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "content type must be UTF-8 application/json", nil)
		return false
	}
	for name, value := range params {
		if name != "charset" || !strings.EqualFold(value, "utf-8") {
			WriteError(w, r, http.StatusUnsupportedMediaType, "unsupported_media_type", "content type must be UTF-8 application/json", nil)
			return false
		}
	}
	return true
}

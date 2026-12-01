package httpapi

import (
	"bytes"
	"encoding/json"
	"testing"
)

// 5410: encoding/json accepts case-insensitive struct field aliases; do not
// permit a reviewer to see one token/nonce while the server uses another.
func TestVerifiedRevocation5410CaseAliasesFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, payload string
		accept        bool
	}{
		{"top-level approval alias", `{"approval":{},"APPROVAL":{}}`, false},
		{"top-level signature alias", `{"signature":"a","Signature":"b"}`, false},
		{"nested token alias", `{"approval":{"token_id":"a","TOKEN_ID":"b"}}`, false},
		{"nested nonce alias", `{"approval":{"nonce":"a","NoNcE":"b"}}`, false},
		{"escaped case alias", `{"approval":{"nonce":"a","NONC\u0045":"b"}}`, false},
		{"unicode simple-fold alias", `{"approval":{"reason":"a","rea\u017fon":"b"}}`, false},
		{"unicode lookalike key", `{"approval":{"n\u00f3nce":"b"}}`, false},
		{"independent names", `{"approval":{"token_id":"a","nonce":"b"},"signature":"00"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw json.RawMessage
			d := json.NewDecoder(bytes.NewBufferString(tc.payload))
			err := decodeNoTrailingTokens(d, &raw)
			if err == nil {
				err = rejectDuplicateJSONMembers5358(raw)
			}
			if (err == nil) != tc.accept {
				t.Fatalf("valid=%v error=%v", tc.accept, err)
			}
		})
	}
}

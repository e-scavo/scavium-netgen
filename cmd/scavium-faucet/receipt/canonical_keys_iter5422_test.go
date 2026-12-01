package main

import "testing"

func TestReceipt5422CanonicalArchivedApprovalFields(t *testing.T) {
	cases := []struct {
		name, raw string
		valid     bool
	}{
		{"canonical", `{"token_id":"a","chain_id":31337,"nonce":"n"}`, true},
		{"uppercase", `{"TOKEN_ID":"a"}`, false},
		{"mixed", `{"token_Id":"a"}`, false},
		{"escaped uppercase", `{"token_\u0049d":"a"}`, false},
		{"unicode", `{"to\u212aen_id":"a"}`, false},
		{"duplicate", `{"nonce":"a","nonce":"b"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := rejectDuplicateApprovalJSON5384([]byte(tc.raw))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%t err=%v", tc.valid, err)
			}
		})
	}
}

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// rejectDuplicateApprovalJSON5384 forbids duplicate JSON keys, including
// aliases written with Unicode escapes. Never silently reinterpret reviewed
// signed material using JSON last-wins semantics.
func rejectDuplicateApprovalJSON5384(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := walkApproval5384(dec, 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("trailing archival approval")
	}
	return nil
}

func walkApproval5384(dec *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("archival JSON too deep")
	}
	first, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := first.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]bool)
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || seen[name] {
				return errors.New("duplicate or invalid archival key")
			}
			// Iter5422: enforce the same canonical spelling as HTTP and the
			// offline approval verifier before claiming signature verification.
			for i := 0; i < len(name); i++ {
				if name[i] < 0x20 || name[i] > 0x7e {
					return errors.New("noncanonical archival member name")
				}
			}
			if name != strings.ToLower(name) {
				return errors.New("noncanonical archival member spelling")
			}
			seen[name] = true
			if err := walkApproval5384(dec, depth+1); err != nil {
				return err
			}
		}
	case '[':
		for dec.More() {
			if err := walkApproval5384(dec, depth+1); err != nil {
				return err
			}
		}
	default:
		return errors.New("invalid archival delimiter")
	}
	end, err := dec.Token()
	if err != nil {
		return err
	}
	expected := json.Delim('}')
	if delim == '[' {
		expected = ']'
	}
	if end != expected {
		return errors.New("unbalanced archival JSON")
	}
	return nil
}

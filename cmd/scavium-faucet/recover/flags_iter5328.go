package main

import (
	"fmt"
	"strings"
)

// rejectDuplicateRecoveryFlags5328 disallows ambiguous override of any CLI
// setting. A flag can be expressed with one or two hyphens and as name=value.
// This is an operator safety check, not a replacement for flag.Parse.
func rejectDuplicateRecoveryFlags5328(args []string) error {
	seen := make(map[string]bool)
	takesValue := map[string]bool{
		"db": true, "rpc": true, "owner": true, "genesis-hash": true,
		"chain-id": true, "confirmations": true, "max-claims": true,
		"lease-ttl": true, "timeout": true,
	}
	for i := 0; i < len(args); i++ {
		raw := args[i]
		if raw == "--" { // positional arguments are rejected by flag.Parse
			break
		}
		if !strings.HasPrefix(raw, "-") || raw == "-" {
			continue
		}
		flag := strings.TrimLeft(raw, "-")
		name, _, hasEq := strings.Cut(flag, "=")
		if name != "execute" && !takesValue[name] {
			continue // flag.Parse reports unknown flags
		}
		if seen[name] {
			return fmt.Errorf("recovery option %s provided more than once", name)
		}
		seen[name] = true
		if takesValue[name] && !hasEq && i+1 < len(args) {
			i++ // consume the value, which may itself begin with '-'
		}
	}
	return nil
}

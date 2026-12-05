//go:build !linux

// Payout containment requires POSIX flock semantics matching the live signer.
// This binary deliberately refuses to run on unsupported platforms.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "sending-quarantine: Linux required for exclusive signer locks; no database changes made")
	os.Exit(1)
}

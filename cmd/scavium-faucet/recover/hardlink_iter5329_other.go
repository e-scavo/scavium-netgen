//go:build !linux

package main

import (
	"errors"
	"os"
)

// Other operating systems require a separate validated inode/link strategy.
// The production recovery command fails closed instead of guessing.
func rejectRecoveryHardlink5329(info os.FileInfo) error {
	return errors.New("recovery database link validation requires Linux")
}

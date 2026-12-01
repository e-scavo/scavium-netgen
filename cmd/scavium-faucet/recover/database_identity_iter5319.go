package main

import (
	"errors"
	"fmt"
	"os"
)

// sameRecoveryDatabase5319 refuses symlink, nonregular and changed inodes.
// This complements the schema checks around the writable SQLite open.
func sameRecoveryDatabase5319(path string, original os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("recovery database identity: %w", err)
	}
	if !current.Mode().IsRegular() || !os.SameFile(original, current) {
		return errors.New("recovery database changed during writable open")
	}
	if err := rejectRecoveryHardlink5329(current); err != nil {
		return err
	}
	return nil
}

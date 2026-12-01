//go:build linux

package main

import (
	"errors"
	"os"
	"syscall"
)

// rejectRecoveryHardlink5329 prevents an alternate pathname for the same
// SQLite inode from using independent rollback/WAL sidecar files. It is an
// additional safeguard, not a race-free guarantee against hostile renames.
func rejectRecoveryHardlink5329(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("recovery cannot inspect SQLite hardlink count")
	}
	if stat.Nlink != 1 {
		return errors.New("recovery SQLite database has multiple hard links")
	}
	return nil
}

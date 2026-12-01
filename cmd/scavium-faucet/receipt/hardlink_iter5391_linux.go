//go:build linux

package main

import (
	"errors"
	"os"
	"syscall"
)

// SQLite WAL sidecars are named per path. Reject alias hardlinks to avoid
// reading a different logical state through another filename.
func rejectReceiptHardlink5391(info os.FileInfo) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 1 {
		return errors.New("receipt SQLite database must have exactly one hard link")
	}
	return nil
}

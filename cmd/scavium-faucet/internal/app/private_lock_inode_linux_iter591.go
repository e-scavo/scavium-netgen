//go:build linux

package app

import (
	"errors"
	"os"
	"syscall"
)

// validatePrivateLockInode589 rejects hardlinks and foreign-owned lock inodes.
// Hardlinks can alias otherwise unrelated lock paths and undermine auditing.
func validatePrivateLockInode589(f *os.File) error {
	if f == nil {
		return errors.New("nil lock file")
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || stat.Uid != uint32(os.Geteuid()) || stat.Nlink != 1 {
		return errors.New("lock must be regular, owned by current user, mode 0600 and have exactly one link")
	}
	return nil
}

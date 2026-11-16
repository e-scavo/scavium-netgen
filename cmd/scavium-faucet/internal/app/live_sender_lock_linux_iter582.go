//go:build linux

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// liveSenderLock582 is a non-expiring advisory single-writer guard.
// Never unlink its file while any faucet process may be active.
type liveSenderLock582 struct {
	file             *os.File
	path             string
	databasePath     string
	databaseIdentity os.FileInfo
}

// canonicalLiveDatabasePath583 resolves directory and database symlinks so
// alternate spellings of one database cannot acquire different lock files.
// SQLite URI paths are rejected: their connection semantics cannot safely be
// inferred from a filesystem path.
func canonicalLiveDatabasePath583(databasePath string) (string, error) {
	if databasePath == "" || databasePath == ":memory:" || strings.HasPrefix(databasePath, "file:") {
		return "", errors.New("live sender requires a persistent filesystem database path, not SQLite URI or memory")
	}
	absolute, err := filepath.Abs(databasePath)
	if err != nil {
		return "", fmt.Errorf("resolve live database path: %w", err)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(absolute))
	if err != nil {
		return "", fmt.Errorf("resolve live database directory: %w", err)
	}
	resolved := filepath.Join(parent, filepath.Base(absolute))
	if _, err := os.Lstat(resolved); err == nil {
		resolved, err = filepath.EvalSymlinks(resolved)
		if err != nil {
			return "", fmt.Errorf("resolve live database symlink: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect live database: %w", err)
	}
	// Iter604: a database with multiple hardlinks can be opened under two
	// unrelated pathnames, each acquiring a different pathname-based flock.
	// Reject such databases rather than claiming single-writer exclusivity.
	if info, statErr := os.Stat(resolved); statErr == nil {
		if !info.Mode().IsRegular() {
			return "", errors.New("live database must be a regular file")
		}
		inode, ok := info.Sys().(*syscall.Stat_t)
		if !ok || inode.Nlink != 1 {
			return "", errors.New("live database must have exactly one hardlink")
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", fmt.Errorf("inspect canonical live database: %w", statErr)
	}
	return resolved, nil
}

func acquireLiveSenderLock582(databasePath string) (*liveSenderLock582, error) {
	absolute, err := canonicalLiveDatabasePath583(databasePath)
	if err != nil {
		return nil, err
	}
	path := absolute + ".sender.lock"
	// Refuse symlinked lock files, which could redirect the lock to a different
	// inode from the one other instances use.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, fmt.Errorf("open live sender lock: %w", err)
	}
	if err := validatePrivateLockInode589(f); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("unsafe live sender lock: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("live sender already active or lock unavailable (%s): %w", path, err)
	}
	// Check that the pathname still refers to the locked inode. This rejects
	// lock replacement between opening and acquiring the advisory lock.
	current, err := os.Lstat(path)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("verify live sender lock: %w", err)
	}
	held, err := f.Stat()
	if err != nil || !os.SameFile(current, held) {
		_ = f.Close()
		return nil, errors.New("live sender lock pathname changed during acquisition")
	}
	if err := validatePrivateLockInode589(f); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("unsafe live sender lock after flock: %w", err)
	}
	return &liveSenderLock582{file: f, path: path, databasePath: absolute}, nil
}

func (l *liveSenderLock582) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	return f.Close()
}

// VerifyLiveLockPath601 detects a replaced or unlinked lock pathname before
// any new worker reservation. The check cannot replace distributed fencing.
func (l *liveSenderLock582) VerifyLiveLockPath601() error {
	if l == nil || l.file == nil || l.path == "" {
		return errors.New("live lock is not held")
	}
	held, err := l.file.Stat()
	if err != nil {
		return fmt.Errorf("stat held live lock: %w", err)
	}
	current, err := os.Lstat(l.path)
	if err != nil || !os.SameFile(current, held) {
		return errors.New("live lock pathname replaced or removed")
	}
	if err := validatePrivateLockInode589(l.file); err != nil {
		return fmt.Errorf("unsafe held live lock: %w", err)
	}
	return nil
}

// BindLiveDatabaseIdentity607 pins the SQLite inode after the store opens.
// A path-based lock alone cannot protect a database replaced after acquisition.
func (l *liveSenderLock582) BindLiveDatabaseIdentity607() error {
	if l == nil || l.file == nil || l.databasePath == "" {
		return errors.New("live database lock not held")
	}
	if err := l.VerifyLiveLockPath601(); err != nil {
		return err
	}
	info, err := os.Lstat(l.databasePath)
	if err != nil {
		return fmt.Errorf("inspect opened live database: %w", err)
	}
	if err := validateLiveDatabaseInode607(info); err != nil {
		return err
	}
	l.databaseIdentity = info
	return nil
}

func validateLiveDatabaseInode607(info os.FileInfo) error {
	if info == nil || !info.Mode().IsRegular() {
		return errors.New("live database must be a regular file")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 1 {
		return errors.New("live database must have exactly one hardlink")
	}
	return nil
}

// VerifyLiveDatabaseIdentity608 rejects path replacement, hardlink creation,
// and deletion between startup and each worker recovery/reservation cycle.
func (l *liveSenderLock582) VerifyLiveDatabaseIdentity608() error {
	if l == nil || l.databaseIdentity == nil || l.databasePath == "" {
		return errors.New("live database identity not bound")
	}
	info, err := os.Lstat(l.databasePath)
	if err != nil {
		return fmt.Errorf("inspect live database identity: %w", err)
	}
	if err := validateLiveDatabaseInode607(info); err != nil {
		return err
	}
	if !os.SameFile(info, l.databaseIdentity) {
		return errors.New("live database pathname changed inode")
	}
	return nil
}

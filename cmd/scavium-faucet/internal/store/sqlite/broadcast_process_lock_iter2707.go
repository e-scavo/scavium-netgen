package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
)

// An advisory OS lock distinguishes an RPC still running in another process
// from a durable marker left by a crashed process. It is never inferred from
// timestamps, which cannot prove the network submission has stopped.
func (s *Store) broadcastLockFile(ctx context.Context) (*os.File, error) {
	var seq int
	var name string
	rows, err := s.db.QueryContext(ctx, `PRAGMA database_list`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n int
		var dbName, file string
		if err := rows.Scan(&n, &dbName, &file); err != nil {
			return nil, err
		}
		seq++
		if dbName == "main" {
			name = file
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if seq == 0 || name == "" {
		return nil, errors.New("durable RPC lock requires file-backed SQLite")
	}
	// Iter2724: never follow a symlink at the lock path. Otherwise two
	// processes could unknowingly lock different inodes after a path swap,
	// and both could believe they own the single active RPC window.
	fd, err := syscall.Open(name+".broadcast-rpc.lock", syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0600)
	if err != nil {
		return nil, fmt.Errorf("open durable RPC lock: %w", err)
	}
	f := os.NewFile(uintptr(fd), name+".broadcast-rpc.lock")
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		f.Close()
		return nil, fmt.Errorf("stat durable RPC lock: %w", err)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 {
		f.Close()
		return nil, errors.New("durable RPC lock must be an unlinked-to regular file with one name")
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("active RPC process lock: %w", err)
	}
	// Iter2726: the canonical pathname must still name the inode we locked.
	// A rename/unlink between open and flock could otherwise leave an orphan
	// locked inode while another process locks a newly created pathname.
	if err := validateBroadcastLockIdentity2726(f); err != nil {
		unlockBroadcastFile(f)
		return nil, err
	}
	return f, nil
}

func validateBroadcastLockIdentity2726(f *os.File) error {
	if f == nil {
		return errors.New("missing durable RPC lock")
	}
	fdInfo, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat open durable RPC lock: %w", err)
	}
	pathInfo, err := os.Lstat(f.Name())
	if err != nil {
		return fmt.Errorf("stat canonical durable RPC lock: %w", err)
	}
	if !fdInfo.Mode().IsRegular() || !pathInfo.Mode().IsRegular() || !os.SameFile(fdInfo, pathInfo) {
		return errors.New("durable RPC lock pathname changed identity")
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		return err
	}
	if st.Nlink != 1 {
		return errors.New("durable RPC lock has multiple or no links")
	}
	return nil
}

func unlockBroadcastFile(f *os.File) {
	if f == nil {
		return
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = f.Close()
}

func (s *Store) releaseBroadcastProcessLock() {
	s.broadcastLockMu.Lock()
	defer s.broadcastLockMu.Unlock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
}

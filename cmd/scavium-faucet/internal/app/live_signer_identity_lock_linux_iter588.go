//go:build linux

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// acquireSignerIdentityLock588 prevents independent local databases using the
// same EVM signer on the same chain from sending concurrently on one host.
// It is intentionally fail-closed and does not claim distributed exclusivity.
func acquireSignerIdentityLock588(chainID int64, privateKey string) (*liveSenderLock582, error) {
	if chainID <= 0 {
		return nil, errors.New("live signer lock requires positive chain ID")
	}
	signer, err := chain.NewPrivateKeySigner(privateKey)
	if err != nil {
		return nil, fmt.Errorf("live signer lock requires valid signer: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, errors.New("live signer lock requires user home directory")
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return nil, fmt.Errorf("resolve signer lock home: %w", err)
	}
	dir := filepath.Join(home, ".scavium-faucet-sender-locks")
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("create signer lock directory: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, fmt.Errorf("inspect signer lock directory: %w", err)
	}
	if !info.IsDir() || info.Mode().Perm() != 0700 {
		return nil, errors.New("signer lock directory must be a private 0700 directory")
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); !ok || stat.Uid != uint32(os.Geteuid()) {
		return nil, errors.New("signer lock directory must be owned by current user")
	}
	path := filepath.Join(dir, fmt.Sprintf("chain-%d-%s.lock", chainID, signer.Address().Hex()))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, fmt.Errorf("open signer identity lock: %w", err)
	}
	fail := func(err error) (*liveSenderLock582, error) { _ = f.Close(); return nil, err }
	held, err := f.Stat()
	if err != nil {
		return fail(fmt.Errorf("stat signer identity lock: %w", err))
	}
	if err := validatePrivateLockInode589(f); err != nil {
		return fail(fmt.Errorf("unsafe signer identity lock: %w", err))
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fail(fmt.Errorf("signer identity already active or lock unavailable: %w", err))
	}
	current, err := os.Lstat(path)
	if err != nil || !os.SameFile(current, held) {
		return fail(errors.New("signer identity lock pathname changed during acquisition"))
	}
	if err := validatePrivateLockInode589(f); err != nil {
		return fail(fmt.Errorf("unsafe signer identity lock after flock: %w", err))
	}
	return &liveSenderLock582{file: f, path: path}, nil
}

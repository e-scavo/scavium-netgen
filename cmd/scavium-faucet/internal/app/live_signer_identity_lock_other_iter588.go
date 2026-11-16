//go:build !linux

package app

import "errors"

func acquireSignerIdentityLock588(int64, string) (*liveSenderLock582, error) {
	return nil, errors.New("live signer identity lock requires Linux")
}

//go:build !linux

package app

import "errors"

type liveSenderLock582 struct{}

func acquireLiveSenderLock582(string) (*liveSenderLock582, error) {
	return nil, errors.New("live sender process exclusivity currently requires Linux")
}
func (*liveSenderLock582) Close() error { return nil }
func (*liveSenderLock582) VerifyLiveLockPath601() error {
	return errors.New("live sender lock verification requires Linux")
}
func (*liveSenderLock582) BindLiveDatabaseIdentity607() error {
	return errors.New("live database identity binding requires Linux")
}
func (*liveSenderLock582) VerifyLiveDatabaseIdentity608() error {
	return errors.New("live database identity verification requires Linux")
}

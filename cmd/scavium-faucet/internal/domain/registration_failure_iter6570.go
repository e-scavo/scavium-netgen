package domain

import "errors"

// RegistrationFailure6570 carries a fixed internal operation label without
// changing errors.Is/As or the existing public rejection contract.
type RegistrationFailure6570 struct {
	Stage string
	Cause error
}

func (e *RegistrationFailure6570) Error() string { return e.Cause.Error() }
func (e *RegistrationFailure6570) Unwrap() error { return e.Cause }

// RegistrationStage6570 retains the most precise (innermost) label.
func RegistrationStage6570(stage string, err error) error {
	if err == nil {
		return nil
	}
	var failure *RegistrationFailure6570
	if errors.As(err, &failure) {
		return err
	}
	return &RegistrationFailure6570{Stage: stage, Cause: err}
}

// The catalog preflight may race another registration; this sentinel is used
// for the same existing-token rejection at the atomic writer boundary.
var ErrTokenRegistrationExists6570 = errors.New("token registration already approved or catalog token exists")

package faucet

import (
	"context"
	"time"
)

// RegistrationTrace6570 is request-local diagnostic metadata. Only fixed
// classifications are assigned by the persistent registration service.
// Never holds payloads, proof material, RPC URLs or raw error text.
type RegistrationTrace6570 struct {
	Authority         string
	Persisted         bool
	RPCCalls6571      int
	RPCTime6571       time.Duration
	RPCLastMethod6571 string
	RPCMethods6571    map[string]int64
}
type registrationTraceKey6570 struct{}

func WithRegistrationTrace6570(ctx context.Context) (context.Context, *RegistrationTrace6570) {
	trace := &RegistrationTrace6570{Authority: "not_checked"}
	return context.WithValue(ctx, registrationTraceKey6570{}, trace), trace
}
func registrationTrace6570(ctx context.Context) *RegistrationTrace6570 {
	if ctx != nil {
		if trace, ok := ctx.Value(registrationTraceKey6570{}).(*RegistrationTrace6570); ok && trace != nil {
			return trace
		}
	}
	return &RegistrationTrace6570{Authority: "not_checked"}
}

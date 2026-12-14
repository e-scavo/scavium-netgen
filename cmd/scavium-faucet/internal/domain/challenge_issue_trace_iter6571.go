package domain

import (
	"context"
	"time"
)

// WalletChallengeIssueTrace6571 is request-local, numeric-only telemetry.
// It never contains an owner, challenge, message, signature or SQL error.
type WalletChallengeIssueTrace6571 struct {
	Attempts        int
	PrewriteBusy    int
	ReservationTime time.Duration
}
type walletChallengeIssueTraceKey6571 struct{}

func WithWalletChallengeIssueTrace6571(ctx context.Context) (context.Context, *WalletChallengeIssueTrace6571) {
	t := &WalletChallengeIssueTrace6571{}
	return context.WithValue(ctx, walletChallengeIssueTraceKey6571{}, t), t
}
func ChallengeIssueTrace6571(ctx context.Context) *WalletChallengeIssueTrace6571 {
	if ctx != nil {
		if t, ok := ctx.Value(walletChallengeIssueTraceKey6571{}).(*WalletChallengeIssueTrace6571); ok && t != nil {
			return t
		}
	}
	return &WalletChallengeIssueTrace6571{}
}

package app

import (
	"context"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// runAuditedModeSync4045 reconciles mode changes committed by other instances.
// A failed durable read stops the background component rather than allowing a
// silently stale runtime to continue serving requests indefinitely.
func runAuditedModeSync4045(ctx context.Context, svc *admin.SQLiteReadAdminService, interval time.Duration) error {
	if interval <= 0 {
		return fmt.Errorf("mode sync: invalid interval %s", interval)
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := svc.SyncAuditedMode(ctx); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return fmt.Errorf("reconcile persisted faucet mode: %w", err)
			}
		}
	}
}

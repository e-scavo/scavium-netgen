package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestRuntime4779UnattributedMutationsRejected(t *testing.T) {
	for _, adapter := range []string{"memory", "facade"} {
		t.Run(adapter, func(t *testing.T) {
			ctx := context.Background()
			var setMode func(context.Context, string, string) error
			var add func(context.Context, abuse.KeyType, string, string, string) error
			var remove func(context.Context, abuse.KeyType, string, string) error
			memory := NewInMemoryAdminService()
			if adapter == "memory" {
				setMode = memory.SetMode
				add = memory.BlocklistAdd
				remove = memory.BlocklistRemove
			} else {
				facade := NewSQLiteReadAdminService(nil)
				memory = facade.fallback
				setMode = facade.SetMode
				add = facade.BlocklistAdd
				remove = facade.BlocklistRemove
			}
			for _, actor := range []string{"", " \t "} {
				for _, op := range []func() error{
					func() error { return setMode(ctx, "paused", actor) },
					func() error { return add(ctx, abuse.KeyTypeIP, "1.2.3.4", "spam", actor) },
					func() error { return remove(ctx, abuse.KeyTypeIP, "1.2.3.4", actor) },
				} {
					if err := op(); !errors.Is(err, ErrInvalidCampaign) {
						t.Fatalf("actor %q: %v", actor, err)
					}
				}
			}
			entries, err := memory.BlocklistList(ctx)
			if err != nil || len(entries) != 0 {
				t.Fatalf("unattributed blocklist mutation: %+v %v", entries, err)
			}
			if memory.mode == "paused" {
				t.Fatal("unattributed mode change published")
			}
		})
	}
}

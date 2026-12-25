package cli

import (
	"context"
	"time"

	"acp/internal/types"
)

func tickWhile(ctx context.Context, run types.Runner, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _, _, _ = run.Run(ctx, "tick", "--json")
		}
	}
}

package projectx

import (
	"context"

	"missioncontrol/internal/procx"
)

func gitOut(ctx context.Context, dir string, args ...string) (string, error) {
	return procx.Output(ctx, dir, "git", args...)
}

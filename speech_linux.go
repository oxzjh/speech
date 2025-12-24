package speech

import (
	"context"
	"os/exec"
)

func Speak(ctx context.Context, text string) error {
	return exec.CommandContext(ctx, "espeak", text).Run()
}

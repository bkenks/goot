package git

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func run(ctx context.Context, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// Root returns the top-level directory of the repository.
func Root(ctx context.Context) (string, error) {
	return run(ctx, "rev-parse", "--show-toplevel")
}

func CreateTag(ctx context.Context, name, msg string) error {
	_, err := run(ctx, "tag", "-a", name, "-m", msg)
	return err
}

func PushTag(ctx context.Context, remote, name string) error {
	_, err := run(ctx, "push", remote, "refs/tags/"+name)
	return err
}

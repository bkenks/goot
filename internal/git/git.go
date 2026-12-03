package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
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

// HasStaged reports whether the index holds any staged changes.
func HasStaged(ctx context.Context) (bool, error) {
	err := exec.CommandContext(ctx, "git", "diff", "--cached", "--quiet").Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("git diff --cached --quiet: %w", err)
	}
	return false, nil
}

// AddAll stages every change under the current directory.
func AddAll(ctx context.Context) error {
	_, err := run(ctx, "add", ".")
	return err
}

// Commit creates a commit with the given summary and optional body. Stdio is
// attached so hooks and signing prompts can reach the terminal.
func Commit(ctx context.Context, summary, body string) error {
	args := []string{"commit", "-m", summary}
	if body != "" {
		args = append(args, "-m", body)
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git commit: %w", err)
	}
	return nil
}

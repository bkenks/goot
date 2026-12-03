package tag

import (
	"context"
	"errors"
	"fmt"

	"github.com/bkenks/goot/internal/git"
	"github.com/caarlos0/svu/v3/pkg/svu"
)

var ErrNothingToBump = errors.New("no commits warrant a version bump")

// Next returns the current and next versions without changing anything.
func Next() (current, next string, err error) {
	if current, err = svu.Current(); err != nil {
		return "", "", fmt.Errorf("current version: %w", err)
	}
	if next, err = svu.Next(); err != nil {
		return "", "", fmt.Errorf("next version: %w", err)
	}
	if next == current {
		return "", "", ErrNothingToBump
	}
	return current, next, nil
}

func Create(ctx context.Context, version string) error {
	return git.CreateTag(ctx, version, version)
}

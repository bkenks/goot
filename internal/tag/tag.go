package tag

import (
	"context"
	"errors"
	"fmt"

	"github.com/bkenks/goot/internal/git"
	"github.com/caarlos0/svu/v3/pkg/svu"
)

var ErrNothingToBump = errors.New("no commits warrant a version bump")

type svuFunc func(...svu.Option) (string, error)

// Current returns the version of the latest tag.
func Current() (string, error) {
	cfg, err := loadConfig(context.Background())
	if err != nil {
		return "", err
	}
	return current(cfg)
}

// Next returns the current version and the one derived from conventional
// commits since the last tag, without changing anything.
func Next() (current, next string, err error) {
	current, next, err = compute(svu.Next, true)
	if err == nil && next == current {
		return "", "", ErrNothingToBump
	}
	return current, next, err
}

// Major returns the current version and the one with the major part incremented.
func Major() (current, next string, err error) { return compute(svu.Major, false) }

// Minor returns the current version and the one with the minor part incremented.
func Minor() (current, next string, err error) { return compute(svu.Minor, false) }

// Patch returns the current version and the one with the patch part incremented.
func Patch() (current, next string, err error) { return compute(svu.Patch, false) }

func current(cfg config) (string, error) {
	v, err := svu.Current(cfg.all...)
	if err != nil {
		return "", fmt.Errorf("current version: %w", err)
	}
	return v, nil
}

// compute returns the current version and the result of bump. fromLog says
// whether bump derives the version from the commit log, in which case the
// log-only config options apply too.
func compute(bump svuFunc, fromLog bool) (cur, next string, err error) {
	cfg, err := loadConfig(context.Background())
	if err != nil {
		return "", "", err
	}
	if cur, err = current(cfg); err != nil {
		return "", "", err
	}
	opts := cfg.all
	if fromLog {
		opts = append(opts[:len(opts):len(opts)], cfg.next...)
	}
	if next, err = bump(opts...); err != nil {
		return "", "", fmt.Errorf("next version: %w", err)
	}
	return cur, next, nil
}

func Create(ctx context.Context, version string) error {
	return git.CreateTag(ctx, version, version)
}

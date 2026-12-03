/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import (
	"context"
	"errors"
	"fmt"

	"charm.land/huh/v2"
	l "charm.land/log/v2"
	"github.com/bkenks/goot/internal/git"
	"github.com/bkenks/goot/internal/tag"
	"github.com/spf13/cobra"
)

// versionFunc returns the current version and the version to tag next.
type versionFunc func() (current, next string, err error)

// newReleaseCmd builds a command that computes a version with compute, asks
// for confirmation, creates the tag and optionally pushes it.
func newReleaseCmd(use, short string, compute versionFunc) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRelease(cmd, compute)
		},
	}
	cmd.Flags().Bool("push", false, "push the tag without prompting (--push=false skips the push)")
	return cmd
}

func runRelease(cmd *cobra.Command, compute versionFunc) error {
	ctx := context.Background()

	current, next, err := compute()
	if err != nil {
		return err
	}

	pushSet := cmd.Flags().Changed("push")
	push, err := cmd.Flags().GetBool("push")
	if err != nil {
		return err
	}

	var create bool
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Create tag %s?", next)).
				Description(fmt.Sprintf("%s → %s", current, next)).
				Affirmative("Create").
				Negative("Cancel").
				Value(&create),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Push %s to origin?", next)).
				Affirmative("Push").
				Negative("Not now").
				Value(&push),
		).WithHideFunc(func() bool { return !create || pushSet }),
	)

	if err := form.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return nil
		}
		return err
	}
	if !create {
		return nil
	}

	if err := tag.Create(ctx, next); err != nil {
		return err
	}
	l.Info("created tag", "version", next)

	if !push {
		return nil
	}
	if err := git.PushTag(ctx, "origin", next); err != nil {
		return err
	}
	l.Info("pushed tag", "version", next)
	return nil
}

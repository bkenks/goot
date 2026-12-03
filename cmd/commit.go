/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"github.com/bkenks/goot/internal/git"
	"github.com/spf13/cobra"
)

var commitTypes = []string{"fix", "feat", "docs", "style", "refactor", "test", "chore", "revert"}

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Create a conventional commit",
	Long: `Interactively build a commit message in the form "type(scope): summary".

If nothing is staged, goot offers to stage everything first. It then asks
for a type, an optional scope, a summary and optional details, and runs
git commit.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := runCommit(context.Background())
		if errors.Is(err, huh.ErrUserAborted) {
			return nil
		}
		return err
	},
}

func init() {
	rootCmd.AddCommand(commitCmd)
}

func runCommit(ctx context.Context) error {
	staged, err := git.HasStaged(ctx)
	if err != nil {
		return err
	}
	if !staged {
		stage := true
		if err := huh.NewConfirm().Title("Stage all?").Value(&stage).Run(); err != nil {
			return err
		}
		if stage {
			if err := git.AddAll(ctx); err != nil {
				return err
			}
		}
	}

	var typ, scope, summary, body string
	commit := true

	prefix := func() string {
		if s := strings.TrimSpace(scope); s != "" {
			return fmt.Sprintf("%s(%s): ", typ, s)
		}
		return typ + ": "
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Type").
				Options(huh.NewOptions(commitTypes...)...).
				Value(&typ),
			huh.NewInput().
				Title("Scope").
				Placeholder("scope (optional)").
				Value(&scope),
		),
		huh.NewGroup(
			huh.NewInput().
				TitleFunc(prefix, []any{&typ, &scope}).
				Placeholder("Summary of this change").
				Validate(huh.ValidateNotEmpty()).
				Value(&summary),
			huh.NewText().
				Title("Details").
				Placeholder("Details of this change").
				Value(&body),
			huh.NewConfirm().
				Title("Commit changes?").
				Affirmative("Commit").
				Negative("Cancel").
				Value(&commit),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}
	if !commit {
		return nil
	}

	return git.Commit(ctx, prefix()+strings.TrimSpace(summary), strings.TrimSpace(body))
}

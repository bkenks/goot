/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "goot",
	Short: "A small Git helper for conventional commits and semver tags",
	Long: `goot is a small Git helper for conventional commits and semver tags.

Write conventional commits interactively with "goot commit", and create
the next semver tag from your commit history or an explicit bump with
"goot tag".`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := fang.Execute(context.Background(), rootCmd); err != nil {
		os.Exit(1)
	}
}

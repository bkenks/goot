/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import "github.com/spf13/cobra"

// tagCmd represents the tag command
var tagCmd = &cobra.Command{
	Use:   "tag",
	Short: "Show the current version tag or create the next one",
	Long: `Show the current semver tag or create the next one.

"bump" derives the next version from conventional commits since the last
tag, while "major", "minor" and "patch" increment that part explicitly.
Each asks for confirmation, creates an annotated tag, and can push it to
origin.`,
}

func init() {
	rootCmd.AddCommand(tagCmd)
}

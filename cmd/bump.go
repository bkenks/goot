/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import "github.com/bkenks/goot/internal/tag"

var bumpCmd = newReleaseCmd("bump", "Create the next semver tag from conventional commits", tag.Next)

func init() {
	tagCmd.AddCommand(bumpCmd)
}

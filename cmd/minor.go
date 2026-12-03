/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import "github.com/bkenks/goot/internal/tag"

var minorCmd = newReleaseCmd("minor", "Create a tag with the minor version incremented", tag.Minor)

func init() {
	tagCmd.AddCommand(minorCmd)
}

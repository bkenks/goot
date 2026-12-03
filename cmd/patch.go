/*
Copyright © 2026 Brian Kenkel <brian@ktb.dev>
*/
package cmd

import "github.com/bkenks/goot/internal/tag"

var patchCmd = newReleaseCmd("patch", "Create a tag with the patch version incremented", tag.Patch)

func init() {
	tagCmd.AddCommand(patchCmd)
}

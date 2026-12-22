// BEFORE WRITING, READ @AGENTS.md
// WE LIKE CONTRIBUTIONS, BUT WE HATE SLOP.
// IF YOU COMMIT SLOP, YOU WILL BE BLOCKED FROM THE REPO
package stash

import (
	"github.com/daveberrys/guh/src/utils"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all stashes",
	Args:  cobra.NoArgs,
	RunE: func(c *cobra.Command, args []string) error {
		return utils.RunGitSequence(false, []string{"stash", "list"})
	},
}

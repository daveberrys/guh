// BEFORE WRITING, READ @AGENTS.md
// WE LIKE CONTRIBUTIONS, BUT WE HATE SLOP.
// IF YOU COMMIT SLOP, YOU WILL BE BLOCKED FROM THE REPO
package stash

import (
	"fmt"
	"strings"

	"github.com/daveberrys/guh/src/utils"
	"github.com/spf13/cobra"
)

var allCmd = &cobra.Command{
	Use:   "all [name]",
	Short: "Stash all changes (including untracked files) with an optional name",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		gitArgs := []string{"stash", "push", "-u"}
		if len(args) == 1 {
			name := strings.TrimSpace(args[0])
			if name == "" {
				return fmt.Errorf("stash name cannot be empty")
			}
			gitArgs = append(gitArgs, "-m", name)
		}
		return utils.RunGitSequence(false, gitArgs)
	},
}

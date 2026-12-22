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

var popCmd = &cobra.Command{
	Use:   "pop [name]",
	Short: "Pop the latest stash, or a stash matching the given name or ref",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		if len(args) == 0 {
			return utils.RunGitSequence(false, []string{"stash", "pop"})
		}

		target := strings.TrimSpace(args[0])
		if target == "" {
			return fmt.Errorf("stash name cannot be empty")
		}

		out, err := utils.RunGit(true, "stash", "list", "--format=%gd%x09%gs")
		if err != nil {
			return fmt.Errorf("git stash list failed: %w", err)
		}

		ref, err := findStashRef(target, out)
		if err != nil {
			return err
		}

		return utils.RunGitSequence(false, []string{"stash", "pop", ref})
	},
}

func findStashRef(target, listOutput string) (string, error) {
	if strings.TrimSpace(listOutput) == "" {
		return "", fmt.Errorf("no stash found matching %q", target)
	}

	var matches []string
	for _, line := range strings.Split(listOutput, "\n") {
		ref, subject, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		if ref == target {
			return ref, nil
		}
		_, msg, hasMsg := strings.Cut(subject, ": ")
		if hasMsg && msg == target {
			matches = append(matches, ref)
		}
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no stash found matching %q", target)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("multiple stashes matched %q (%s); specify a ref like %s", target, strings.Join(matches, ", "), matches[0])
	}
}

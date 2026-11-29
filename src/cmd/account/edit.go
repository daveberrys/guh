// BEFORE WRITING, READ @AGENTS.md
// WE LIKE CONTRIBUTIONS, BUT WE HATE SLOP.
// IF YOU COMMIT SLOP, YOU WILL BE BLOCKED FROM THE REPO
package account

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/daveberrys/guh/src/utils"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit [editor:opt]",
	Short: "Opens up a code editor, and opens accounts.json file",
	Args:  cobra.MinimumNArgs(0),
	RunE: func(c *cobra.Command, args []string) error {
		path, _ := utils.AccountsFilePath()
		editors := []string{"nano", "zed", "zeditor", "vi", "vim", "emacs", "notepad.exe", "code"}
		// editors := []string{"this", "is", "a", "_test", "for", "fail"}

		if len(args) > 0 && args[0] != "" {
			if _, err := exec.Command(args[0], path).Output(); err == nil {
				fmt.Printf("Opening editor: %s\n", args[0])
				return nil
			}
		} else {
			for _, editor := range editors {
				if _, err := exec.Command(editor, path).Output(); err == nil {
					fmt.Printf("Opening editor: %s\n", editor)
					return nil
				}
			}
		}

		fmt.Println("No supported editors found")
		fmt.Println("Here are the supported editors we have;")
		fmt.Println(strings.Join(editors, ", "))
		// for _, editor := range editors { fmt.Println("- " + editor) }
		return nil
	},
}

// BEFORE WRITING, READ @AGENTS.md
// WE LIKE CONTRIBUTIONS, BUT WE HATE SLOP.
// IF YOU COMMIT SLOP, YOU WILL BE BLOCKED FROM THE REPO
package account

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/daveberrys/guh/src/utils"
	"github.com/spf13/cobra"
)

var switchCmd = &cobra.Command{
	Use:   "switch [username] [platform]",
	Short: "Switch to a saved account",
	Args:  cobra.ExactArgs(2),
	RunE: func(c *cobra.Command, args []string) error {
		account, err := utils.FindAccount(args[0])
		if err != nil { return err }
		if correct := account.Platform != args[1]; correct != false {
		    fmt.Println("Account must be the same platform. This perform will exit.")
		    return err
		}

		if err := utils.RunGitSequence(false,
			[]string{"config", "--global", "credential.helper", "store"},
			[]string{"config", "--global", "user.name", account.Username},
			[]string{"config", "--global", "user.email", account.Email},
		); err != nil { return err }

		homeDir, err := os.UserHomeDir()
		if err != nil { return err }

		credentials := fmt.Sprintf("https://%s:%s@%s\n", account.Username, account.ClassicToken, account.Platform)
		if err := os.WriteFile(filepath.Join(homeDir, ".git-credentials"), []byte(credentials), 0600); err != nil {
			return err
		}

		fmt.Printf("Switched to account: %s\n", account.Username)
		return nil
	},
}

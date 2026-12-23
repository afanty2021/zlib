package cli

import (
	"fmt"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/heartleo/zlib/internal/config"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Delete the saved session",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := logoutBlockedByAccounts(); err != nil {
			return err
		}
		removed, err := clearSavedSession()
		if err != nil {
			return err
		}
		if !removed {
			lipgloss.Fprintf(os.Stdout, "Not logged in.\n")
			return nil
		}
		lipgloss.Fprintf(os.Stdout, "%s Logged out.\n", colorFaintFn(symbolSuccess))
		return nil
	},
}

// logoutBlockedByAccounts reports why a plain session logout is refused
// while accounts are configured. With accounts, session.json is a mirror of
// the active account; deleting it would strand the account store with no
// usable session and quietly log out only one of them. Every logout surface
// — the CLI command, the TUI shell and the web UI — must consult this before
// clearing the session. Guard on the file's existence rather than a
// successful parse, so a corrupted store cannot slip past and lose its
// session. A store that parsed but holds no accounts (a hand-edited file;
// the CLI empties the store by deleting it) leaves session.json a plain
// session again — logging out may simply delete it.
func logoutBlockedByAccounts() error {
	if _, statErr := os.Stat(config.AccountsPath()); statErr != nil {
		return nil
	}
	store, exists, loadErr := config.LoadAccountsOptional()
	if loadErr != nil {
		return fmt.Errorf("%s exists but could not be read (%v); fix or remove the file, then log out again", config.AccountsPath(), loadErr)
	}
	if exists && len(store.Accounts) > 0 {
		return fmt.Errorf("multiple accounts are configured; remove one with `zlib accounts remove <name>` or all with `zlib accounts clear`")
	}
	return nil
}

func clearSavedSession() (bool, error) { return config.RemoveSession() }

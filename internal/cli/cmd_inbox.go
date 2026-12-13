package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) newInboxCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "inbox",
		Short: "List items waiting to be clarified",
		Long:  `List open inbox items, oldest first, one per line: "[<short id>] <title>  #tags".`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := a.openStore()
			if err != nil {
				return err
			}
			items, err := s.Inbox()
			if err != nil {
				return err
			}
			if len(items) == 0 {
				_, err := fmt.Fprintln(a.stdout, "Inbox empty")
				return err
			}
			for _, it := range items {
				line := fmt.Sprintf("[%s] %s", it.ShortID, it.Title)
				if len(it.Tags) > 0 {
					line += "  #" + strings.Join(it.Tags, " #")
				}
				if _, err := fmt.Fprintln(a.stdout, line); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

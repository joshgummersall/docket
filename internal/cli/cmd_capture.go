package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/joshgummersall/docket/internal/store"
	"github.com/spf13/cobra"
)

func (a *App) newCaptureCommand() *cobra.Command {
	var (
		kind, actor, reason, via, url, note string
		tags                                []string
	)
	cmd := &cobra.Command{
		Use:   "capture <text>|-",
		Short: "Add something to the inbox",
		Long: `Add an item to the inbox without deciding what it is. With -, read stdin:
the first line is the title and the rest is the body.

docket records where the capture came from: the working directory, its git
repo and branch, and --via, --url and --note when given.

Output: "Captured [<short id>] <title>".`,
		Example: `  docket capture 'Call plumber about kitchen leak'
  docket capture 'Renew passport' --tag @errands
  pbpaste | docket capture - --url https://example.com/article
  docket capture 'Follow up on review' --actor claude --via claude --note 'was fixing search'`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			title, body := args[0], ""
			if title == "-" {
				b, err := io.ReadAll(a.stdin)
				if err != nil {
					return err
				}
				title, body, _ = strings.Cut(strings.TrimSpace(string(b)), "\n")
				body = strings.TrimSpace(body)
			}
			s, err := a.openStore()
			if err != nil {
				return err
			}
			src := a.source()
			src.Via, src.URL, src.Note = via, url, note
			it, err := s.CaptureItem(store.Capture{
				Kind: kind, Title: title, Body: body, Tags: tags, Source: src,
			}, store.Meta{Actor: actor, Reason: reason, Now: a.now()})
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(a.stdout, "Captured [%s] %s\n", it.ShortID, it.Title)
			return err
		},
	}
	f := cmd.Flags()
	f.StringVar(&kind, "kind", store.KindAction, "action, note or decision")
	f.StringSliceVar(&tags, "tag", nil, "tag to add, such as @calls (repeatable)")
	f.StringVar(&actor, "actor", store.ActorUser, "who is capturing: user or claude")
	f.StringVar(&reason, "reason", "", "why, recorded on the event")
	f.StringVar(&via, "via", "cli", "capture surface: cli, claude, drop, alfred")
	f.StringVar(&url, "url", "", "URL the capture came from")
	f.StringVar(&note, "note", "", "what you were doing, to recall the context later")
	return cmd
}

// source fills in the working directory and its git repo and branch.
// Failures leave fields empty: a capture never fails for want of context.
func (a *App) source() store.Source {
	var src store.Source
	cwd, err := a.getwd()
	if err != nil {
		return src
	}
	src.Cwd = cwd
	if repo, err := a.git(cwd, "rev-parse", "--show-toplevel"); err == nil {
		src.Repo = repo
		if branch, err := a.git(cwd, "branch", "--show-current"); err == nil {
			src.Branch = branch
		}
	}
	return src
}
